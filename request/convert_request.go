package request

type ConvertRequest struct {
	Amount        string `json:"amount"`
	FromCurrency  string `json:"from_currency"`
	ToCurrency    string `json:"to_currency"`
	MarkupPercent string `json:"markup_percent,omitempty"`
}
