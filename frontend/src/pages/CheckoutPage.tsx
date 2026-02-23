import { useCheckoutContext } from '../context/CheckoutContext';
import { useProducts } from '../hooks/useProducts';
import { useCurrencyConversion } from '../hooks/useCurrencyConversion';
import { useCheckout } from '../hooks/useCheckout';
import { ProductCatalog } from '../components/product/ProductCatalog';
import { CurrencySelector } from '../components/currency/CurrencySelector';
import { ConversionBreakdown } from '../components/conversion/ConversionBreakdown';
import { CheckoutButton } from '../components/checkout/CheckoutButton';
import { CheckoutSummary } from '../components/checkout/CheckoutSummary';
import { RateLockTimer } from '../components/stretch/RateLockTimer';
import { HistoricalComparison } from '../components/stretch/HistoricalComparison';
import { ThresholdWarning } from '../components/stretch/ThresholdWarning';
import { ErrorMessage } from '../components/common/ErrorMessage';

export function CheckoutPage() {
  const { selectedProduct, setSelectedProduct, selectedCurrency, setSelectedCurrency } =
    useCheckoutContext();
  const { products, loading: productsLoading, error: productsError } = useProducts();
  const {
    conversion,
    loading: conversionLoading,
    error: conversionError,
  } = useCurrencyConversion(
    selectedProduct?.price ?? null,
    selectedProduct?.currency ?? null,
    selectedCurrency
  );
  const {
    session,
    paymentResult,
    loading: checkoutLoading,
    error: checkoutError,
    createSession,
    pay,
    reset,
  } = useCheckout();

  const handleCheckout = async () => {
    if (!selectedProduct) return;

    if (session) {
      await pay(session.session_id);
    } else {
      const newSession = await createSession(selectedProduct.id, selectedCurrency);
      if (newSession) {
        await pay(newSession.session_id);
      }
    }
  };

  return (
    <div className="grid grid-cols-1 gap-6 lg:grid-cols-5">
      {/* Left: Product catalog */}
      <div className="lg:col-span-3">
        <ProductCatalog
          products={products}
          loading={productsLoading}
          error={productsError}
          selectedProduct={selectedProduct}
          onSelect={setSelectedProduct}
        />
      </div>

      {/* Right: Sidebar */}
      <div className="lg:col-span-2">
        <div className="sticky top-6 space-y-4">
          <CurrencySelector value={selectedCurrency} onChange={setSelectedCurrency} />

          <ConversionBreakdown conversion={conversion} loading={conversionLoading} />

          {conversionError && <ErrorMessage message={conversionError} />}

          {conversion && conversion.from_currency !== conversion.to_currency && (
            <>
              <HistoricalComparison
                currentRate={conversion.exchange_rate}
                fromCurrency={conversion.from_currency}
                toCurrency={conversion.to_currency}
              />
              <ThresholdWarning
                convertedAmount={conversion.converted_amount}
                currency={conversion.to_currency}
              />
              {session && <RateLockTimer expiresAt={session.expires_at} />}
            </>
          )}

          {checkoutError && <ErrorMessage message={checkoutError} />}

          <CheckoutButton
            disabled={!selectedProduct || !conversion}
            loading={checkoutLoading}
            onClick={handleCheckout}
          />
        </div>
      </div>

      {/* Payment result modal */}
      {paymentResult && <CheckoutSummary result={paymentResult} onClose={reset} />}
    </div>
  );
}
