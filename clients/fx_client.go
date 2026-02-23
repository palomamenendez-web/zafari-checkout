package clients

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// FXRatesResponse represents the JSON payload from open.er-api.com.
// Rates are USD-based (e.g., "NGN": 1580 means 1 USD = 1580 NGN).
type FXRatesResponse struct {
	Result         string             `json:"result"`
	BaseCode       string             `json:"base_code"`
	Rates          map[string]float64 `json:"rates"`
	TimeLastUpdate string             `json:"time_last_update_utc"`
}

// FXClient fetches exchange rates from open.er-api.com (free tier, no API key).
// The HTTP client has a 10-second timeout to avoid hanging on network issues.
type FXClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewFXClient(baseURL string) *FXClient {
	return &FXClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// FetchRates retrieves the latest USD-based exchange rates.
// Returns a structured error if the API is unreachable, returns a non-200
// status, or the response cannot be parsed.
func (c *FXClient) FetchRates() (*FXRatesResponse, error) {
	resp, err := c.httpClient.Get(c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("FX API unreachable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("FX API returned HTTP %d", resp.StatusCode)
	}

	var result FXRatesResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode FX response: %w", err)
	}

	if result.Result != "success" {
		return nil, fmt.Errorf("FX API error: result=%s", result.Result)
	}

	return &result, nil
}
