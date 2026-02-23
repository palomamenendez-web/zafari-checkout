package controllers

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/yuno/zafari-checkout/common/currency"
	"github.com/yuno/zafari-checkout/request"
	"github.com/yuno/zafari-checkout/response"
	"github.com/yuno/zafari-checkout/services"
)

// CheckoutController handles checkout session lifecycle:
// create session (lock rates) → get session → pay.
type CheckoutController struct {
	checkoutSvc *services.CheckoutService
	productSvc  *services.ProductService
}

func NewCheckoutController(checkoutSvc *services.CheckoutService, productSvc *services.ProductService) *CheckoutController {
	return &CheckoutController{
		checkoutSvc: checkoutSvc,
		productSvc:  productSvc,
	}
}

// CreateSession creates a checkout session that locks the exchange rate
// for 15 minutes, converting the product price into the payment currency.
func (ctrl *CheckoutController) CreateSession(c echo.Context) error {
	var req request.CreateCheckoutRequest
	if err := c.Bind(&req); err != nil {
		return response.NewErrorResponse(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	if req.ProductID == "" || req.PaymentCurrency == "" {
		return response.NewErrorResponse(c, http.StatusBadRequest, "MISSING_FIELDS", "product_id and payment_currency are required")
	}

	if !currency.IsSupported(req.PaymentCurrency) {
		return response.NewCurrencyErrorResponse(c, http.StatusBadRequest, "UNSUPPORTED_CURRENCY",
			"Currency '"+req.PaymentCurrency+"' is not supported", currency.SupportedCurrencies)
	}

	product, err := ctrl.productSvc.GetByID(req.ProductID)
	if err != nil {
		return response.NewErrorResponse(c, http.StatusNotFound, "PRODUCT_NOT_FOUND", err.Error())
	}

	session, err := ctrl.checkoutSvc.CreateSession(product, req.PaymentCurrency, req.MarkupPercent)
	if err != nil {
		return response.NewErrorResponse(c, http.StatusInternalServerError, "CHECKOUT_ERROR", err.Error())
	}

	return c.JSON(http.StatusCreated, sessionToResponse(session))
}

// GetSession retrieves a checkout session by ID.
func (ctrl *CheckoutController) GetSession(c echo.Context) error {
	id := c.Param("session_id")
	session, err := ctrl.checkoutSvc.GetSession(id)
	if err != nil {
		return response.NewErrorResponse(c, http.StatusNotFound, "SESSION_NOT_FOUND", err.Error())
	}

	return c.JSON(http.StatusOK, sessionToResponse(session))
}

// Pay simulates a payment for a pending checkout session.
// Uses typed sentinel errors for reliable error classification.
func (ctrl *CheckoutController) Pay(c echo.Context) error {
	id := c.Param("session_id")
	session, err := ctrl.checkoutSvc.Pay(id)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrSessionNotFound):
			return response.NewErrorResponse(c, http.StatusNotFound, "SESSION_NOT_FOUND", err.Error())
		case errors.Is(err, services.ErrSessionExpired):
			return response.NewErrorResponse(c, http.StatusBadRequest, "SESSION_EXPIRED", err.Error())
		case errors.Is(err, services.ErrSessionCompleted):
			return response.NewErrorResponse(c, http.StatusBadRequest, "SESSION_ALREADY_COMPLETED", err.Error())
		default:
			return response.NewErrorResponse(c, http.StatusInternalServerError, "PAYMENT_ERROR", err.Error())
		}
	}

	conv := session.Conversion
	return c.JSON(http.StatusOK, response.PaymentResultResponse{
		SessionID: session.ID,
		Status:    string(session.Status),
		Product: response.ProductResponse{
			ID:       session.Product.ID,
			Name:     session.Product.Name,
			Price:    session.Product.Price,
			Currency: session.Product.Currency,
			Merchant: session.Product.Merchant,
			Image:    session.Product.Image,
		},
		OriginalAmount:   conv.OriginalAmount.StringFixed(conv.FromPrecision),
		OriginalCurrency: session.Product.Currency,
		ChargedAmount:    conv.ConvertedAmount.StringFixed(conv.ToPrecision),
		ChargedCurrency:  session.PaymentCurrency,
		ExchangeRate:     conv.MarkedUpRate.StringFixed(6),
		MarkupPercent:    conv.MarkupPercent.String(),
		MarkupApplied:    conv.MarkupApplied.StringFixed(conv.ToPrecision),
		TransactionID:    session.TransactionID,
		CompletedAt:      session.CompletedAt.Format(time.RFC3339),
	})
}

// sessionToResponse converts an internal session to the API response format,
// formatting all amounts with correct ISO 4217 currency precision.
func sessionToResponse(s *services.CheckoutSession) response.CheckoutSessionResponse {
	conv := s.Conversion
	return response.CheckoutSessionResponse{
		SessionID: s.ID,
		Status:    string(s.Status),
		Product: response.ProductResponse{
			ID:       s.Product.ID,
			Name:     s.Product.Name,
			Price:    s.Product.Price,
			Currency: s.Product.Currency,
			Merchant: s.Product.Merchant,
			Image:    s.Product.Image,
		},
		PaymentCurrency: s.PaymentCurrency,
		Conversion: response.ConvertResponse{
			OriginalAmount:    conv.OriginalAmount.StringFixed(conv.FromPrecision),
			FromCurrency:      s.Product.Currency,
			ToCurrency:        s.PaymentCurrency,
			ConvertedAmount:   conv.ConvertedAmount.StringFixed(conv.ToPrecision),
			ExchangeRate:      conv.MarkedUpRate.StringFixed(6),
			BaseRate:          conv.BaseRate.StringFixed(6),
			MarkupPercent:     conv.MarkupPercent.String(),
			MarkupApplied:     conv.MarkupApplied.StringFixed(conv.ToPrecision),
			CurrencyPrecision: conv.ToPrecision,
			RateTimestamp:     conv.RateTimestamp.Format(time.RFC3339),
			ExpiresAt:         conv.ExpiresAt.Format(time.RFC3339),
		},
		CreatedAt: s.CreatedAt.Format(time.RFC3339),
		ExpiresAt: s.ExpiresAt.Format(time.RFC3339),
	}
}
