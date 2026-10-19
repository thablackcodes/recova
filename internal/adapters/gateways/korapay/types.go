package korapay

type response struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		Reference   string  `json:"reference"`
		Amount      float64 `json:"amount"`
		Fee         float64 `json:"fee"`
		Currency    string  `json:"currency"`
		Status      string  `json:"status"`
		CheckoutURL string  `json:"checkout_url"`
		ID          string  `json:"id"`
		Description string  `json:"description"`
	} `json:"data"`
}

type webhookPayload struct {
	Event string `json:"event"`
	Data  struct {
		Reference string  `json:"reference"`
		Amount    float64 `json:"amount"`
		Fee       float64 `json:"fee"`
		Currency  string  `json:"currency"`
		Status    string  `json:"status"`
		ID        string  `json:"id"`
	} `json:"data"`
}
