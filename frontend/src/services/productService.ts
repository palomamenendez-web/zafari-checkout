import { api } from './api';
import { API } from '../constants/api';
import { Product, ProductListResponse } from '../types/product.types';

export const fetchProducts = (): Promise<ProductListResponse> =>
  api.get<ProductListResponse>(API.PRODUCTS);

export const fetchProduct = (id: string): Promise<Product> =>
  api.get<Product>(API.PRODUCT(id));
