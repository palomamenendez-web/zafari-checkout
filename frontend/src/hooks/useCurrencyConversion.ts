import { useState, useEffect, useRef } from 'react';
import { ConversionResult } from '../types/currency.types';
import { convertCurrency } from '../services/conversionService';

/**
 * Fetches a currency conversion whenever the product or target currency changes.
 * Uses AbortController to cancel stale requests when inputs change rapidly,
 * preventing race conditions where an old response overwrites a newer one.
 */
export function useCurrencyConversion(
  amount: string | null,
  fromCurrency: string | null,
  toCurrency: string
) {
  const [conversion, setConversion] = useState<ConversionResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const abortRef = useRef<AbortController | null>(null);

  useEffect(() => {
    if (!amount || !fromCurrency || !toCurrency) {
      setConversion(null);
      return;
    }

    // Same currency: no API call needed
    if (fromCurrency === toCurrency) {
      setConversion({
        original_amount: amount,
        from_currency: fromCurrency,
        to_currency: toCurrency,
        converted_amount: amount,
        exchange_rate: '1.000000',
        base_rate: '1.000000',
        markup_percent: '0',
        markup_applied: '0.00',
        currency_precision: 2,
        rate_timestamp: new Date().toISOString(),
        expires_at: new Date(Date.now() + 600000).toISOString(),
      });
      setLoading(false);
      setError(null);
      return;
    }

    // Cancel any in-flight conversion request for this hook
    abortRef.current?.abort();
    const controller = new AbortController();
    abortRef.current = controller;

    setLoading(true);
    setError(null);

    convertCurrency(amount, fromCurrency, toCurrency, undefined, controller.signal)
      .then((result) => {
        setConversion(result);
        setError(null);
      })
      .catch((err) => {
        if (err.name !== 'AbortError') {
          setError(err.message ?? 'Conversion failed');
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      });

    return () => controller.abort();
  }, [amount, fromCurrency, toCurrency]);

  return { conversion, loading, error };
}
