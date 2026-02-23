package constants

const (
	BasePath = "/zafari-checkout"

	HealthCheck = "/health-check"

	V1           = "/v1"
	Convert      = "/convert"
	Rates        = "/rates"
	Products     = "/products"
	ProductByID  = "/products/:id"
	Checkout     = "/checkout"
	CheckoutByID = "/checkout/:session_id"
	CheckoutPay  = "/checkout/:session_id/pay"
)
