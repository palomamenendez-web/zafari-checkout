package currency

// Precision maps ISO 4217 currency codes to their decimal precision.
var Precision = map[string]int32{
	"USD": 2,
	"EUR": 2,
	"GBP": 2,
	"NGN": 2,
	"KES": 2,
	"ZAR": 2,
	"GHS": 2,
	"BRL": 2,
	"MXN": 2,
	"COP": 2,
	"ARS": 2,
	"CLP": 0,
	"JPY": 0,
	"KRW": 0,
}

// SupportedCurrencies returns the list of currencies we actively support.
var SupportedCurrencies = []string{"NGN", "KES", "ZAR", "GHS", "USD", "EUR"}

// GetPrecision returns the number of decimal digits for a currency per ISO 4217.
// Returns 2 as default for unknown currencies.
func GetPrecision(code string) int32 {
	if p, ok := Precision[code]; ok {
		return p
	}
	return 2
}

// IsSupported checks if a currency code is in our supported list.
func IsSupported(code string) bool {
	for _, c := range SupportedCurrencies {
		if c == code {
			return true
		}
	}
	return false
}
