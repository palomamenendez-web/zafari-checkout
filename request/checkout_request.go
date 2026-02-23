package request

type CreateCheckoutRequest struct {
	ProductID       string `json:"product_id"`
	PaymentCurrency string `json:"payment_currency"`
	MarkupPercent   string `json:"markup_percent,omitempty"`
}
