export interface CurrencyMeta {
  code: string;
  name: string;
  symbol: string;
  flag: string;
  locale: string;
}

export interface ConversionResult {
  original_amount: string;
  from_currency: string;
  to_currency: string;
  converted_amount: string;
  exchange_rate: string;
  base_rate: string;
  markup_percent: string;
  markup_applied: string;
  currency_precision: number;
  rate_timestamp: string;
  expires_at: string;
}

export interface RatesResponse {
  base: string;
  rates: Record<string, string>;
  rate_timestamp: string;
}
