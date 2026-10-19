-- +goose Up
ALTER TABLE merchant_payout_policies
    ADD COLUMN IF NOT EXISTS currency TEXT NOT NULL DEFAULT 'NGN';
ALTER TABLE merchant_payout_policies
    DROP CONSTRAINT IF EXISTS merchant_payout_policies_pkey;
ALTER TABLE merchant_payout_policies
    ADD CONSTRAINT merchant_payout_policies_pkey PRIMARY KEY (merchant_id, currency);

ALTER TABLE payout_reservations
    ADD COLUMN IF NOT EXISTS currency TEXT NOT NULL DEFAULT 'NGN';

-- +goose Down
ALTER TABLE payout_reservations DROP COLUMN IF EXISTS currency;
ALTER TABLE merchant_payout_policies DROP CONSTRAINT IF EXISTS merchant_payout_policies_pkey;
ALTER TABLE merchant_payout_policies DROP COLUMN IF EXISTS currency;
ALTER TABLE merchant_payout_policies
    ADD CONSTRAINT merchant_payout_policies_pkey PRIMARY KEY (merchant_id);
