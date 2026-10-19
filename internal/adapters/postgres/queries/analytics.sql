-- name: ProviderOutcomeStats :many
WITH ev AS (
    SELECT provider, entry_type, amount_minor,
           coalesce(metadata->>'provider_reference', reference) AS ref
    FROM ledger_entries
    WHERE merchant_id = sqlc.arg('merchant_id')
      AND created_at >= now() - make_interval(mins => sqlc.arg('minutes')::int)
)
SELECT provider,
       count(DISTINCT ref) FILTER (WHERE entry_type = 'completed')::bigint AS completed,
       count(DISTINCT ref) FILTER (WHERE entry_type = 'failed')::bigint AS failed,
       count(DISTINCT ref) FILTER (WHERE entry_type = 'pending')::bigint AS pending,
       count(DISTINCT ref) FILTER (WHERE entry_type IN ('refund','reversal'))::bigint AS reversed_or_refunded,
       coalesce(sum(amount_minor) FILTER (WHERE entry_type = 'completed'), 0)::bigint AS completed_minor,
       coalesce(sum(amount_minor) FILTER (WHERE entry_type = 'fee'), 0)::bigint AS fees_minor
FROM ev
GROUP BY provider
ORDER BY completed DESC, failed DESC;

-- name: FailurePareto :many
SELECT provider,
       coalesce(nullif(metadata->>'failure_code', ''), nullif(metadata->>'failure_message', ''), 'unknown')::text AS reason,
       count(DISTINCT coalesce(metadata->>'provider_reference', reference))::bigint AS failures,
       coalesce(sum(amount_minor), 0)::bigint AS amount_minor
FROM ledger_entries
WHERE merchant_id = sqlc.arg('merchant_id')
  AND entry_type = 'failed'
  AND created_at >= now() - make_interval(mins => sqlc.arg('minutes')::int)
GROUP BY provider, reason
ORDER BY failures DESC
LIMIT sqlc.arg('limit');

-- name: BankReliability :many
WITH ev AS (
    SELECT provider, entry_type,
           coalesce(metadata->>'provider_reference', reference) AS ref,
           coalesce(
               nullif(metadata->'provider_data'->>'destination_institution_code', ''),
               nullif(metadata->'provider_data'->>'rail', ''),
               'unknown'
           )::text AS bank
    FROM ledger_entries
    WHERE merchant_id = sqlc.arg('merchant_id')
      AND entry_type IN ('completed','failed')
      AND created_at >= now() - make_interval(mins => sqlc.arg('minutes')::int)
)
SELECT provider, bank,
       count(DISTINCT ref) FILTER (WHERE entry_type = 'completed')::bigint AS completed,
       count(DISTINCT ref) FILTER (WHERE entry_type = 'failed')::bigint AS failed
FROM ev
GROUP BY provider, bank
ORDER BY failed DESC, completed DESC
LIMIT sqlc.arg('limit');

-- name: LatencyStats :many
WITH ev AS (
    SELECT provider, entry_type, created_at,
           coalesce(metadata->>'provider_reference', reference) AS ref
    FROM ledger_entries
    WHERE merchant_id = sqlc.arg('merchant_id')
      AND created_at >= now() - make_interval(mins => sqlc.arg('minutes')::int)
), per_ref AS (
    SELECT provider, ref,
           min(created_at) AS first_at,
           max(created_at) FILTER (WHERE entry_type IN ('completed','failed','refund','reversal')) AS last_at
    FROM ev
    GROUP BY provider, ref
)
SELECT provider,
       percentile_cont(0.5) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (last_at - first_at)))::float8 AS p50_seconds,
       percentile_cont(0.95) WITHIN GROUP (ORDER BY EXTRACT(EPOCH FROM (last_at - first_at)))::float8 AS p95_seconds,
       count(*)::bigint AS samples
FROM per_ref
WHERE last_at IS NOT NULL AND last_at >= first_at
GROUP BY provider;

-- name: PayerStats :many
SELECT provider,
       coalesce(
           nullif(metadata->'provider_data'->>'debit_account_name', ''),
           nullif(metadata->'provider_data'->>'credit_account_name', ''),
           nullif(metadata->'provider_data'->>'debit_account_number', ''),
           nullif(metadata->'provider_data'->>'credit_account_number', ''),
           'unknown'
       )::text AS payer,
       count(*) FILTER (WHERE entry_type = 'completed')::bigint AS completed,
       count(*) FILTER (WHERE entry_type = 'failed')::bigint AS failed,
       coalesce(sum(amount_minor), 0)::bigint AS volume_minor
FROM ledger_entries
WHERE merchant_id = sqlc.arg('merchant_id')
  AND entry_type IN ('completed','failed','pending')
  AND created_at >= now() - make_interval(mins => sqlc.arg('minutes')::int)
GROUP BY provider, payer
ORDER BY failed DESC, volume_minor DESC
LIMIT sqlc.arg('limit');

-- name: DailyVolumeSeries :many
SELECT date_trunc('day', created_at)::timestamptz AS bucket,
       provider,
       count(*) FILTER (WHERE entry_type = 'completed')::bigint AS completed,
       count(*) FILTER (WHERE entry_type = 'failed')::bigint AS failed,
       coalesce(sum(amount_minor) FILTER (WHERE entry_type = 'completed'), 0)::bigint AS completed_minor
FROM ledger_entries
WHERE merchant_id = sqlc.arg('merchant_id')
  AND created_at >= now() - make_interval(days => sqlc.arg('days')::int)
GROUP BY bucket, provider
ORDER BY bucket ASC;
