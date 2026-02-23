import { PaymentResult } from '../../types/checkout.types';
import { useCurrencyFormatter } from '../../hooks/useCurrencyFormatter';
import { getCurrencyMeta } from '../../constants/currencies';

interface CheckoutSummaryProps {
  result: PaymentResult;
  onClose: () => void;
}

export function CheckoutSummary({ result, onClose }: CheckoutSummaryProps) {
  const { format } = useCurrencyFormatter();
  const fromMeta = getCurrencyMeta(result.original_currency);
  const toMeta = getCurrencyMeta(result.charged_currency);

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div className="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl">
        <div className="mb-4 flex items-center justify-center">
          <div className="flex h-16 w-16 items-center justify-center rounded-full bg-zafari-100">
            <svg className="h-8 w-8 text-zafari-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M5 13l4 4L19 7" />
            </svg>
          </div>
        </div>

        <h2 className="mb-1 text-center text-xl font-semibold text-gray-900">Payment Successful</h2>
        <p className="mb-6 text-center text-sm text-gray-500">Transaction {result.transaction_id}</p>

        <div className="mb-6 space-y-3 rounded-xl bg-gray-50 p-4">
          <div className="text-center">
            <p className="text-sm text-gray-500">{result.product.name}</p>
            <p className="text-xs text-gray-400">{result.product.merchant}</p>
          </div>
          <div className="border-t border-gray-200 pt-3">
            <div className="flex justify-between text-sm">
              <span className="text-gray-600">Original price</span>
              <span>{fromMeta?.flag} {format(result.original_amount, result.original_currency)}</span>
            </div>
            <div className="flex justify-between text-sm">
              <span className="text-gray-600">You were charged</span>
              <span className="font-semibold">{toMeta?.flag} {format(result.charged_amount, result.charged_currency)}</span>
            </div>
            <div className="flex justify-between text-sm">
              <span className="text-gray-600">Exchange rate</span>
              <span>1 {result.original_currency} = {result.exchange_rate} {result.charged_currency}</span>
            </div>
            <div className="flex justify-between text-sm">
              <span className="text-gray-600">Markup ({result.markup_percent}%)</span>
              <span>{format(result.markup_applied, result.charged_currency)}</span>
            </div>
          </div>
        </div>

        <button
          onClick={onClose}
          className="w-full rounded-xl bg-gray-900 px-6 py-3 text-sm font-semibold text-white transition-colors hover:bg-gray-800"
        >
          Done
        </button>
      </div>
    </div>
  );
}
