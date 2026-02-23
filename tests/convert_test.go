package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuno/zafari-checkout/cache"
	"github.com/yuno/zafari-checkout/clients"
	"github.com/yuno/zafari-checkout/controllers"
	"github.com/yuno/zafari-checkout/response"
	"github.com/yuno/zafari-checkout/routers"
	"github.com/yuno/zafari-checkout/services"
)

func newMockFXServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"result":    "success",
			"base_code": "USD",
			"rates": map[string]float64{
				"USD": 1,
				"NGN": 1580,
				"KES": 129,
				"ZAR": 18.5,
				"GHS": 15.8,
				"EUR": 0.92,
			},
		})
	}))
}

func setupTestServer(fxServerURL string) *echo.Echo {
	fxClient := clients.NewFXClient(fxServerURL)
	fxCache := cache.NewFXCache(10 * time.Minute)
	conversionSvc := services.NewConversionService(fxClient, fxCache, "2.5")
	productSvc := services.NewProductService()
	checkoutSvc := services.NewCheckoutService(conversionSvc, 15*time.Minute)

	e := echo.New()
	routers.Register(e, &routers.Controllers{
		Health:   controllers.NewHealthController(),
		Convert:  controllers.NewConvertController(conversionSvc),
		Products: controllers.NewProductsController(productSvc),
		Rates:    controllers.NewRatesController(conversionSvc),
		Checkout: controllers.NewCheckoutController(checkoutSvc, productSvc),
	})
	return e
}

func TestConvert_ValidNGNtoKES(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	body := `{"amount":"10000","from_currency":"NGN","to_currency":"KES"}`
	req := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/convert", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var resp response.ConvertResponse
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "10000.00", resp.OriginalAmount) // ISO 4217: NGN has 2 decimal places
	assert.Equal(t, "NGN", resp.FromCurrency)
	assert.Equal(t, "KES", resp.ToCurrency)
	assert.Equal(t, int32(2), resp.CurrencyPrecision)
	assert.NotEmpty(t, resp.ConvertedAmount)
	assert.NotEmpty(t, resp.ExchangeRate)
	assert.Equal(t, "2.5", resp.MarkupPercent)
	assert.NotEmpty(t, resp.RateTimestamp)
	assert.NotEmpty(t, resp.ExpiresAt)
}

func TestConvert_SameCurrency(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	body := `{"amount":"500.50","from_currency":"NGN","to_currency":"NGN"}`
	req := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/convert", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var resp response.ConvertResponse
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "500.50", resp.OriginalAmount)  // Precision-formatted
	assert.Equal(t, "500.50", resp.ConvertedAmount) // Same currency: no conversion
	assert.Equal(t, "1.000000", resp.ExchangeRate)
	assert.Equal(t, "1.000000", resp.BaseRate)
	assert.Equal(t, "0", resp.MarkupPercent)
	assert.Equal(t, "0.00", resp.MarkupApplied) // Zero markup, still formatted
}

func TestConvert_UnsupportedCurrency(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	body := `{"amount":"100","from_currency":"BTC","to_currency":"KES"}`
	req := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/convert", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	var errResp response.ErrorResponse
	err := json.Unmarshal(rec.Body.Bytes(), &errResp)
	require.NoError(t, err)
	assert.Equal(t, "UNSUPPORTED_CURRENCY", errResp.Code)
	assert.Contains(t, errResp.Message, "BTC")
	assert.NotEmpty(t, errResp.SupportedCurrencies)
}

func TestConvert_InvalidAmount(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	body := `{"amount":"not-a-number","from_currency":"NGN","to_currency":"KES"}`
	req := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/convert", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	var errResp response.ErrorResponse
	err := json.Unmarshal(rec.Body.Bytes(), &errResp)
	require.NoError(t, err)
	assert.Equal(t, "INVALID_AMOUNT", errResp.Code)
}

func TestConvert_NegativeAmount(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	body := `{"amount":"-50","from_currency":"NGN","to_currency":"KES"}`
	req := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/convert", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	var errResp response.ErrorResponse
	err := json.Unmarshal(rec.Body.Bytes(), &errResp)
	require.NoError(t, err)
	assert.Equal(t, "INVALID_AMOUNT", errResp.Code)
}

func TestConvert_MissingFields(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	body := `{"amount":"100"}`
	req := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/convert", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	var errResp response.ErrorResponse
	err := json.Unmarshal(rec.Body.Bytes(), &errResp)
	require.NoError(t, err)
	assert.Equal(t, "MISSING_FIELDS", errResp.Code)
}
