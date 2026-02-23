interface ConversionRowProps {
  label: string;
  value: string;
  secondary?: string;
  highlight?: boolean;
}

export function ConversionRow({ label, value, secondary, highlight }: ConversionRowProps) {
  return (
    <div className={`flex items-center justify-between py-2 ${highlight ? 'font-semibold' : ''}`}>
      <span className="text-sm text-gray-600">{label}</span>
      <div className="text-right">
        <span className={`text-sm ${highlight ? 'text-gray-900' : 'text-gray-800'}`}>{value}</span>
        {secondary && <p className="text-xs text-gray-400">{secondary}</p>}
      </div>
    </div>
  );
}
