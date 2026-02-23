package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuno/zafari-checkout/response"
)

func TestProducts_ListAll(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	req := httptest.NewRequest(http.MethodGet, "/zafari-checkout/v1/products", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var resp response.ProductListResponse
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, 7, len(resp.Products), "expected 7 products in the catalog")

	first := resp.Products[0]
	assert.NotEmpty(t, first.ID)
	assert.NotEmpty(t, first.Name)
	assert.NotEmpty(t, first.Price)
	assert.NotEmpty(t, first.Currency)
	assert.NotEmpty(t, first.Merchant)
	assert.NotEmpty(t, first.Image)
}

func TestProducts_GetSingleProduct(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	req := httptest.NewRequest(http.MethodGet, "/zafari-checkout/v1/products/prod-001", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var resp response.ProductResponse
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "prod-001", resp.ID)
	assert.Equal(t, "Afrobeats Vinyl Record", resp.Name)
	assert.Equal(t, "4500", resp.Price)
	assert.Equal(t, "NGN", resp.Currency)
	assert.Equal(t, "Lagos Music Co", resp.Merchant)
	assert.Equal(t, "vinyl", resp.Image)
}

func TestProducts_GetSecondProduct(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	req := httptest.NewRequest(http.MethodGet, "/zafari-checkout/v1/products/prod-002", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var resp response.ProductResponse
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "prod-002", resp.ID)
	assert.Equal(t, "Safari Binoculars", resp.Name)
	assert.Equal(t, "8500", resp.Price)
	assert.Equal(t, "KES", resp.Currency)
	assert.Equal(t, "Nairobi Outdoors", resp.Merchant)
}

func TestProducts_NotFound(t *testing.T) {
	mockFX := newMockFXServer()
	defer mockFX.Close()
	e := setupTestServer(mockFX.URL)

	req := httptest.NewRequest(http.MethodGet, "/zafari-checkout/v1/products/prod-999", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	var errResp response.ErrorResponse
	err := json.Unmarshal(rec.Body.Bytes(), &errResp)
	require.NoError(t, err)
	assert.Equal(t, "PRODUCT_NOT_FOUND", errResp.Code)
	assert.Contains(t, errResp.Message, "prod-999")
}
