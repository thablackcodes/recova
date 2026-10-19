package recoveryapp

import (
	"context"
	"errors"

	"recova/internal/application/dashboard"
	"recova/internal/domain/attempt"
	"recova/internal/domain/recovery"
	"recova/internal/domain/transaction"
)

var ErrNotRecoverable = errors.New("recovery: transaction is not recoverable")

type RecoveryControl struct {
	dashboard  *dashboard.GetMerchantDashboard
	attempts   attempt.Repository
	recoveries recovery.Repository
	schedule   *ScheduleRecovery
}

func NewRecoveryControl(d *dashboard.GetMerchantDashboard, a attempt.Repository, r recovery.Repository, s *ScheduleRecovery) *RecoveryControl {
	return &RecoveryControl{dashboard: d, attempts: a, recoveries: r, schedule: s}
}

func (uc *RecoveryControl) ManualRecover(ctx context.Context, merchantID, transactionID string) ([]*recovery.Job, error) {
	detail, err := uc.dashboard.GetTransaction(ctx, merchantID, transactionID)
	if err != nil {
		return nil, err
	}
	tx := detail.Transaction
	if tx.Status != transaction.StatusFailed && tx.Status != transaction.StatusRecoveryScheduled {
		return nil, ErrNotRecoverable
	}

	kind := recovery.KindUnknown
	for i := len(detail.Attempts) - 1; i >= 0; i-- {
		if detail.Attempts[i].FailureCode != "" {
			kind = recovery.Classify(detail.Attempts[i].FailureCode)
			break
		}
	}
	if kind == recovery.KindUnknown {
		kind = recovery.KindNetworkTimeout
	}

	return uc.schedule.Execute(ctx, tx.ID, kind, 0)
}

func (uc *RecoveryControl) Cancel(ctx context.Context, merchantID, jobID string) error {
	if _, err := uc.dashboard.GetRecoveryJob(ctx, merchantID, jobID); err != nil {
		return err
	}
	return uc.recoveries.Cancel(ctx, jobID)
}
