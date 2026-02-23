import { ConversionResult } from './currency.types';
import { Product } from './product.types';

export interface CheckoutSession {
  session_id: string;
  status: 'PENDING' | 'COMPLETED' | 'EXPIRED';
  product: Product;
  payment_currency: string;
  conversion: ConversionResult;
  created_at: string;
  expires_at: string;
}

export interface PaymentResult {
  session_id: string;
  status: string;
  product: Product;
  original_amount: string;
  original_currency: string;
  charged_amount: string;
  charged_currency: string;
  exchange_rate: string;
  markup_percent: string;
  markup_applied: string;
  transaction_id: string;
  completed_at: string;
}

export interface ApiError {
  code: string;
  message: string;
  supported_currencies?: string[];
}
