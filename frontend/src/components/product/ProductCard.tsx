import { Product } from '../../types/product.types';
import { getCurrencyMeta } from '../../constants/currencies';
import { ProductPrice } from './ProductPrice';

const IMAGE_MAP: Record<string, string> = {
  vinyl: 'M9 19V6l12-3v13',
  binoculars: 'M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z',
  cloth: 'M20.84 4.61a5.5 5.5 0 0 0-7.78 0L12 5.67l-1.06-1.06a5.5 5.5 0 0 0-7.78 7.78l1.06 1.06L12 21.23l7.78-7.78 1.06-1.06a5.5 5.5 0 0 0 0-7.78z',
  tea: 'M17 8h1a4 4 0 1 1 0 8h-1',
  earbuds: 'M3 18v-6a9 9 0 0 1 18 0v6',
  journal: 'M4 19.5A2.5 2.5 0 0 1 6.5 17H20',
  laptop: 'M20 16V7a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v9m16 0H4m16 0 1.28 2.55a1 1 0 0 1-.9 1.45H3.62a1 1 0 0 1-.9-1.45L4 16',
};

interface ProductCardProps {
  product: Product;
  selected: boolean;
  onSelect: (p: Product) => void;
}

export function ProductCard({ product, selected, onSelect }: ProductCardProps) {
  const meta = getCurrencyMeta(product.currency);

  return (
    <button
      onClick={() => onSelect(product)}
      className={`w-full rounded-xl border-2 p-4 text-left transition-all hover:shadow-md ${
        selected
          ? 'border-zafari-500 bg-zafari-50 shadow-md'
          : 'border-gray-200 bg-white hover:border-gray-300'
      }`}
    >
      <div className="mb-3 flex h-12 w-12 items-center justify-center rounded-lg bg-gray-100">
        <svg className="h-6 w-6 text-gray-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
          <path strokeLinecap="round" strokeLinejoin="round" d={IMAGE_MAP[product.image] ?? 'M20 7l-8-4-8 4m16 0l-8 4m8-4v10l-8 4m0-10L4 7m8 4v10M4 7v10l8 4'} />
        </svg>
      </div>
      <h3 className="font-medium text-gray-900">{product.name}</h3>
      <p className="mt-1 text-xs text-gray-500">{product.merchant}</p>
      <div className="mt-2 flex items-baseline gap-2">
        <ProductPrice price={product.price} currency={product.currency} className="text-lg font-semibold text-gray-900" />
        <span className="text-xs text-gray-400">
          {meta?.flag} {product.currency}
        </span>
      </div>
    </button>
  );
}
