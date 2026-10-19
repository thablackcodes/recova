package monnify

import "encoding/json"

type credentials struct {
	APIKey         string `json:"api_key"`
	APIKeyCamel    string `json:"apiKey"`
	SecretKey      string `json:"secret_key"`
	SecretKeyCamel string `json:"secretKey"`
}

type authResponse struct {
	ResponseBody struct {
		AccessToken string `json:"accessToken"`
	} `json:"responseBody"`
}

type transactionResponse struct {
	ResponseBody struct {
		TransactionReference string  `json:"transactionReference"`
		PaymentReference     string  `json:"paymentReference"`
		AmountPaid           float64 `json:"amountPaid"`
		Fee                  float64 `json:"fee"`
		CurrencyCode         string  `json:"currencyCode"`
		Currency             string  `json:"currency"`
		PaymentStatus        string  `json:"paymentStatus"`
		Customer             struct {
			Email        string `json:"email"`
			MobileNumber string `json:"mobileNumber"`
		} `json:"customerDTO"`
	} `json:"responseBody"`
}

type webhookPayload struct {
	EventType string `json:"eventType"`
	EventData struct {
		TransactionReference string      `json:"transactionReference"`
		PaymentReference     string      `json:"paymentReference"`
		RefundReference      string      `json:"refundReference"`
		MandateReference     string      `json:"mandateReference"`
		Reference            string      `json:"reference"`
		AmountPaid           json.Number `json:"amountPaid"`
		TotalPayable         json.Number `json:"totalPayable"`
		SettlementAmount     json.Number `json:"settlementAmount"`
		RefundAmount         json.Number `json:"refundAmount"`
		Amount               json.Number `json:"amount"`
		Fee                  json.Number `json:"fee"`
		Currency             string      `json:"currency"`
		CurrencyCode         string      `json:"currencyCode"`
		PaymentStatus        string      `json:"paymentStatus"`
		RefundStatus         string      `json:"refundStatus"`
		Status               string      `json:"status"`
		Direction            string      `json:"direction"`
		TransactionType      string      `json:"transactionType"`
		Type                 string      `json:"type"`
		Customer             struct {
			Email        string `json:"email"`
			MobileNumber string `json:"mobileNumber"`
		} `json:"customer"`
	} `json:"eventData"`
}
