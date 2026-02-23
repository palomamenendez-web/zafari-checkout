import { CURRENCIES } from '../../constants/currencies';

interface CurrencySelectorProps {
  value: string;
  onChange: (code: string) => void;
}

export function CurrencySelector({ value, onChange }: CurrencySelectorProps) {
  return (
    <div>
      <label className="mb-2 block text-sm font-medium text-gray-700">
        Pay in your currency
      </label>
      <select
        value={value}
        onChange={(e) => onChange(e.target.value)}
        className="w-full rounded-lg border border-gray-300 bg-white px-4 py-2.5 text-sm font-medium text-gray-900 shadow-sm transition-colors hover:border-gray-400 focus:border-zafari-500 focus:outline-none focus:ring-2 focus:ring-zafari-500/20"
      >
        {CURRENCIES.map((c) => (
          <option key={c.code} value={c.code}>
            {c.flag} {c.code} — {c.name}
          </option>
        ))}
      </select>
    </div>
  );
}
