package nomba

type credentials struct {
	AccessToken  string `json:"access_token"`
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
	AccountID    string `json:"account_id"`
}

type response struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    struct {
		OrderReference string `json:"orderReference"`
		TransactionRef string `json:"transactionRef"`
		CheckoutURL    string `json:"checkoutUrl"`
		Status         string `json:"status"`
		Amount         int64  `json:"amount"`
		Fee            int64  `json:"fee"`
		Currency       string `json:"currency"`
		AccountName    string `json:"accountName"`
	} `json:"data"`
}

type webhookPayload struct {
	Event string `json:"event"`
	Data  struct {
		OrderReference string `json:"orderReference"`
		TransactionRef string `json:"transactionRef"`
		Status         string `json:"status"`
		Amount         int64  `json:"amount"`
		Fee            int64  `json:"fee"`
		Currency       string `json:"currency"`
	} `json:"data"`
}
