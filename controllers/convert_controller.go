package controllers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/shopspring/decimal"
	"github.com/yuno/zafari-checkout/common/currency"
	"github.com/yuno/zafari-checkout/request"
	"github.com/yuno/zafari-checkout/response"
	"github.com/yuno/zafari-checkout/services"
)

// ConvertController handles POST /v1/convert requests for multi-currency conversion.
type ConvertController struct {
	conversionSvc *services.ConversionService
}

func NewConvertController(conversionSvc *services.ConversionService) *ConvertController {
	return &ConvertController{conversionSvc: conversionSvc}
}

// Convert performs a currency conversion with full transparency breakdown.
// Validates input, delegates to the conversion service, and formats amounts
// using each currency's ISO 4217 precision (e.g., 2 decimals for USD, 0 for JPY).
func (ctrl *ConvertController) Convert(c echo.Context) error {
	var req request.ConvertRequest
	if err := c.Bind(&req); err != nil {
		return response.NewErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	if req.Amount == "" || req.FromCurrency == "" || req.ToCurrency == "" {
		return response.NewErrorResponse(c, http.StatusBadRequest, "MISSING_FIELDS", "amount, from_currency, and to_currency are required")
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return response.NewErrorResponse(c, http.StatusBadRequest, "INVALID_AMOUNT", "amount must be a valid number")
	}

	if amount.LessThanOrEqual(decimal.Zero) {
		return response.NewErrorResponse(c, http.StatusBadRequest, "INVALID_AMOUNT", "amount must be greater than zero")
	}

	if !currency.IsSupported(req.FromCurrency) {
		return response.NewCurrencyErrorResponse(c, http.StatusBadRequest, "UNSUPPORTED_CURRENCY",
			"Currency '"+req.FromCurrency+"' is not supported", currency.SupportedCurrencies)
	}

	if !currency.IsSupported(req.ToCurrency) {
		return response.NewCurrencyErrorResponse(c, http.StatusBadRequest, "UNSUPPORTED_CURRENCY",
			"Currency '"+req.ToCurrency+"' is not supported", currency.SupportedCurrencies)
	}

	result, err := ctrl.conversionSvc.Convert(amount, req.FromCurrency, req.ToCurrency, req.MarkupPercent)
	if err != nil {
		return response.NewErrorResponse(c, http.StatusInternalServerError, "CONVERSION_ERROR", err.Error())
	}

	// Format amounts with correct currency precision (e.g., "342.72" not "342.7")
	return c.JSON(http.StatusOK, response.ConvertResponse{
		OriginalAmount:    result.OriginalAmount.StringFixed(result.FromPrecision),
		FromCurrency:      req.FromCurrency,
		ToCurrency:        req.ToCurrency,
		ConvertedAmount:   result.ConvertedAmount.StringFixed(result.ToPrecision),
		ExchangeRate:      result.MarkedUpRate.StringFixed(6),
		BaseRate:          result.BaseRate.StringFixed(6),
		MarkupPercent:     result.MarkupPercent.String(),
		MarkupApplied:     result.MarkupApplied.StringFixed(result.ToPrecision),
		CurrencyPrecision: result.ToPrecision,
		RateTimestamp:     result.RateTimestamp.Format(time.RFC3339),
		ExpiresAt:         result.ExpiresAt.Format(time.RFC3339),
	})
}
