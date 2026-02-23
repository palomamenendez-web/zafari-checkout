import React, { createContext, useContext, useState, ReactNode } from 'react';
import { Product } from '../types/product.types';

interface CheckoutState {
  selectedProduct: Product | null;
  setSelectedProduct: (p: Product | null) => void;
  selectedCurrency: string;
  setSelectedCurrency: (c: string) => void;
}

const CheckoutContext = createContext<CheckoutState | null>(null);

export function CheckoutProvider({ children }: { children: ReactNode }) {
  const [selectedProduct, setSelectedProduct] = useState<Product | null>(null);
  const [selectedCurrency, setSelectedCurrency] = useState<string>('USD');

  return (
    <CheckoutContext.Provider
      value={{ selectedProduct, setSelectedProduct, selectedCurrency, setSelectedCurrency }}
    >
      {children}
    </CheckoutContext.Provider>
  );
}

export function useCheckoutContext() {
  const ctx = useContext(CheckoutContext);
  if (!ctx) throw new Error('useCheckoutContext must be used within CheckoutProvider');
  return ctx;
}
