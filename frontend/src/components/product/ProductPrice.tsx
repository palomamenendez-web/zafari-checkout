import { useCurrencyFormatter } from '../../hooks/useCurrencyFormatter';

interface ProductPriceProps {
  price: string;
  currency: string;
  className?: string;
}

export function ProductPrice({ price, currency, className = '' }: ProductPriceProps) {
  const { format } = useCurrencyFormatter();
  return <span className={className}>{format(price, currency)}</span>;
}
