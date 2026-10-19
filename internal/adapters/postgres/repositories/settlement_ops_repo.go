package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"recova/internal/domain/settlement"
	"recova/internal/domain/settlementops"
	"recova/pkg/money"
	"strings"
	"time"
)

type SettlementOpsRepository struct{ pool *pgxpool.Pool }

func NewSettlementOpsRepository(p *pgxpool.Pool) *SettlementOpsRepository {
	return &SettlementOpsRepository{pool: p}
}

var _ settlementops.Repository = (*SettlementOpsRepository)(nil)

func (r *SettlementOpsRepository) EnqueueRelay(ctx context.Context, j *settlementops.RelayJob) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO webhook_relay_jobs(merchant_id,event_id,url,provider,signature,payload) VALUES(NULLIF($1,'')::uuid,$2,$3,$4,$5,$6) ON CONFLICT (merchant_id,provider,event_id,replay_number) WHERE merchant_id IS NOT NULL AND event_id<>'' DO NOTHING`, j.MerchantID, j.EventID, j.URL, j.Provider, j.Signature, j.Payload)
	return err
}

func (r *SettlementOpsRepository) RelayProvider(ctx context.Context, merchantID, deliveryID string) (string, error) {
	var provider string
	err := r.pool.QueryRow(ctx, `SELECT provider FROM webhook_relay_jobs WHERE id=$1 AND merchant_id=$2`, deliveryID, merchantID).Scan(&provider)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("webhook delivery not found")
	}
	return provider, err
}

func (r *SettlementOpsRepository) ReplayFailedRelay(ctx context.Context, merchantID, deliveryID, targetURL string) (*settlementops.RelayJob, error) {
	var job settlementops.RelayJob
	err := r.pool.QueryRow(ctx, `INSERT INTO webhook_relay_jobs(merchant_id,event_id,url,provider,signature,payload,replay_number,replay_of_id)
		SELECT merchant_id,event_id,$3,provider,signature,payload,replay_number+1,id
		FROM webhook_relay_jobs WHERE id=$1 AND merchant_id=$2 AND dead_at IS NOT NULL
		ON CONFLICT (merchant_id,provider,event_id,replay_number) WHERE merchant_id IS NOT NULL AND event_id<>'' DO NOTHING
		RETURNING id,COALESCE(merchant_id::text,''),event_id,url,provider,signature,payload,attempts,created_at,replay_number,COALESCE(replay_of_id::text,'')`, deliveryID, merchantID, targetURL).Scan(&job.ID, &job.MerchantID, &job.EventID, &job.URL, &job.Provider, &job.Signature, &job.Payload, &job.Attempts, &job.CreatedAt, &job.ReplayNumber, &job.ReplayOfID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("delivery not found, is not permanently failed, or has already been replayed")
	}
	if err != nil {
		return nil, err
	}
	job.Status = "pending"
	return &job, nil
}
func (r *SettlementOpsRepository) DueRelayJobs(ctx context.Context, n int) ([]settlementops.RelayJob, error) {
	rows, err := r.pool.Query(ctx, `WITH due AS (SELECT id FROM webhook_relay_jobs WHERE completed_at IS NULL AND dead_at IS NULL AND next_attempt_at<=now() AND (locked_until IS NULL OR locked_until<now()) ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT $1) UPDATE webhook_relay_jobs j SET locked_until=now()+interval '1 minute' FROM due WHERE j.id=due.id RETURNING j.id,COALESCE(j.merchant_id::text,''),j.event_id,j.url,j.provider,j.signature,j.payload,j.attempts`, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []settlementops.RelayJob{}
	for rows.Next() {
		var j settlementops.RelayJob
		if err := rows.Scan(&j.ID, &j.MerchantID, &j.EventID, &j.URL, &j.Provider, &j.Signature, &j.Payload, &j.Attempts); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}
func (r *SettlementOpsRepository) CompleteRelay(ctx context.Context, id string, status int, response string) error {
	_, err := r.pool.Exec(ctx, `UPDATE webhook_relay_jobs SET completed_at=now(),locked_until=NULL,http_status=$2,response_body=$3,last_error='' WHERE id=$1`, id, status, response)
	return err
}
func (r *SettlementOpsRepository) RetryRelay(ctx context.Context, id, msg string, status int, response string) error {
	_, err := r.pool.Exec(ctx, `UPDATE webhook_relay_jobs SET attempts=attempts+1,last_error=$2,locked_until=NULL,http_status=$3,response_body=$4,dead_at=CASE WHEN attempts+1>=12 THEN now() ELSE NULL END,next_attempt_at=now()+LEAST(interval '1 hour', interval '5 seconds'*power(2,attempts+1)) WHERE id=$1`, id, msg, status, response)
	return err
}

func (r *SettlementOpsRepository) ListRelayJobs(ctx context.Context, merchantID string, limit, offset int) ([]settlementops.RelayJob, error) {
	rows, err := r.pool.Query(ctx, `SELECT id,merchant_id::text,event_id,url,provider,attempts,last_error,http_status,response_body,created_at,completed_at,CASE WHEN completed_at IS NOT NULL THEN 'delivered' WHEN dead_at IS NOT NULL THEN 'failed' ELSE 'pending' END,replay_number,COALESCE(replay_of_id::text,'') FROM webhook_relay_jobs WHERE merchant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, merchantID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []settlementops.RelayJob
	for rows.Next() {
		var j settlementops.RelayJob
		var delivered *time.Time
		if err := rows.Scan(&j.ID, &j.MerchantID, &j.EventID, &j.URL, &j.Provider, &j.Attempts, &j.LastError, &j.HTTPStatus, &j.ResponseBody, &j.CreatedAt, &delivered, &j.Status, &j.ReplayNumber, &j.ReplayOfID); err != nil {
			return nil, err
		}
		if delivered != nil {
			j.DeliveredAt = *delivered
		}
		out = append(out, j)
	}
	return out, rows.Err()
}
func (r *SettlementOpsRepository) RecordHealth(ctx context.Context, m, p string, d time.Duration, callErr error) error {
	msg := ""
	failed := 0
	if callErr != nil {
		msg = callErr.Error()
		failed = 1
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `INSERT INTO provider_health(merchant_id,provider,total_requests,failed_requests,success_requests,consecutive_failures,last_latency_ms,last_error,is_healthy,last_success_at,disabled_at) VALUES($1,$2,1,$3,1-$3,$3,$4,$5,$6,CASE WHEN $3=0 THEN now() END,CASE WHEN $3=1 THEN now() END) ON CONFLICT(merchant_id,provider) DO UPDATE SET total_requests=provider_health.total_requests+1,failed_requests=provider_health.failed_requests+EXCLUDED.failed_requests,success_requests=provider_health.success_requests+EXCLUDED.success_requests,consecutive_failures=CASE WHEN EXCLUDED.failed_requests=1 THEN provider_health.consecutive_failures+1 ELSE 0 END,last_latency_ms=EXCLUDED.last_latency_ms,last_error=EXCLUDED.last_error,is_healthy=CASE WHEN EXCLUDED.failed_requests=1 THEN provider_health.consecutive_failures+1<5 ELSE true END,last_success_at=CASE WHEN EXCLUDED.failed_requests=0 THEN now() ELSE provider_health.last_success_at END,disabled_at=CASE WHEN EXCLUDED.failed_requests=1 AND provider_health.consecutive_failures+1>=5 THEN COALESCE(provider_health.disabled_at,now()) WHEN EXCLUDED.failed_requests=0 THEN NULL ELSE provider_health.disabled_at END,updated_at=now()`, m, p, failed, d.Milliseconds(), msg, failed == 0)
	if err != nil {
		return err
	}
	if failed != 0 {
		_, err = tx.Exec(ctx, `UPDATE merchant_gateways SET is_active=false WHERE merchant_id=$1 AND provider=$2 AND (SELECT consecutive_failures FROM provider_health WHERE merchant_id=$1 AND provider=$2)>=5`, m, p)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
func (r *SettlementOpsRepository) Health(ctx context.Context, m string) ([]settlementops.ProviderHealth, error) {
	rows, err := r.pool.Query(ctx, `SELECT provider,total_requests,failed_requests,consecutive_failures,last_latency_ms,last_error,is_healthy,updated_at,success_requests,COALESCE(EXTRACT(EPOCH FROM now()-disabled_at)::bigint,0) FROM provider_health WHERE merchant_id=$1 ORDER BY provider`, m)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []settlementops.ProviderHealth{}
	for rows.Next() {
		var h settlementops.ProviderHealth
		if err := rows.Scan(&h.Provider, &h.TotalRequests, &h.FailedRequests, &h.ConsecutiveFailures, &h.LastLatencyMS, &h.LastError, &h.Healthy, &h.UpdatedAt, &h.SuccessRequests, &h.DowntimeSeconds); err != nil {
			return nil, err
		}
		if h.TotalRequests > 0 {
			h.SuccessRate = float64(h.SuccessRequests) / float64(h.TotalRequests)
			h.FailureRate = float64(h.FailedRequests) / float64(h.TotalRequests)
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
func (r *SettlementOpsRepository) Reconcile(ctx context.Context, m, p string, items []settlementops.ReconciliationRow) (settlementops.ReconciliationResult, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return settlementops.ReconciliationResult{}, err
	}
	defer tx.Rollback(ctx)
	runID := uuid.NewString()
	if _, err := tx.Exec(ctx, `INSERT INTO settlement_reconciliation_runs(id,merchant_id,provider) VALUES($1,$2,$3)`, runID, m, p); err != nil {
		return settlementops.ReconciliationResult{}, err
	}
	var matched, miss int
	var issues []settlementops.ReconciliationIssue
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		if _, duplicate := seen[item.Reference]; duplicate {
			miss++
			issues = append(issues, settlementops.ReconciliationIssue{Reference: item.Reference, Result: "provider_duplicate", Detail: "Duplicate reference appeared more than once in provider report", ActualAmountMinor: item.AmountMinor, Currency: item.Currency})
			raw := item.Raw
			if len(raw) == 0 {
				raw, _ = json.Marshal(item)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO settlement_reconciliation_items(run_id,provider_reference,expected_amount_minor,actual_amount_minor,currency,result,detail,raw) VALUES($1,$2,0,$3,$4,'provider_duplicate','Duplicate reference appeared more than once in provider report',$5)`, runID, item.Reference, item.AmountMinor, item.Currency, raw); err != nil {
				return settlementops.ReconciliationResult{}, err
			}
			continue
		}
		seen[item.Reference] = struct{}{}
		var sid string
		var expected int64
		var expectedCurrency string
		var expectedStatus string
		err := tx.QueryRow(ctx, `SELECT id,amount_minor,currency,status FROM settlements WHERE merchant_id=$1 AND provider=$2 AND provider_reference=$3 ORDER BY created_at LIMIT 1`, m, p, item.Reference).Scan(&sid, &expected, &expectedCurrency, &expectedStatus)
		result, detail := "matched", ""
		if errors.Is(err, pgx.ErrNoRows) {
			sid = ""
			result = "provider_only"
			detail = "provider transaction missing in Recova"
			miss++
		} else if err != nil {
			return settlementops.ReconciliationResult{}, err
		} else if expected != item.AmountMinor || (item.Currency != "" && !strings.EqualFold(expectedCurrency, item.Currency)) {
			result = "mismatch"
			detail = fmt.Sprintf("Recova recorded %d %s, provider reported %d %s", expected, expectedCurrency, item.AmountMinor, item.Currency)
			miss++
		} else if item.Status != "" && normalizeReconStatus(item.Status) != normalizeReconStatus(expectedStatus) {
			result = "status_mismatch"
			detail = fmt.Sprintf("Recova status is %s, provider report status is %s", expectedStatus, item.Status)
			miss++
		} else if expectedFee, ok := r.expectedFee(ctx, tx, m, p, expectedCurrency, expected); ok && item.FeeMinor > 0 && item.FeeMinor > expectedFee+maxInt64(1, expectedFee/100) {
			result = "fee_mismatch"
			detail = fmt.Sprintf("Recova expected a fee of %d %s, provider charged %d", expectedFee, expectedCurrency, item.FeeMinor)
			miss++
		} else {
			matched++
		}
		if sid != "" {
			if _, err := tx.Exec(ctx, `UPDATE settlements SET actual_amount_minor=$2,actual_fee_minor=$3,settled_at=CASE WHEN status='successful' THEN now() ELSE settled_at END,updated_at=now() WHERE id=$1`, sid, item.AmountMinor, item.FeeMinor); err != nil {
				return settlementops.ReconciliationResult{}, err
			}
		}
		if result != "matched" {
			issues = append(issues, settlementops.ReconciliationIssue{Reference: item.Reference, Result: result, Detail: detail, ExpectedAmountMinor: expected, ActualAmountMinor: item.AmountMinor, Currency: item.Currency, ExpectedStatus: expectedStatus, ActualStatus: item.Status})
		}
		raw := item.Raw
		if len(raw) == 0 {
			raw, _ = json.Marshal(item)
		}
		_, err = tx.Exec(ctx, `INSERT INTO settlement_reconciliation_items(run_id,settlement_id,provider_reference,expected_amount_minor,actual_amount_minor,currency,result,detail,raw) VALUES($1,NULLIF($2,'')::uuid,$3,$4,$5,$6,$7,$8,$9)`, runID, sid, item.Reference, expected, item.AmountMinor, item.Currency, result, detail, raw)
		if err != nil {
			return settlementops.ReconciliationResult{}, err
		}
	}
	rows, err := tx.Query(ctx, `SELECT id,COALESCE(provider_reference,''),amount_minor,currency,status FROM settlements WHERE merchant_id=$1 AND provider=$2 AND provider_reference IS NOT NULL`, m, p)
	if err != nil {
		return settlementops.ReconciliationResult{}, err
	}
	localCount := 0
	localSeen := make(map[string]bool)
	type localSettlement struct {
		id, reference, currency, status string
		amount                          int64
	}
	var missing []localSettlement
	var duplicates []localSettlement
	for rows.Next() {
		localCount++
		var sid, ref, currency string
		var status string
		var expected int64
		if err := rows.Scan(&sid, &ref, &expected, &currency, &status); err != nil {
			rows.Close()
			return settlementops.ReconciliationResult{}, err
		}
		if localSeen[ref] {
			miss++
			issues = append(issues, settlementops.ReconciliationIssue{Reference: ref, Result: "recova_duplicate", Detail: "Multiple Recova settlements share this provider reference", ExpectedAmountMinor: expected, Currency: currency, ExpectedStatus: status})
			duplicates = append(duplicates, localSettlement{id: sid, reference: ref, amount: expected, currency: currency, status: status})
			continue
		}
		localSeen[ref] = true
		if _, exists := seen[ref]; exists {
			continue
		}
		miss++
		issues = append(issues, settlementops.ReconciliationIssue{Reference: ref, Result: "recova_only", Detail: "Recova transaction missing from provider report", ExpectedAmountMinor: expected, Currency: currency})
		missing = append(missing, localSettlement{id: sid, reference: ref, amount: expected, currency: currency, status: status})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return settlementops.ReconciliationResult{}, err
	}
	rows.Close()
	raw, _ := json.Marshal(map[string]string{"source": "recova"})
	for _, item := range missing {
		if _, err := tx.Exec(ctx, `INSERT INTO settlement_reconciliation_items(run_id,settlement_id,provider_reference,expected_amount_minor,actual_amount_minor,currency,result,detail,raw) VALUES($1,$2,$3,$4,0,$5,'recova_only','Recova transaction missing from provider report',$6)`, runID, item.id, item.reference, item.amount, item.currency, raw); err != nil {
			return settlementops.ReconciliationResult{}, err
		}
	}
	for _, item := range duplicates {
		if _, err := tx.Exec(ctx, `INSERT INTO settlement_reconciliation_items(run_id,settlement_id,provider_reference,expected_amount_minor,actual_amount_minor,currency,result,detail,raw) VALUES($1,$2,$3,$4,0,$5,'recova_duplicate','Multiple Recova settlements share this provider reference',$6)`, runID, item.id, item.reference, item.amount, item.currency, raw); err != nil {
			return settlementops.ReconciliationResult{}, err
		}
	}
	total := len(items) + localCount
	if _, err = tx.Exec(ctx, `UPDATE settlement_reconciliation_runs SET total_rows=$2,matched_rows=$3,mismatch_rows=$4 WHERE id=$1`, runID, total, matched, miss); err != nil {
		return settlementops.ReconciliationResult{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return settlementops.ReconciliationResult{}, err
	}
	return settlementops.ReconciliationResult{RunID: runID, Total: total, Matched: matched, Mismatched: miss, Issues: issues}, nil
}

func (r *SettlementOpsRepository) expectedFee(ctx context.Context, tx pgx.Tx, merchantID, provider, currency string, amount int64) (int64, bool) {
	var fee int64
	err := tx.QueryRow(ctx, `SELECT ((($3::bigint * fee_bps) / 10000) + fee_fixed_minor)
		FROM merchant_provider_routes
		WHERE merchant_id=$1 AND provider=$2 AND enabled
		  AND ($4 = '' OR upper(currency)=upper($4))
		  AND (min_amount_minor=0 OR $3 >= min_amount_minor)
		  AND (max_amount_minor=0 OR $3 <= max_amount_minor)
		ORDER BY priority ASC LIMIT 1`, merchantID, provider, amount, currency).Scan(&fee)
	if err != nil {
		return 0, false
	}
	return fee, true
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func normalizeReconStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "success", "successful", "completed", "succeeded":
		return "successful"
	case "pending", "processing", "initiated":
		return "pending"
	case "reversed", "reversal":
		return "reversed"
	case "refunded", "refund":
		return "refunded"
	case "failed", "failure":
		return "failed"
	default:
		return strings.ToLower(strings.TrimSpace(status))
	}
}

func (r *SettlementOpsRepository) RouteProviders(ctx context.Context, merchantID, currency string, amount int64) ([]settlementops.RouteCandidate, error) {
	rows, err := r.pool.Query(ctx, `SELECT g.provider,COALESCE(route.priority,100),COALESCE(route.fee_bps,0),COALESCE(route.fee_fixed_minor,0),CASE WHEN COALESCE(h.total_requests,0)=0 THEN 1.0 ELSE h.success_requests::float8/h.total_requests END FROM merchant_gateways g LEFT JOIN merchant_provider_routes route ON route.merchant_id=g.merchant_id AND route.provider=g.provider AND route.currency=$2 LEFT JOIN provider_health h ON h.merchant_id=g.merchant_id AND h.provider=g.provider WHERE g.merchant_id=$1 AND g.is_active=true AND (route.provider IS NULL OR (route.enabled=true AND (route.min_amount_minor=0 OR $3>=route.min_amount_minor) AND (route.max_amount_minor=0 OR $3<=route.max_amount_minor))) AND COALESCE(h.is_healthy,true)=true ORDER BY COALESCE(route.priority,100),((COALESCE(route.fee_fixed_minor,0)+$3*COALESCE(route.fee_bps,0)/10000)),CASE WHEN COALESCE(h.total_requests,0)=0 THEN 1.0 ELSE h.success_requests::float8/h.total_requests END DESC,g.provider`, merchantID, strings.ToUpper(currency), amount)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []settlementops.RouteCandidate
	for rows.Next() {
		var item settlementops.RouteCandidate
		if err := rows.Scan(&item.Provider, &item.Priority, &item.FeeBPS, &item.FixedFeeMinor, &item.SuccessRate); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
func (r *SettlementOpsRepository) SaveRoute(ctx context.Context, merchantID string, c settlementops.RouteCandidate) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO merchant_provider_routes(merchant_id,provider,currency,min_amount_minor,max_amount_minor,priority,fee_bps,fee_fixed_minor,enabled) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT(merchant_id,provider,currency) DO UPDATE SET min_amount_minor=EXCLUDED.min_amount_minor,max_amount_minor=EXCLUDED.max_amount_minor,priority=EXCLUDED.priority,fee_bps=EXCLUDED.fee_bps,fee_fixed_minor=EXCLUDED.fee_fixed_minor,enabled=EXCLUDED.enabled`, merchantID, strings.ToLower(c.Provider), strings.ToUpper(c.Currency), c.MinAmountMinor, c.MaxAmountMinor, c.Priority, c.FeeBPS, c.FixedFeeMinor, c.Enabled)
	return err
}

func (r *SettlementOpsRepository) GetPayoutPolicy(ctx context.Context, merchantID, currency string) (settlementops.PayoutPolicy, error) {
	var p settlementops.PayoutPolicy
	p.Currency = strings.ToUpper(currency)
	err := r.pool.QueryRow(ctx, `SELECT daily_limit_minor,hourly_count_limit,require_approval,approval_threshold_minor FROM merchant_payout_policies WHERE merchant_id=$1 AND currency=$2`, merchantID, p.Currency).Scan(&p.DailyLimitMinor, &p.HourlyCountLimit, &p.RequireApproval, &p.ApprovalThresholdMinor)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, nil
	}
	return p, err
}
func (r *SettlementOpsRepository) SetPayoutPolicy(ctx context.Context, merchantID string, p settlementops.PayoutPolicy) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO merchant_payout_policies(merchant_id,currency,daily_limit_minor,hourly_count_limit,require_approval,approval_threshold_minor) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(merchant_id,currency) DO UPDATE SET daily_limit_minor=EXCLUDED.daily_limit_minor,hourly_count_limit=EXCLUDED.hourly_count_limit,require_approval=EXCLUDED.require_approval,approval_threshold_minor=EXCLUDED.approval_threshold_minor,updated_at=now()`, merchantID, strings.ToUpper(p.Currency), p.DailyLimitMinor, p.HourlyCountLimit, p.RequireApproval, p.ApprovalThresholdMinor)
	return err
}
func (r *SettlementOpsRepository) ReservePayout(ctx context.Context, merchantID, reference, currency string, amount int64, p settlementops.PayoutPolicy) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, merchantID); err != nil {
		return err
	}
	var daily int64
	var hourly int
	err = tx.QueryRow(ctx, `WITH usage AS (SELECT amount_minor,created_at FROM settlements WHERE merchant_id=$1 AND currency=$3 AND direction='payout' AND status NOT IN('failed','reversed','refunded') AND created_at>=date_trunc('day',now()) UNION ALL SELECT r.amount_minor,r.created_at FROM payout_reservations r WHERE r.merchant_id=$1 AND r.currency=$3 AND r.created_at>=date_trunc('day',now()) AND r.reference<>$2 AND NOT EXISTS(SELECT 1 FROM settlements s WHERE s.merchant_id=r.merchant_id AND s.idempotency_key=r.reference)) SELECT COALESCE(sum(amount_minor),0),count(*) FILTER(WHERE created_at>=now()-interval '1 hour') FROM usage`, merchantID, reference, strings.ToUpper(currency)).Scan(&daily, &hourly)
	if err != nil {
		return err
	}
	if p.DailyLimitMinor > 0 && daily+amount > p.DailyLimitMinor {
		return fmt.Errorf("daily payout limit exceeded")
	}
	if p.HourlyCountLimit > 0 && hourly >= p.HourlyCountLimit {
		return fmt.Errorf("payout velocity limit exceeded")
	}
	if _, err = tx.Exec(ctx, `INSERT INTO payout_reservations(merchant_id,reference,currency,amount_minor) VALUES($1,$2,$3,$4) ON CONFLICT(merchant_id,reference) DO NOTHING`, merchantID, reference, strings.ToUpper(currency), amount); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (r *SettlementOpsRepository) ReleasePayoutReservation(ctx context.Context, merchantID, reference string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM payout_reservations WHERE merchant_id=$1 AND reference=$2`, merchantID, reference)
	return err
}
func (r *SettlementOpsRepository) SaveBeneficiary(ctx context.Context, b *settlementops.Beneficiary) error {
	err := r.pool.QueryRow(ctx, `INSERT INTO merchant_beneficiaries(merchant_id,provider,name,account_number,bank_code,bank_name,currency,verified_name) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(merchant_id,provider,account_number,bank_code) DO UPDATE SET name=EXCLUDED.name,bank_name=EXCLUDED.bank_name,currency=EXCLUDED.currency,verified_name=EXCLUDED.verified_name RETURNING id,created_at`, b.MerchantID, b.Provider, b.Name, b.AccountNumber, b.BankCode, b.BankName, b.Currency, b.VerifiedName).Scan(&b.ID, &b.CreatedAt)
	return err
}
func (r *SettlementOpsRepository) GetBeneficiary(ctx context.Context, merchantID, id string) (*settlementops.Beneficiary, error) {
	var b settlementops.Beneficiary
	err := r.pool.QueryRow(ctx, `SELECT id,merchant_id,provider,name,account_number,bank_code,bank_name,currency,verified_name,created_at FROM merchant_beneficiaries WHERE merchant_id=$1 AND id=$2`, merchantID, id).Scan(&b.ID, &b.MerchantID, &b.Provider, &b.Name, &b.AccountNumber, &b.BankCode, &b.BankName, &b.Currency, &b.VerifiedName, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("beneficiary not found")
	}
	return &b, err
}
func (r *SettlementOpsRepository) ListBeneficiaries(ctx context.Context, merchantID string) ([]settlementops.Beneficiary, error) {
	rows, err := r.pool.Query(ctx, `SELECT id,merchant_id,provider,name,account_number,bank_code,bank_name,currency,verified_name,created_at FROM merchant_beneficiaries WHERE merchant_id=$1 ORDER BY created_at DESC`, merchantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []settlementops.Beneficiary
	for rows.Next() {
		var b settlementops.Beneficiary
		if err := rows.Scan(&b.ID, &b.MerchantID, &b.Provider, &b.Name, &b.AccountNumber, &b.BankCode, &b.BankName, &b.Currency, &b.VerifiedName, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}
func (r *SettlementOpsRepository) DeleteBeneficiary(ctx context.Context, merchantID, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM merchant_beneficiaries WHERE merchant_id=$1 AND id=$2`, merchantID, id)
	if err == nil && tag.RowsAffected() == 0 {
		return fmt.Errorf("beneficiary not found")
	}
	return err
}
func (r *SettlementOpsRepository) AddAuditEvent(ctx context.Context, merchantID, settlementID, actor, eventType string, details map[string]any) error {
	raw, err := json.Marshal(details)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `INSERT INTO settlement_audit_events(merchant_id,settlement_id,actor_id,event_type,details) VALUES($1,NULLIF($2,'')::uuid,$3,$4,$5)`, merchantID, settlementID, actor, eventType, raw)
	return err
}
func (r *SettlementOpsRepository) ListAuditEvents(ctx context.Context, merchantID, settlementID string, limit int) ([]settlementops.AuditEvent, error) {
	rows, err := r.pool.Query(ctx, `SELECT id,COALESCE(settlement_id::text,''),actor_id,event_type,details,created_at FROM settlement_audit_events WHERE merchant_id=$1 AND ($2='' OR settlement_id=$2::uuid) ORDER BY created_at DESC LIMIT $3`, merchantID, settlementID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []settlementops.AuditEvent
	for rows.Next() {
		var event settlementops.AuditEvent
		var sid string
		var details []byte
		if err := rows.Scan(&event.ID, &sid, &event.ActorID, &event.EventType, &details, &event.CreatedAt); err != nil {
			return nil, err
		}
		var decoded map[string]any
		_ = json.Unmarshal(details, &decoded)
		event.SettlementID = sid
		event.Details = decoded
		out = append(out, event)
	}
	return out, rows.Err()
}
func (r *SettlementOpsRepository) SettlementReport(ctx context.Context, merchantID string) ([]settlementops.SettlementReport, error) {
	rows, err := r.pool.Query(ctx, `SELECT currency,direction,COALESCE(settled_at::date,created_at::date),COALESCE(sum(amount_minor) FILTER(WHERE status='successful'),0),COALESCE(sum(actual_amount_minor) FILTER(WHERE status='successful'),0),COALESCE(sum(actual_amount_minor-amount_minor) FILTER(WHERE status='successful'),0),COALESCE(sum(actual_fee_minor) FILTER(WHERE status='successful'),0),COALESCE(sum(actual_amount_minor-actual_fee_minor) FILTER(WHERE status='successful'),0),COALESCE(sum(amount_minor) FILTER(WHERE status IN('created','pending','processing','awaiting_approval')),0),COALESCE(sum(amount_minor) FILTER(WHERE status='failed'),0),COALESCE(sum(amount_minor) FILTER(WHERE status='reversed'),0),count(*) FILTER(WHERE status='successful') FROM settlements WHERE merchant_id=$1 GROUP BY currency,direction,COALESCE(settled_at::date,created_at::date) ORDER BY currency,direction,3 DESC`, merchantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []settlementops.SettlementReport
	for rows.Next() {
		var x settlementops.SettlementReport
		var date *time.Time
		if err := rows.Scan(&x.Currency, &x.Direction, &date, &x.GrossMinor, &x.ActualSettledMinor, &x.VarianceMinor, &x.FeesMinor, &x.NetMinor, &x.UnsettledMinor, &x.FailedMinor, &x.ReversedMinor, &x.SettledCount); err != nil {
			return nil, err
		}
		x.SettlementDate = date
		out = append(out, x)
	}
	return out, rows.Err()
}
func (r *SettlementOpsRepository) RecordSettlementOutcome(ctx context.Context, id string, actual, fee int64, status string) error {
	_, err := r.pool.Exec(ctx, `UPDATE settlements SET actual_amount_minor=$2,actual_fee_minor=$3,settled_at=CASE WHEN $4='successful' THEN now() ELSE settled_at END,updated_at=now() WHERE id=$1`, id, actual, fee, status)
	return err
}
func (r *SettlementOpsRepository) ListUnresolvedSettlements(ctx context.Context, limit int) ([]*settlement.Settlement, error) {
	rows, err := r.pool.Query(ctx, `SELECT id,merchant_id,direction,idempotency_key,COALESCE(provider,''),COALESCE(provider_reference,''),amount_minor,currency,status,COALESCE(customer_email,''),COALESCE(customer_phone,''),COALESCE(recipient_name,''),COALESCE(recipient_account,''),COALESCE(recipient_bank_code,''),COALESCE(failure_code,''),COALESCE(failure_message,''),raw_response,created_at FROM settlements WHERE status IN('pending','processing') AND provider IS NOT NULL AND provider_reference IS NOT NULL AND provider_reference<>'' ORDER BY updated_at LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*settlement.Settlement
	for rows.Next() {
		v := &settlement.Settlement{}
		var direction, status, currency string
		var amount int64
		if err := rows.Scan(&v.ID, &v.MerchantID, &direction, &v.IdempotencyKey, &v.Provider, &v.ProviderReference, &amount, &currency, &status, &v.CustomerEmail, &v.CustomerPhone, &v.RecipientName, &v.RecipientAccount, &v.RecipientBankCode, &v.FailureCode, &v.FailureMessage, &v.RawResponse, &v.CreatedAt); err != nil {
			return nil, err
		}
		v.Direction = settlement.Direction(direction)
		v.Status = settlement.Status(status)
		v.Amount = money.New(amount, money.Currency(currency))
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *SettlementOpsRepository) MarkSettlementWebhookReceived(ctx context.Context, settlementID string) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO settlement_webhook_monitor(settlement_id,webhook_received_at) VALUES($1,now()) ON CONFLICT(settlement_id) DO UPDATE SET webhook_received_at=COALESCE(settlement_webhook_monitor.webhook_received_at,now())`, settlementID)
	return err
}

func (r *SettlementOpsRepository) ClaimMissingWebhookAlert(ctx context.Context, settlementID string) (bool, error) {
	var claimed string
	err := r.pool.QueryRow(ctx, `INSERT INTO settlement_webhook_monitor(settlement_id,missing_alerted_at) VALUES($1,now()) ON CONFLICT(settlement_id) DO UPDATE SET missing_alerted_at=now() WHERE settlement_webhook_monitor.webhook_received_at IS NULL AND (settlement_webhook_monitor.missing_alerted_at IS NULL OR settlement_webhook_monitor.missing_alerted_at<now()-interval '24 hours') RETURNING settlement_id::text`, settlementID).Scan(&claimed)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
