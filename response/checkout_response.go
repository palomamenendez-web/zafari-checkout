package response

type CheckoutSessionResponse struct {
	SessionID       string          `json:"session_id"`
	Status          string          `json:"status"`
	Product         ProductResponse `json:"product"`
	PaymentCurrency string          `json:"payment_currency"`
	Conversion      ConvertResponse `json:"conversion"`
	CreatedAt       string          `json:"created_at"`
	ExpiresAt       string          `json:"expires_at"`
}

type PaymentResultResponse struct {
	SessionID        string          `json:"session_id"`
	Status           string          `json:"status"`
	Product          ProductResponse `json:"product"`
	OriginalAmount   string          `json:"original_amount"`
	OriginalCurrency string          `json:"original_currency"`
	ChargedAmount    string          `json:"charged_amount"`
	ChargedCurrency  string          `json:"charged_currency"`
	ExchangeRate     string          `json:"exchange_rate"`
	MarkupPercent    string          `json:"markup_percent"`
	MarkupApplied    string          `json:"markup_applied"`
	TransactionID    string          `json:"transaction_id"`
	CompletedAt      string          `json:"completed_at"`
}
