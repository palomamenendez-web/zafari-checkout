import { Product } from '../../types/product.types';
import { ProductCard } from './ProductCard';
import { LoadingSpinner } from '../common/LoadingSpinner';
import { ErrorMessage } from '../common/ErrorMessage';

interface ProductCatalogProps {
  products: Product[];
  loading: boolean;
  error: string | null;
  selectedProduct: Product | null;
  onSelect: (p: Product) => void;
}

export function ProductCatalog({ products, loading, error, selectedProduct, onSelect }: ProductCatalogProps) {
  if (loading) return <LoadingSpinner size="lg" />;
  if (error) return <ErrorMessage message={error} />;

  return (
    <div>
      <h2 className="mb-4 text-lg font-semibold text-gray-900">Select a product</h2>
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        {products.map((p) => (
          <ProductCard
            key={p.id}
            product={p}
            selected={selectedProduct?.id === p.id}
            onSelect={onSelect}
          />
        ))}
      </div>
    </div>
  );
}
