package merchant

import "errors"

var (
	ErrNotFound        = errors.New("merchant: not found")
	ErrGatewayNotFound = errors.New("merchant: gateway connection not found")
)
