package repositories

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"recova/internal/domain/merchant"
)

type AuthRepository struct{ pool *pgxpool.Pool }

func NewAuthRepository(pool *pgxpool.Pool) *AuthRepository { return &AuthRepository{pool: pool} }

func (r *AuthRepository) Create(ctx context.Context, m *merchant.Merchant) error {
	return r.pool.QueryRow(ctx, `INSERT INTO merchants (name,email,password_hash,is_verified,is_active,webhook_auth_token) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id,created_at,updated_at`, m.Name, m.Email, m.PasswordHash, m.IsVerified, m.IsActive, m.WebhookAuthToken).Scan(&m.ID, &m.CreatedAt, &m.UpdatedAt)
}

func (r *AuthRepository) GetByEmail(ctx context.Context, email string) (*merchant.Merchant, error) {
	return r.get(ctx, `SELECT id,name,email,password_hash,is_verified,is_active,webhook_auth_token,created_at,updated_at FROM merchants WHERE email=$1`, email)
}

func (r *AuthRepository) GetByID(ctx context.Context, id string) (*merchant.Merchant, error) {
	return r.get(ctx, `SELECT id,name,email,password_hash,is_verified,is_active,webhook_auth_token,created_at,updated_at FROM merchants WHERE id=$1`, id)
}

func (r *AuthRepository) UpdateProfile(ctx context.Context, id, name, email string) (*merchant.Merchant, error) {
	_, err := r.pool.Exec(ctx, `UPDATE merchants SET name=$2,email=$3,updated_at=now() WHERE id=$1`, id, name, email)
	if err != nil {
		return nil, err
	}
	return r.GetByID(ctx, id)
}

func (r *AuthRepository) get(ctx context.Context, query string, arg string) (*merchant.Merchant, error) {
	m := new(merchant.Merchant)
	err := r.pool.QueryRow(ctx, query, arg).Scan(&m.ID, &m.Name, &m.Email, &m.PasswordHash, &m.IsVerified, &m.IsActive, &m.WebhookAuthToken, &m.CreatedAt, &m.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, merchant.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (r *AuthRepository) UpdatePassword(ctx context.Context, id, hash string) error {
	_, err := r.pool.Exec(ctx, `UPDATE merchants SET password_hash=$2,updated_at=now() WHERE id=$1`, id, hash)
	return err
}
func (r *AuthRepository) SetVerified(ctx context.Context, id string, verified bool) error {
	_, err := r.pool.Exec(ctx, `UPDATE merchants SET is_verified=$2,updated_at=now() WHERE id=$1`, id, verified)
	return err
}

func (r *AuthRepository) SetActive(ctx context.Context, id string, active bool) error {
	_, err := r.pool.Exec(ctx, `UPDATE merchants SET is_active=$2,updated_at=now() WHERE id=$1`, id, active)
	return err
}

func (r *AuthRepository) CompleteVerification(ctx context.Context, id string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `UPDATE merchants SET is_verified=true,updated_at=now() WHERE id=$1`, id); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM auth_otps WHERE merchant_id=$1 AND purpose='verify'`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (r *AuthRepository) SaveOTP(ctx context.Context, id, purpose, hash string, expires time.Time) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO auth_otps (merchant_id,purpose,code_hash,expires_at,attempts,locked_until,verified_at) VALUES ($1,$2,$3,$4,0,NULL,NULL) ON CONFLICT (merchant_id,purpose) DO UPDATE SET code_hash=EXCLUDED.code_hash,expires_at=EXCLUDED.expires_at,attempts=0,locked_until=NULL,verified_at=NULL,created_at=now()`, id, purpose, hash, expires)
	return err
}

func (r *AuthRepository) OTPState(ctx context.Context, id, purpose string) (time.Time, time.Time, time.Time, int, error) {
	var created, expires time.Time
	var locked *time.Time
	var attempts int
	err := r.pool.QueryRow(ctx, `SELECT created_at,locked_until,expires_at,attempts FROM auth_otps WHERE merchant_id=$1 AND purpose=$2`, id, purpose).Scan(&created, &locked, &expires, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, time.Time{}, time.Time{}, 0, nil
	}
	if locked == nil {
		return created, time.Time{}, expires, attempts, err
	}
	return created, *locked, expires, attempts, err
}

func (r *AuthRepository) LockOTP(ctx context.Context, id, purpose string, until time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE auth_otps SET locked_until=$3 WHERE merchant_id=$1 AND purpose=$2`, id, purpose, until)
	return err
}

func (r *AuthRepository) UpdateOTPRetryCount(ctx context.Context, id, purpose string, lockedUntil time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE auth_otps SET attempts=attempts+1,locked_until=$3 WHERE merchant_id=$1 AND purpose=$2`, id, purpose, lockedUntil)
	return err
}
func (r *AuthRepository) VerifyOTP(ctx context.Context, id, purpose, hash string, now time.Time) error {
	var stored string
	var expires time.Time
	var attempts int
	err := r.pool.QueryRow(ctx, `SELECT code_hash,expires_at,attempts FROM auth_otps WHERE merchant_id=$1 AND purpose=$2`, id, purpose).Scan(&stored, &expires, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("otp not found")
	}
	if err != nil {
		return err
	}
	if attempts >= 5 {
		return fmt.Errorf("too many OTP attempts")
	}
	if now.After(expires) {
		return fmt.Errorf("OTP has expired")
	}
	if stored != hash {
		_, _ = r.pool.Exec(ctx, `UPDATE auth_otps SET attempts=attempts+1 WHERE merchant_id=$1 AND purpose=$2`, id, purpose)
		return fmt.Errorf("invalid verification code")
	}
	return nil
}
func (r *AuthRepository) MarkOTPVerified(ctx context.Context, id, purpose string) error {
	_, err := r.pool.Exec(ctx, `UPDATE auth_otps SET verified_at=now() WHERE merchant_id=$1 AND purpose=$2`, id, purpose)
	return err
}

func (r *AuthRepository) ClearOTP(ctx context.Context, id, purpose string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM auth_otps WHERE merchant_id=$1 AND purpose=$2`, id, purpose)
	return err
}

func (r *AuthRepository) CanResetPassword(ctx context.Context, id string, now time.Time) error {
	var verifiedAt *time.Time
	var expires time.Time
	err := r.pool.QueryRow(ctx, `SELECT verified_at, expires_at FROM auth_otps WHERE merchant_id=$1 AND purpose='reset'`, id).Scan(&verifiedAt, &expires)
	if errors.Is(err, pgx.ErrNoRows) || verifiedAt == nil || now.After(expires) {
		return fmt.Errorf("OTP verification required")
	}
	return err
}
func (r *AuthRepository) SaveRefreshToken(ctx context.Context, id, hash string, expires time.Time) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO auth_refresh_tokens (merchant_id,token_hash,expires_at) VALUES ($1,$2,$3)`, id, hash, expires)
	return err
}
func (r *AuthRepository) RevokeRefreshToken(ctx context.Context, hash string) error {
	_, err := r.pool.Exec(ctx, `UPDATE auth_refresh_tokens SET revoked_at=now() WHERE token_hash=$1`, hash)
	return err
}
func (r *AuthRepository) GetRefreshToken(ctx context.Context, hash string) (string, time.Time, error) {
	var id string
	var expires time.Time
	var revoked *time.Time
	err := r.pool.QueryRow(ctx, `SELECT merchant_id,expires_at,revoked_at FROM auth_refresh_tokens WHERE token_hash=$1`, hash).Scan(&id, &expires, &revoked)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", time.Time{}, fmt.Errorf("refresh token not found")
	}
	if err != nil {
		return "", time.Time{}, err
	}
	if revoked != nil || time.Now().After(expires) {
		return "", time.Time{}, fmt.Errorf("refresh token expired")
	}
	return id, expires, nil
}

func (r *AuthRepository) GetPasswordAttempts(ctx context.Context, id string) (int, time.Time, error) {
	var attempts int
	var reset *time.Time
	err := r.pool.QueryRow(ctx, `SELECT password_attempts,password_attempts_reset_at FROM auth_security_states WHERE merchant_id=$1`, id).Scan(&attempts, &reset)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, time.Time{}, nil
	}
	if reset == nil {
		return attempts, time.Time{}, err
	}
	return attempts, *reset, err
}

func (r *AuthRepository) UpdatePasswordAttempts(ctx context.Context, id string, attempts int, resetAt time.Time) error {
	var reset any
	if !resetAt.IsZero() {
		reset = resetAt
	}
	_, err := r.pool.Exec(ctx, `INSERT INTO auth_security_states (merchant_id,password_attempts,password_attempts_reset_at) VALUES ($1,$2,$3) ON CONFLICT (merchant_id) DO UPDATE SET password_attempts=EXCLUDED.password_attempts,password_attempts_reset_at=EXCLUDED.password_attempts_reset_at,updated_at=now()`, id, attempts, reset)
	return err
}

func (r *AuthRepository) ResetPasswordAttempts(ctx context.Context, id string) error {
	return r.UpdatePasswordAttempts(ctx, id, 0, time.Time{})
}

func (r *AuthRepository) DeviceSeen(ctx context.Context, id, ip, userAgent string) (bool, error) {
	var seen bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM auth_devices WHERE merchant_id=$1 AND ip_address=$2 AND (headers->'User-Agent'->>0)=$3)`, id, ip, userAgent).Scan(&seen)
	return seen, err
}

func (r *AuthRepository) RegisterDevice(ctx context.Context, id, ip string, headers map[string]any) error {
	b, err := json.Marshal(headers)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `INSERT INTO auth_devices (merchant_id,ip_address,headers) VALUES ($1,$2,$3)`, id, ip, b)
	return err
}
