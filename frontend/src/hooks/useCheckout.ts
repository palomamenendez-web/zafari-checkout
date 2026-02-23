import { useState } from 'react';
import { CheckoutSession, PaymentResult } from '../types/checkout.types';
import { createCheckoutSession, payCheckout } from '../services/checkoutService';

export function useCheckout() {
  const [session, setSession] = useState<CheckoutSession | null>(null);
  const [paymentResult, setPaymentResult] = useState<PaymentResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const createSession = async (productId: string, paymentCurrency: string) => {
    setLoading(true);
    setError(null);
    try {
      const s = await createCheckoutSession(productId, paymentCurrency);
      setSession(s);
      return s;
    } catch (err: unknown) {
      const msg = (err as { message?: string }).message ?? 'Checkout failed';
      setError(msg);
      return null;
    } finally {
      setLoading(false);
    }
  };

  const pay = async (sessionId: string) => {
    setLoading(true);
    setError(null);
    try {
      const result = await payCheckout(sessionId);
      setPaymentResult(result);
      setSession(null);
      return result;
    } catch (err: unknown) {
      const msg = (err as { message?: string }).message ?? 'Payment failed';
      setError(msg);
      return null;
    } finally {
      setLoading(false);
    }
  };

  const reset = () => {
    setSession(null);
    setPaymentResult(null);
    setError(null);
  };

  return { session, paymentResult, loading, error, createSession, pay, reset };
}
