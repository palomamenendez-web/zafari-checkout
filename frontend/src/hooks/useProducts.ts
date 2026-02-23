import { useState, useEffect } from 'react';
import { Product } from '../types/product.types';
import { fetchProducts } from '../services/productService';

export function useProducts() {
  const [products, setProducts] = useState<Product[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetchProducts()
      .then((res) => setProducts(res.products))
      .catch((err) => setError(err.message ?? 'Failed to load products'))
      .finally(() => setLoading(false));
  }, []);

  return { products, loading, error };
}
