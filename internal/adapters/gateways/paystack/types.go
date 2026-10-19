package paystack

import "time"

type WebhookEvent struct {
	Event string `json:"event"`
	Data  any    `json:"data"`
}

type webhookPayload struct {
	Event string            `json:"event"`
	Data  TransactionDataV1 `json:"data"`
}

type envelope struct {
	Status  bool              `json:"status"`
	Message string            `json:"message"`
	Data    TransactionDataV1 `json:"data"`
}

type initiateRequest struct {
	Email       string            `json:"email"`
	Amount      int64             `json:"amount"`
	Reference   string            `json:"reference"`
	Currency    string            `json:"currency"`
	CallbackURL string            `json:"callback_url,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type createRecipientRequest struct {
	Type          string `json:"type"`
	Name          string `json:"name"`
	AccountNumber string `json:"account_number"`
	BankCode      string `json:"bank_code"`
	Currency      string `json:"currency"`
}

type transferRequest struct {
	Source    string `json:"source"`
	Amount    int64  `json:"amount"`
	Reference string `json:"reference"`
	Recipient string `json:"recipient"`
	Reason    string `json:"reason,omitempty"`
}

type recipientResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		RecipientCode string `json:"recipient_code"`
	} `json:"data"`
}

type transferResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		ID           int64  `json:"id"`
		Reference    string `json:"reference"`
		Status       string `json:"status"`
		TransferCode string `json:"transfer_code"`
		Reason       string `json:"reason"`
	} `json:"data"`
}

type TransactionDataV1 struct {
	ID               int64                  `json:"id"`
	Reference        string                 `json:"reference"`
	Amount           int64                  `json:"amount"`
	Currency         string                 `json:"currency"`
	Status           string                 `json:"status"`
	Customer         Customer               `json:"customer"`
	Channel          string                 `json:"channel"`
	Fees             int64                  `json:"fees"`
	Metadata         map[string]interface{} `json:"metadata"`
	TransactionDate  time.Time              `json:"transaction_date"`
	FailureCode      string                 `json:"failure_code"`
	FailureMessage   string                 `json:"failure_message"`
	GatewayResponse  string                 `json:"gateway_response"`
	AuthorizationURL string                 `json:"authorization_url"`
	AccessCode       string                 `json:"access_code"`
}

type TransactionData struct {
	ID              int64                  `json:"id"`
	Reference       string                 `json:"reference"`
	Amount          int64                  `json:"amount"`
	Currency        string                 `json:"currency"`
	Status          string                 `json:"status"`
	Authorization   Authorization          `json:"authorization"`
	Customer        Customer               `json:"customer"`
	Channel         string                 `json:"channel"`
	Fees            int64                  `json:"fees"`
	Metadata        map[string]interface{} `json:"metadata"`
	TransactionDate time.Time              `json:"transaction_date"`
	FailureCode     string                 `json:"failure_code"`
	FailureMessage  string                 `json:"failure_message"`
}

type Authorization struct {
	AuthorizationCode string `json:"authorization_code"`
	CardType          string `json:"card_type"`
	Last4             string `json:"last4"`
	ExpMonth          string `json:"exp_month"`
	ExpYear           string `json:"exp_year"`
	Bank              string `json:"bank"`
	Brand             string `json:"brand"`
	Signature         string `json:"signature"`
	Reusable          bool   `json:"reusable"`
}

type Customer struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
}

type VerifyResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}
