package flutterwave

import "encoding/json"

type envelope struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    struct {
		ID                json.Number `json:"id"`
		TxRef             string      `json:"tx_ref"`
		FlwRef            string      `json:"flw_ref"`
		Status            string      `json:"status"`
		Amount            float64     `json:"amount"`
		Fee               float64     `json:"fee"`
		ChargedAmount     float64     `json:"charged_amount"`
		Currency          string      `json:"currency"`
		ProcessorResponse string      `json:"processor_response"`
		Link              string      `json:"link"`
		Customer          struct {
			Email       string `json:"email"`
			PhoneNumber string `json:"phonenumber"`
		} `json:"customer"`
	} `json:"data"`
}

type webhookPayload struct {
	Event     string `json:"event"`
	EventType string `json:"event.type"`
	Data      struct {
		ID                json.Number `json:"id"`
		TxRef             string      `json:"tx_ref"`
		FlwRef            string      `json:"flw_ref"`
		Status            string      `json:"status"`
		Amount            float64     `json:"amount"`
		Fee               float64     `json:"fee"`
		Currency          string      `json:"currency"`
		ProcessorResponse string      `json:"processor_response"`
		Customer          struct {
			Email       string `json:"email"`
			PhoneNumber string `json:"phonenumber"`
		} `json:"customer"`
	} `json:"data"`

	ID                json.Number `json:"id"`
	TxRef             string      `json:"txRef"`
	FlwRef            string      `json:"flwRef"`
	Status            string      `json:"status"`
	Amount            float64     `json:"amount"`
	Fee               float64     `json:"fee"`
	Currency          string      `json:"currency"`
	ProcessorResponse string      `json:"processor_response"`
	Customer          struct {
		Email       string `json:"email"`
		PhoneNumber string `json:"phone"`
	} `json:"customer"`
}

type initiateRequest struct {
	TxRef       string `json:"tx_ref"`
	Amount      string `json:"amount"`
	Currency    string `json:"currency"`
	RedirectURL string `json:"redirect_url,omitempty"`
	Customer    struct {
		Email       string `json:"email"`
		PhoneNumber string `json:"phonenumber,omitempty"`
	} `json:"customer"`
	Meta map[string]string `json:"meta,omitempty"`
}

type transferRequest struct {
	AccountBank     string `json:"account_bank"`
	AccountNumber   string `json:"account_number"`
	Amount          int64  `json:"amount"`
	Currency        string `json:"currency"`
	BeneficiaryName string `json:"beneficiary_name"`
	Reference       string `json:"reference"`
	Narration       string `json:"narration,omitempty"`
}

type transferEnvelope struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    struct {
		ID              json.Number `json:"id"`
		Reference       string      `json:"reference"`
		Status          string      `json:"status"`
		CompleteMessage string      `json:"complete_message"`
		Amount          float64     `json:"amount"`
		Currency        string      `json:"currency"`
	} `json:"data"`
}

type disputeWebhookPayload struct {
	Event string      `json:"event"`
	Data  disputeData `json:"data"`
}

type disputeData struct {
	ID            json.Number `json:"id"`
	TxRef         string      `json:"tx_ref"`
	FlwRef        string      `json:"flw_ref"`
	ChargebackRef string      `json:"chargeback_ref"`
	Amount        float64     `json:"amount"`
	Currency      string      `json:"currency"`
	Status        string      `json:"status"`
	Reason        string      `json:"reason"`
	Comment       string      `json:"comment"`
	CreatedAt     string      `json:"created_at"`
	RespondBy     string      `json:"respond_by"`
	Customer      struct {
		Email       string `json:"email"`
		PhoneNumber string `json:"phonenumber"`
	} `json:"customer"`
	Meta map[string]interface{} `json:"meta,omitempty"`
}
