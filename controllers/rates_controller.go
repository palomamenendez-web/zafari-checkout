package controllers

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/yuno/zafari-checkout/common/currency"
	"github.com/yuno/zafari-checkout/response"
	"github.com/yuno/zafari-checkout/services"
)

type RatesController struct {
	conversionSvc *services.ConversionService
}

func NewRatesController(conversionSvc *services.ConversionService) *RatesController {
	return &RatesController{conversionSvc: conversionSvc}
}

func (ctrl *RatesController) GetRates(c echo.Context) error {
	base := c.QueryParam("base")
	if base == "" {
		base = "USD"
	}

	if !currency.IsSupported(base) {
		return response.NewCurrencyErrorResponse(c, http.StatusBadRequest, "UNSUPPORTED_CURRENCY",
			"Currency '"+base+"' is not supported", currency.SupportedCurrencies)
	}

	rates, timestamp, err := ctrl.conversionSvc.GetRates(base)
	if err != nil {
		return response.NewErrorResponse(c, http.StatusInternalServerError, "RATES_ERROR", err.Error())
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"base":           base,
		"rates":          rates,
		"rate_timestamp": timestamp.Format(time.RFC3339),
	})
}
