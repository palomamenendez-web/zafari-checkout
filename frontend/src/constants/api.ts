const BASE = '/zafari-checkout/v1';

export const API = {
  CONVERT: `${BASE}/convert`,
  RATES: `${BASE}/rates`,
  PRODUCTS: `${BASE}/products`,
  PRODUCT: (id: string) => `${BASE}/products/${id}`,
  CHECKOUT: `${BASE}/checkout`,
  CHECKOUT_SESSION: (id: string) => `${BASE}/checkout/${id}`,
  CHECKOUT_PAY: (id: string) => `${BASE}/checkout/${id}/pay`,
} as const;
