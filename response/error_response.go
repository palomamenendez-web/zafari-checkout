package response

import "github.com/labstack/echo/v4"

type ErrorResponse struct {
	Code                string   `json:"code"`
	Message             string   `json:"message"`
	SupportedCurrencies []string `json:"supported_currencies,omitempty"`
}

func NewErrorResponse(c echo.Context, status int, code, message string) error {
	return c.JSON(status, ErrorResponse{
		Code:    code,
		Message: message,
	})
}

func NewCurrencyErrorResponse(c echo.Context, status int, code, message string, supported []string) error {
	return c.JSON(status, ErrorResponse{
		Code:                code,
		Message:             message,
		SupportedCurrencies: supported,
	})
}
