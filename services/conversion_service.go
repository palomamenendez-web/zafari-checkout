package services

import (
	"fmt"
	"log"
	"time"

	"github.com/shopspring/decimal"
	"github.com/yuno/zafari-checkout/cache"
	"github.com/yuno/zafari-checkout/clients"
	"github.com/yuno/zafari-checkout/common/currency"
)

// ConversionResult holds the full breakdown of a currency conversion,
// including the base (mid-market) rate, the marked-up rate, and the
// exact cost of the markup in the target currency for transparency.
type ConversionResult struct {
	OriginalAmount  decimal.Decimal
	ConvertedAmount decimal.Decimal
	BaseRate        decimal.Decimal
	MarkedUpRate    decimal.Decimal
	MarkupPercent   decimal.Decimal
	MarkupApplied   decimal.Decimal
	FromPrecision   int32
	ToPrecision     int32
	RateTimestamp   time.Time
	ExpiresAt       time.Time
}

// ConversionService performs multi-currency conversions using cross-rates
// derived from USD-based exchange rates. All financial arithmetic uses
// shopspring/decimal to avoid IEEE 754 floating-point precision errors.
type ConversionService struct {
	fxClient      *clients.FXClient
	fxCache       *cache.FXCache
	defaultMarkup string
}

func NewConversionService(fxClient *clients.FXClient, fxCache *cache.FXCache, defaultMarkup string) *ConversionService {
	return &ConversionService{
		fxClient:      fxClient,
		fxCache:       fxCache,
		defaultMarkup: defaultMarkup,
	}
}

// Convert performs the core multi-currency conversion algorithm:
//  1. Fetch USD-based rates (from cache or external API)
//  2. Compute cross-rate: rate(FROM→TO) = usdRates[TO] / usdRates[FROM]
//  3. Apply markup: markedUpRate = baseRate * (1 + markupPercent/100)
//  4. Convert: convertedAmount = originalAmount * markedUpRate
//  5. Round to target currency's ISO 4217 precision
//  6. Calculate markup cost = convertedWithMarkup - convertedWithout
func (s *ConversionService) Convert(amount decimal.Decimal, from, to, markupStr string) (*ConversionResult, error) {
	fromPrecision := currency.GetPrecision(from)
	toPrecision := currency.GetPrecision(to)

	// Same-currency: no conversion needed
	if from == to {
		rounded := amount.Round(toPrecision)
		now := time.Now()
		return &ConversionResult{
			OriginalAmount:  amount,
			ConvertedAmount: rounded,
			BaseRate:        decimal.NewFromInt(1),
			MarkedUpRate:    decimal.NewFromInt(1),
			MarkupPercent:   decimal.Zero,
			MarkupApplied:   decimal.Zero,
			FromPrecision:   fromPrecision,
			ToPrecision:     toPrecision,
			RateTimestamp:   now,
			ExpiresAt:       now.Add(10 * time.Minute),
		}, nil
	}

	rates, err := s.getRates()
	if err != nil {
		return nil, err
	}

	fromRate, ok := rates[from]
	if !ok {
		return nil, fmt.Errorf("unsupported currency: %s", from)
	}
	toRate, ok := rates[to]
	if !ok {
		return nil, fmt.Errorf("unsupported currency: %s", to)
	}

	// Step 2: Cross-rate via USD base. Both rates are USD-based, so
	// rate(FROM→TO) = usdRates[TO] / usdRates[FROM].
	// We convert from float64 (API format) to Decimal for precise arithmetic.
	fromDec := decimal.NewFromFloat(fromRate)
	toDec := decimal.NewFromFloat(toRate)
	baseRate := toDec.Div(fromDec)

	// Step 3: Parse and apply markup
	markup := decimal.RequireFromString(s.defaultMarkup)
	if markupStr != "" {
		markup, err = decimal.NewFromString(markupStr)
		if err != nil {
			return nil, fmt.Errorf("invalid markup_percent: %s", markupStr)
		}
	}

	// markedUpRate = baseRate * (1 + markupPercent / 100)
	hundred := decimal.NewFromInt(100)
	markupFactor := decimal.NewFromInt(1).Add(markup.Div(hundred))
	markedUpRate := baseRate.Mul(markupFactor)

	// Step 4: Convert amount at the marked-up rate
	convertedAmount := amount.Mul(markedUpRate)

	// Step 5: Also compute amount at the base rate (for markup transparency)
	convertedWithoutMarkup := amount.Mul(baseRate)

	// Step 6: Round both to target currency's ISO 4217 precision,
	// then compute markup cost as the difference
	convertedAmount = convertedAmount.Round(toPrecision)
	convertedWithoutMarkup = convertedWithoutMarkup.Round(toPrecision)
	markupApplied := convertedAmount.Sub(convertedWithoutMarkup)

	rateTimestamp := s.fxCache.GetTimestamp()
	if rateTimestamp.IsZero() {
		rateTimestamp = time.Now()
	}

	return &ConversionResult{
		OriginalAmount:  amount,
		ConvertedAmount: convertedAmount,
		BaseRate:        baseRate,
		MarkedUpRate:    markedUpRate,
		MarkupPercent:   markup,
		MarkupApplied:   markupApplied,
		FromPrecision:   fromPrecision,
		ToPrecision:     toPrecision,
		RateTimestamp:   rateTimestamp,
		ExpiresAt:       rateTimestamp.Add(10 * time.Minute),
	}, nil
}

// GetRates returns cross-rates for all supported currencies relative to a base currency.
func (s *ConversionService) GetRates(base string) (map[string]string, time.Time, error) {
	rates, err := s.getRates()
	if err != nil {
		return nil, time.Time{}, err
	}

	baseRate, ok := rates[base]
	if !ok {
		return nil, time.Time{}, fmt.Errorf("unsupported currency: %s", base)
	}

	// Compute cross-rate for each supported currency relative to the requested base
	baseDec := decimal.NewFromFloat(baseRate)
	result := make(map[string]string)
	for _, cur := range currency.SupportedCurrencies {
		r, ok := rates[cur]
		if !ok {
			continue
		}
		crossRate := decimal.NewFromFloat(r).Div(baseDec)
		result[cur] = crossRate.StringFixed(6)
	}

	return result, s.fxCache.GetTimestamp(), nil
}

// getRates returns USD-based FX rates, preferring the in-memory cache.
// If the cache has expired, it fetches fresh rates from the external API.
// On API failure, it falls back to stale cached rates if available.
func (s *ConversionService) getRates() (map[string]float64, error) {
	// Check cache first (within TTL)
	if cached, ok := s.fxCache.Get(); ok {
		return cached.Rates, nil
	}

	// Cache expired or empty — fetch from external API
	resp, err := s.fxClient.FetchRates()
	if err != nil {
		// Graceful degradation: use stale cache if available
		if stale := s.fxCache.GetStale(); stale != nil {
			log.Printf("[WARN] FX API unavailable, using stale rates from %s: %v",
				stale.FetchedAt.Format(time.RFC3339), err)
			return stale.Rates, nil
		}
		return nil, fmt.Errorf("FX rates unavailable: %w", err)
	}

	s.fxCache.Set(resp.Rates)
	return resp.Rates, nil
}
