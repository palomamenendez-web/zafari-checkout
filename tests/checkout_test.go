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

func setupTestServerWithTTL(fxServerURL string, sessionTTL time.Duration) *echo.Echo {
	fxClient := clients.NewFXClient(fxServerURL)
	fxCache := cache.NewFXCache(10 * time.Minute)
	conversionSvc := services.NewConversionService(fxClient, fxCache, "2.5")
	productSvc := services.NewProductService()
	checkoutSvc := services.NewCheckoutService(conversionSvc, sessionTTL)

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

func TestCheckout_CreateSession(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	body := `{"product_id":"prod-001","payment_currency":"KES"}`
	req := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/checkout", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	var resp response.CheckoutSessionResponse
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.NotEmpty(t, resp.SessionID)
	assert.Equal(t, "PENDING", resp.Status)
	assert.Equal(t, "prod-001", resp.Product.ID)
	assert.Equal(t, "Afrobeats Vinyl Record", resp.Product.Name)
	assert.Equal(t, "KES", resp.PaymentCurrency)
	assert.Equal(t, "4500.00", resp.Conversion.OriginalAmount)
	assert.Equal(t, "NGN", resp.Conversion.FromCurrency)
	assert.Equal(t, "KES", resp.Conversion.ToCurrency)
	assert.NotEmpty(t, resp.Conversion.ConvertedAmount)
	assert.NotEmpty(t, resp.Conversion.ExchangeRate)
	assert.NotEmpty(t, resp.CreatedAt)
	assert.NotEmpty(t, resp.ExpiresAt)
}

func TestCheckout_GetSession(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	body := `{"product_id":"prod-002","payment_currency":"USD"}`
	createReq := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/checkout", strings.NewReader(body))
	createReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	createRec := httptest.NewRecorder()
	e.ServeHTTP(createRec, createReq)
	require.Equal(t, http.StatusCreated, createRec.Code)

	var createResp response.CheckoutSessionResponse
	err := json.Unmarshal(createRec.Body.Bytes(), &createResp)
	require.NoError(t, err)
	sessionID := createResp.SessionID
	require.NotEmpty(t, sessionID)

	getReq := httptest.NewRequest(http.MethodGet, "/zafari-checkout/v1/checkout/"+sessionID, nil)
	getRec := httptest.NewRecorder()
	e.ServeHTTP(getRec, getReq)

	assert.Equal(t, http.StatusOK, getRec.Code)
	var getResp response.CheckoutSessionResponse
	err = json.Unmarshal(getRec.Body.Bytes(), &getResp)
	require.NoError(t, err)
	assert.Equal(t, sessionID, getResp.SessionID)
	assert.Equal(t, "PENDING", getResp.Status)
	assert.Equal(t, "prod-002", getResp.Product.ID)
	assert.Equal(t, "USD", getResp.PaymentCurrency)
}

func TestCheckout_Pay(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	body := `{"product_id":"prod-003","payment_currency":"USD"}`
	createReq := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/checkout", strings.NewReader(body))
	createReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	createRec := httptest.NewRecorder()
	e.ServeHTTP(createRec, createReq)
	require.Equal(t, http.StatusCreated, createRec.Code)

	var createResp response.CheckoutSessionResponse
	err := json.Unmarshal(createRec.Body.Bytes(), &createResp)
	require.NoError(t, err)
	sessionID := createResp.SessionID

	payReq := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/checkout/"+sessionID+"/pay", nil)
	payRec := httptest.NewRecorder()
	e.ServeHTTP(payRec, payReq)

	assert.Equal(t, http.StatusOK, payRec.Code)
	var payResp response.PaymentResultResponse
	err = json.Unmarshal(payRec.Body.Bytes(), &payResp)
	require.NoError(t, err)
	assert.Equal(t, sessionID, payResp.SessionID)
	assert.Equal(t, "COMPLETED", payResp.Status)
	assert.Equal(t, "prod-003", payResp.Product.ID)
	assert.Equal(t, "Kente Cloth Bundle", payResp.Product.Name)
	assert.Equal(t, "250.00", payResp.OriginalAmount)
	assert.Equal(t, "GHS", payResp.OriginalCurrency)
	assert.Equal(t, "USD", payResp.ChargedCurrency)
	assert.NotEmpty(t, payResp.ChargedAmount)
	assert.NotEmpty(t, payResp.ExchangeRate)
	assert.NotEmpty(t, payResp.TransactionID)
	assert.Contains(t, payResp.TransactionID, "txn_")
	assert.NotEmpty(t, payResp.CompletedAt)
}

func TestCheckout_ExpiredSession(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServerWithTTL(mockFX.URL, 1*time.Millisecond)

	body := `{"product_id":"prod-001","payment_currency":"KES"}`
	createReq := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/checkout", strings.NewReader(body))
	createReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	createRec := httptest.NewRecorder()
	e.ServeHTTP(createRec, createReq)
	require.Equal(t, http.StatusCreated, createRec.Code)

	var createResp response.CheckoutSessionResponse
	err := json.Unmarshal(createRec.Body.Bytes(), &createResp)
	require.NoError(t, err)
	sessionID := createResp.SessionID

	time.Sleep(10 * time.Millisecond)

	payReq := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/checkout/"+sessionID+"/pay", nil)
	payRec := httptest.NewRecorder()
	e.ServeHTTP(payRec, payReq)

	assert.Equal(t, http.StatusBadRequest, payRec.Code)
	var errResp response.ErrorResponse
	err = json.Unmarshal(payRec.Body.Bytes(), &errResp)
	require.NoError(t, err)
	assert.Equal(t, "SESSION_EXPIRED", errResp.Code)
}

func TestCheckout_SessionNotFound(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	getReq := httptest.NewRequest(http.MethodGet, "/zafari-checkout/v1/checkout/non-existent-id", nil)
	getRec := httptest.NewRecorder()
	e.ServeHTTP(getRec, getReq)

	assert.Equal(t, http.StatusNotFound, getRec.Code)
	var errResp response.ErrorResponse
	err := json.Unmarshal(getRec.Body.Bytes(), &errResp)
	require.NoError(t, err)
	assert.Equal(t, "SESSION_NOT_FOUND", errResp.Code)
}

func TestCheckout_PaySessionNotFound(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	payReq := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/checkout/fake-session/pay", nil)
	payRec := httptest.NewRecorder()
	e.ServeHTTP(payRec, payReq)

	assert.Equal(t, http.StatusNotFound, payRec.Code)
	var errResp response.ErrorResponse
	err := json.Unmarshal(payRec.Body.Bytes(), &errResp)
	require.NoError(t, err)
	assert.Equal(t, "SESSION_NOT_FOUND", errResp.Code)
}

func TestCheckout_PayAlreadyCompleted(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	body := `{"product_id":"prod-005","payment_currency":"NGN"}`
	createReq := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/checkout", strings.NewReader(body))
	createReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	createRec := httptest.NewRecorder()
	e.ServeHTTP(createRec, createReq)
	require.Equal(t, http.StatusCreated, createRec.Code)

	var createResp response.CheckoutSessionResponse
	err := json.Unmarshal(createRec.Body.Bytes(), &createResp)
	require.NoError(t, err)
	sessionID := createResp.SessionID

	payReq1 := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/checkout/"+sessionID+"/pay", nil)
	payRec1 := httptest.NewRecorder()
	e.ServeHTTP(payRec1, payReq1)
	require.Equal(t, http.StatusOK, payRec1.Code)

	payReq2 := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/checkout/"+sessionID+"/pay", nil)
	payRec2 := httptest.NewRecorder()
	e.ServeHTTP(payRec2, payReq2)

	assert.Equal(t, http.StatusBadRequest, payRec2.Code)
	var errResp response.ErrorResponse
	err = json.Unmarshal(payRec2.Body.Bytes(), &errResp)
	require.NoError(t, err)
	assert.Equal(t, "SESSION_ALREADY_COMPLETED", errResp.Code)
}

func TestCheckout_InvalidProductID(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	body := `{"product_id":"prod-999","payment_currency":"KES"}`
	req := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/checkout", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	var errResp response.ErrorResponse
	err := json.Unmarshal(rec.Body.Bytes(), &errResp)
	require.NoError(t, err)
	assert.Equal(t, "PRODUCT_NOT_FOUND", errResp.Code)
}

func TestCheckout_UnsupportedPaymentCurrency(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	body := `{"product_id":"prod-001","payment_currency":"BTC"}`
	req := httptest.NewRequest(http.MethodPost, "/zafari-checkout/v1/checkout", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	var errResp response.ErrorResponse
	err := json.Unmarshal(rec.Body.Bytes(), &errResp)
	require.NoError(t, err)
	assert.Equal(t, "UNSUPPORTED_CURRENCY", errResp.Code)
}
