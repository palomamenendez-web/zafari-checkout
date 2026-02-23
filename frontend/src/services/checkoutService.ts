import { api } from './api';
import { API } from '../constants/api';
import { CheckoutSession, PaymentResult } from '../types/checkout.types';

export const createCheckoutSession = (
  productId: string,
  paymentCurrency: string,
  markupPercent?: string
): Promise<CheckoutSession> =>
  api.post<CheckoutSession>(API.CHECKOUT, {
    product_id: productId,
    payment_currency: paymentCurrency,
    markup_percent: markupPercent,
  });

export const getCheckoutSession = (sessionId: string): Promise<CheckoutSession> =>
  api.get<CheckoutSession>(API.CHECKOUT_SESSION(sessionId));

export const payCheckout = (sessionId: string): Promise<PaymentResult> =>
  api.post<PaymentResult>(API.CHECKOUT_PAY(sessionId), {});
