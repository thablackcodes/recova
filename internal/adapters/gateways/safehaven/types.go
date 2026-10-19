package safehaven

type credentials struct {
	AccessToken        string `json:"access_token"`
	ClientID           string `json:"client_id"`
	DebitAccountNumber string `json:"debit_account_number"`
}
type response struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    struct {
		ID               string  `json:"_id"`
		SessionID        string  `json:"sessionId"`
		PaymentReference string  `json:"paymentReference"`
		Status           string  `json:"status"`
		Amount           float64 `json:"amount"`
		Currency         string  `json:"currency"`
		ResponseMessage  string  `json:"responseMessage"`
		AccountName      string  `json:"accountName"`
		BankName         string  `json:"bankName"`
	} `json:"data"`
}
type webhookPayload struct {
	EventType string `json:"eventType"`
	Type      string `json:"type"`
	Data      struct {
		ID                         string  `json:"_id"`
		PaymentReference           string  `json:"paymentReference"`
		Reference                  string  `json:"reference"`
		SessionID                  string  `json:"sessionId"`
		Status                     string  `json:"status"`
		Type                       string  `json:"type"`
		Amount                     float64 `json:"amount"`
		Fees                       float64 `json:"fees"`
		VAT                        float64 `json:"vat"`
		StampDuty                  float64 `json:"stampDuty"`
		Currency                   string  `json:"currency"`
		Provider                   string  `json:"provider"`
		ProviderChannel            string  `json:"providerChannel"`
		Narration                  string  `json:"narration"`
		IsReversed                 bool    `json:"isReversed"`
		LimitExceeded              bool    `json:"limitExceeded"`
		ResponseCode               string  `json:"responseCode"`
		ResponseMessage            string  `json:"responseMessage"`
		DebitAccountName           string  `json:"debitAccountName"`
		DebitAccountNumber         string  `json:"debitAccountNumber"`
		DebitKYCLevel              string  `json:"debitKYCLevel"`
		CreditAccountName          string  `json:"creditAccountName"`
		CreditAccountNumber        string  `json:"creditAccountNumber"`
		CreditKYCLevel             string  `json:"creditKYCLevel"`
		DestinationInstitutionCode string  `json:"destinationInstitutionCode"`
		NameEnquiryReference       string  `json:"nameEnquiryReference"`
		CreatedAt                  string  `json:"createdAt"`
		UpdatedAt                  string  `json:"updatedAt"`
	} `json:"data"`
}
