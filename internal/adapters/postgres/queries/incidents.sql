-- name: UpsertIncidentByDedup :one
INSERT INTO incidents (merchant_id, kind, severity, status, title, detail, provider, subject_type, subject_id, dedup_key)
VALUES ($1, $2, $3, 'open', $4, $5, $6, $7, $8, $9)
ON CONFLICT (merchant_id, dedup_key) WHERE status <> 'resolved'
DO UPDATE SET
    kind = EXCLUDED.kind,
    severity = EXCLUDED.severity,
    title = EXCLUDED.title,
    detail = EXCLUDED.detail,
    provider = EXCLUDED.provider,
    subject_type = EXCLUDED.subject_type,
    subject_id = EXCLUDED.subject_id,
    occurrences = incidents.occurrences + 1,
    last_seen_at = now(),
    updated_at = now()
RETURNING *;

-- name: GetIncident :one
SELECT * FROM incidents WHERE id = $1 AND merchant_id = $2;

-- name: ListIncidents :many
SELECT * FROM incidents
WHERE merchant_id = $1
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('kind')::text IS NULL OR kind = sqlc.narg('kind'))
  AND (sqlc.narg('severity')::text IS NULL OR severity = sqlc.narg('severity'))
ORDER BY last_seen_at DESC
LIMIT $2 OFFSET $3;

-- name: CountOpenIncidents :one
SELECT
    count(*) FILTER (WHERE status = 'open')::bigint AS open,
    count(*) FILTER (WHERE status = 'acknowledged')::bigint AS acknowledged,
    count(*) FILTER (WHERE severity = 'critical' AND status <> 'resolved')::bigint AS critical
FROM incidents WHERE merchant_id = $1;

-- name: AcknowledgeIncident :one
UPDATE incidents SET status = 'acknowledged', acknowledged_at = now(), acknowledged_by = $3, updated_at = now()
WHERE id = $1 AND merchant_id = $2 RETURNING *;

-- name: ResolveIncident :one
UPDATE incidents SET status = 'resolved', resolved_at = now(), resolved_by = $3, resolution_note = $4, updated_at = now()
WHERE id = $1 AND merchant_id = $2 RETURNING *;

-- name: UpsertAlertRules :one
INSERT INTO alert_rules (merchant_id, rules, channels, channel_config, quiet_hours, updated_at)
VALUES ($1, $2, $3, $4, $5, now())
ON CONFLICT (merchant_id) DO UPDATE SET rules = EXCLUDED.rules, channels = EXCLUDED.channels, channel_config = EXCLUDED.channel_config, quiet_hours = EXCLUDED.quiet_hours, updated_at = now()
RETURNING *;

-- name: GetAlertRules :one
SELECT * FROM alert_rules WHERE merchant_id = $1;

-- name: UpsertExpectedPayment :one
INSERT INTO expected_payments (merchant_id, provider, reference, direction, amount_minor, currency, expected_by, detail)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (merchant_id, provider, reference, direction)
DO UPDATE SET amount_minor = EXCLUDED.amount_minor, currency = EXCLUDED.currency, expected_by = EXCLUDED.expected_by, detail = EXCLUDED.detail, updated_at = now()
RETURNING *;

-- name: ListExpectedPayments :many
SELECT * FROM expected_payments
WHERE merchant_id = $1
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListDueExpectedPayments :many
SELECT * FROM expected_payments
WHERE merchant_id = $1 AND status = 'awaiting' AND expected_by IS NOT NULL AND expected_by <= now()
ORDER BY expected_by ASC
LIMIT $2;

-- name: ListDueExpectedPaymentsGlobal :many
SELECT * FROM expected_payments
WHERE status = 'awaiting' AND expected_by IS NOT NULL AND expected_by <= now()
ORDER BY expected_by ASC
LIMIT $1;

-- name: MatchExpectedPayment :one
UPDATE expected_payments SET status = 'matched', matched_event_id = sqlc.arg('event_id'), matched_at = now(), updated_at = now()
WHERE merchant_id = sqlc.arg('merchant_id') AND provider = sqlc.arg('provider') AND reference = sqlc.arg('reference') AND status = 'awaiting'
RETURNING *;

-- name: ListStuckObservedEntries :many
SELECT l.merchant_id, l.provider, l.reference, l.amount_minor, l.currency, l.created_at
FROM ledger_entries l
WHERE l.entry_type = 'pending'
  AND l.created_at < now() - make_interval(mins => sqlc.arg('minutes')::int)
  AND NOT EXISTS (
    SELECT 1 FROM ledger_entries l2
    WHERE l2.merchant_id = l.merchant_id AND l2.reference = l.reference
      AND l2.entry_type IN ('completed','failed','reversal','refund')
      AND l2.created_at > l.created_at
  )
ORDER BY l.created_at ASC
LIMIT sqlc.arg('limit');

-- name: MarkExpectedPaymentMissing :one
UPDATE expected_payments SET status = 'missing', updated_at = now()
WHERE id = $1 AND status = 'awaiting'
RETURNING *;
