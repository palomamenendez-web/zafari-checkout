import { ConversionResult } from '../../types/currency.types';
import { useCurrencyFormatter } from '../../hooks/useCurrencyFormatter';
import { getCurrencyMeta } from '../../constants/currencies';
import { ConversionRow } from './ConversionRow';
import { LoadingSpinner } from '../common/LoadingSpinner';

interface ConversionBreakdownProps {
  conversion: ConversionResult | null;
  loading: boolean;
}

export function ConversionBreakdown({ conversion, loading }: ConversionBreakdownProps) {
  const { format } = useCurrencyFormatter();

  if (loading) {
    return (
      <div className="rounded-xl border border-gray-200 bg-white p-4">
        <h3 className="mb-3 text-sm font-semibold text-gray-900">Conversion Breakdown</h3>
        <LoadingSpinner size="sm" />
      </div>
    );
  }

  if (!conversion) {
    return (
      <div className="rounded-xl border border-dashed border-gray-300 bg-gray-50 p-4 text-center text-sm text-gray-500">
        Select a product to see the conversion breakdown
      </div>
    );
  }

  const fromMeta = getCurrencyMeta(conversion.from_currency);
  const toMeta = getCurrencyMeta(conversion.to_currency);
  const isSameCurrency = conversion.from_currency === conversion.to_currency;

  return (
    <div className="rounded-xl border border-gray-200 bg-white p-4">
      <div className="mb-3 flex items-center justify-between">
        <h3 className="text-sm font-semibold text-gray-900">Conversion Breakdown</h3>
        <span className="rounded-full bg-zafari-50 px-2 py-0.5 text-xs text-zafari-700">
          Transparent pricing
        </span>
      </div>

      <div className="divide-y divide-gray-100">
        <ConversionRow
          label={`Original price (${fromMeta?.flag ?? ''} ${conversion.from_currency})`}
          value={format(conversion.original_amount, conversion.from_currency)}
        />

        {!isSameCurrency && (
          <>
            <ConversionRow
              label="Mid-market rate"
              value={`1 ${conversion.from_currency} = ${conversion.base_rate} ${conversion.to_currency}`}
            />
            <ConversionRow
              label="Markup"
              value={`${conversion.markup_percent}%`}
              secondary={`+${format(conversion.markup_applied, conversion.to_currency)}`}
            />
            <ConversionRow
              label="Applied rate"
              value={`1 ${conversion.from_currency} = ${conversion.exchange_rate} ${conversion.to_currency}`}
            />
          </>
        )}

        <div className="pt-2">
          <ConversionRow
            label={`You pay (${toMeta?.flag ?? ''} ${conversion.to_currency})`}
            value={format(conversion.converted_amount, conversion.to_currency)}
            highlight
          />
        </div>
      </div>

      <p className="mt-3 text-xs text-gray-400">
        Rate valid until {new Date(conversion.expires_at).toLocaleTimeString()}
      </p>
    </div>
  );
}
