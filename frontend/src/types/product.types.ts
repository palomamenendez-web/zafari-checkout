export interface Product {
  id: string;
  name: string;
  price: string;
  currency: string;
  merchant: string;
  image: string;
}

export interface ProductListResponse {
  products: Product[];
}
