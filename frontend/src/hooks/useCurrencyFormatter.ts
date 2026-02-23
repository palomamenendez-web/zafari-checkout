import { useCallback } from 'react';
import { getCurrencyMeta } from '../constants/currencies';

/**
 * Formats monetary amounts using Intl.NumberFormat with the correct
 * locale and currency symbol. Uses the currency's standard fraction
 * digits (e.g., 2 for USD/EUR, 0 for JPY).
 */
export function useCurrencyFormatter() {
  const format = useCallback((amount: string | number, currencyCode: string): string => {
    const meta = getCurrencyMeta(currencyCode);
    const locale = meta?.locale ?? 'en-US';
    const num = typeof amount === 'string' ? parseFloat(amount) : amount;

    try {
      return new Intl.NumberFormat(locale, {
        style: 'currency',
        currency: currencyCode,
      }).format(num);
    } catch {
      return `${meta?.symbol ?? ''}${num.toLocaleString()}`;
    }
  }, []);

  return { format };
}
