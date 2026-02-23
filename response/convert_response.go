package response

type ConvertResponse struct {
	OriginalAmount    string `json:"original_amount"`
	FromCurrency      string `json:"from_currency"`
	ToCurrency        string `json:"to_currency"`
	ConvertedAmount   string `json:"converted_amount"`
	ExchangeRate      string `json:"exchange_rate"`
	BaseRate          string `json:"base_rate"`
	MarkupPercent     string `json:"markup_percent"`
	MarkupApplied     string `json:"markup_applied"`
	CurrencyPrecision int32  `json:"currency_precision"`
	RateTimestamp     string `json:"rate_timestamp"`
	ExpiresAt         string `json:"expires_at"`
}
