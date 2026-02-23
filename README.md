# Zafari Checkout - Multi-Currency Checkout Engine

A multi-currency checkout prototype that shows prices in the shopper's local currency with full conversion transparency and simulates payment in the correct currency.

## Problem

Zafari loses 41% of cross-border checkouts due to currency confusion, hidden markups, and authorization failures.

## Solution

- Show prices in the shopper's local currency
- Full transparency: mid-market rate, markup %, and markup cost displayed clearly
- Rate locking for 15-minute checkout sessions
- Real-time currency conversion via open.er-api.com

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.23 + Echo v4 |
| Decimal math | shopspring/decimal |
| FX data | open.er-api.com (free, no API key) |
| Frontend | Vite + React 18 + TypeScript |
| Styling | Tailwind CSS v3 |
| Testing | testify (Go) |

## Quick Start

### Backend

```bash
cd /path/to/zafari-checkout
go run main.go
# Server starts on :8080
```

### Frontend

```bash
cd frontend
npm install
npm run dev
# Vite dev server on :5173 (proxies API to :8080)
```

Open http://localhost:5173 in your browser.

## API Endpoints

Base path: `/zafari-checkout`

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health-check` | Health check |
| POST | `/v1/convert` | Convert amount between currencies |
| GET | `/v1/rates?base=USD` | Get all supported rates |
| GET | `/v1/products` | List sample products |
| GET | `/v1/products/:id` | Get single product |
| POST | `/v1/checkout` | Create checkout session (locks rates) |
| GET | `/v1/checkout/:session_id` | Get session status |
| POST | `/v1/checkout/:session_id/pay` | Simulate payment |

### Example: Convert Currency

```bash
curl -X POST http://localhost:8080/zafari-checkout/v1/convert \
  -H 'Content-Type: application/json' \
  -d '{"amount":"450000","from_currency":"NGN","to_currency":"KES"}'
```

### Example: Full Checkout Flow

```bash
# 1. Create checkout session
curl -X POST http://localhost:8080/zafari-checkout/v1/checkout \
  -H 'Content-Type: application/json' \
  -d '{"product_id":"prod-007","payment_currency":"USD"}'

# 2. Pay (use session_id from response)
curl -X POST http://localhost:8080/zafari-checkout/v1/checkout/<session_id>/pay
```

## Supported Currencies

NGN (Nigerian Naira), KES (Kenyan Shilling), ZAR (South African Rand), GHS (Ghanaian Cedi), USD (US Dollar), EUR (Euro)

## Running Tests

```bash
go test ./tests/ -v
```

## Architecture Decisions

1. **Cross-rate via USD base**: All FX rates are fetched as USD-based from open.er-api.com. Cross-rates (e.g., NGN→KES) are computed as `rate[TO] / rate[FROM]`. This avoids needing N*N rate pairs.

2. **shopspring/decimal for all financial math**: Avoids IEEE 754 floating-point errors. Matches Yuno's payment-api conventions.

3. **In-memory cache with sync.RWMutex**: FX rates are cached for 10 minutes. Read-heavy workloads benefit from RWMutex over a full Mutex. No external cache dependency for a prototype.

4. **Rate locking via checkout sessions**: When a session is created, the conversion result is stored with the session. The rate is frozen for 15 minutes, preventing price changes during checkout.

5. **ISO 4217 currency precision**: Each currency has a precision map (e.g., USD=2, JPY=0). Amounts are rounded to the target currency's precision after conversion.

6. **Markup transparency**: Every conversion response includes both the mid-market rate and the marked-up rate, plus the exact cost of the markup in the target currency. This is the core differentiator.

7. **Echo v4 + Yuno-style routing**: Routes follow `/service-name/v1/resource` convention. Controllers, services, and data layers are separated following Yuno gateway patterns.

## Assumptions

- The prototype uses in-memory storage (no database). Sessions and cache are lost on restart.
- FX rates from open.er-api.com update ~daily. The 10-minute cache TTL is conservative for a prototype.
- The default markup of 2.5% is configurable per-request via `markup_percent`.
- Payment simulation always succeeds (no card validation, no PSP integration).
- The frontend proxies API requests through Vite's dev server — in production, this would be handled by a reverse proxy or CORS.

## Features

- **Conversion Transparency**: Shows mid-market rate, markup percentage, and exact markup cost
- **Rate Locking**: 15-minute checkout sessions with locked exchange rates
- **Cross-Rate Engine**: USD-based cross-rates with configurable markup
- **ISO 4217 Precision**: Correct decimal places per currency
- **Stretch Goals**: Rate lock countdown timer, historical comparison badge, psychological threshold warnings

## Demo Script

1. Open http://localhost:5173
2. Browse 7 products across NGN, KES, ZAR, GHS, USD, EUR
3. Select "Gaming Laptop" (₦450,000 NGN)
4. Change currency dropdown to "KES" → conversion breakdown updates in real-time
5. Switch to "USD" → see ₦450,000 = ~$342.72 with 2.5% markup ($8.36)
6. Switch to "ZAR" → verify different conversion with correct ZAR precision
7. Click "Complete Purchase" → success modal shows transaction ID, amounts, rate, markup
8. Close modal → ready for next purchase

### Error scenario (via curl)
```bash
# Unsupported currency
curl -X POST http://localhost:8080/zafari-checkout/v1/convert \
  -H 'Content-Type: application/json' \
  -d '{"amount":"100","from_currency":"BTC","to_currency":"KES"}'
# Returns: {"code":"UNSUPPORTED_CURRENCY","message":"Currency 'BTC' is not supported","supported_currencies":["NGN","KES","ZAR","GHS","USD","EUR"]}
```
