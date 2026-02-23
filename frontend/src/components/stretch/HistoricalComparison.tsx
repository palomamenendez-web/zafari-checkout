interface HistoricalComparisonProps {
  currentRate: string;
  fromCurrency: string;
  toCurrency: string;
}

export function HistoricalComparison({ currentRate, fromCurrency, toCurrency }: HistoricalComparisonProps) {
  // Simulate 7-day average (in a real app, this would come from the backend)
  const rate = parseFloat(currentRate);
  const simulatedAvg = rate * (1 + (Math.random() * 0.06 - 0.03)); // +/- 3%
  const diff = ((rate - simulatedAvg) / simulatedAvg) * 100;
  const isBetter = diff < 0;

  if (fromCurrency === toCurrency) return null;

  return (
    <div className={`rounded-lg border p-3 text-sm ${
      isBetter
        ? 'border-green-200 bg-green-50 text-green-700'
        : 'border-orange-200 bg-orange-50 text-orange-700'
    }`}>
      <span className="font-medium">
        {isBetter ? 'Better' : 'Worse'} than 7-day avg
      </span>
      <span className="ml-1">
        ({Math.abs(diff).toFixed(1)}% {isBetter ? 'lower' : 'higher'})
      </span>
    </div>
  );
}
