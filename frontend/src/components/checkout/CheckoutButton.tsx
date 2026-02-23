import { LoadingSpinner } from '../common/LoadingSpinner';

interface CheckoutButtonProps {
  disabled: boolean;
  loading: boolean;
  onClick: () => void;
  label?: string;
}

export function CheckoutButton({ disabled, loading, onClick, label = 'Complete Purchase' }: CheckoutButtonProps) {
  return (
    <button
      onClick={onClick}
      disabled={disabled || loading}
      className="w-full rounded-xl bg-zafari-600 px-6 py-3 text-sm font-semibold text-white shadow-sm transition-colors hover:bg-zafari-700 focus:outline-none focus:ring-2 focus:ring-zafari-500 focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
    >
      {loading ? <LoadingSpinner size="sm" /> : label}
    </button>
  );
}
