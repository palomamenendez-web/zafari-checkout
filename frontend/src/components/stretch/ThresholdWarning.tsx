interface ThresholdWarningProps {
  convertedAmount: string;
  currency: string;
}

export function ThresholdWarning({ convertedAmount, currency }: ThresholdWarningProps) {
  const amount = parseFloat(convertedAmount);
  if (isNaN(amount)) return null;

  // Find nearest round threshold
  const thresholds = [100, 500, 1000, 5000, 10000, 50000, 100000, 500000, 1000000];
  const crossedThreshold = thresholds.find((t) => {
    const lower = t * 0.95;
    const upper = t * 1.05;
    return amount >= lower && amount <= upper && amount !== t;
  });

  if (!crossedThreshold) return null;

  const isAbove = amount > crossedThreshold;
  const diff = Math.abs(amount - crossedThreshold);

  return (
    <div className="rounded-lg border border-blue-200 bg-blue-50 p-3 text-sm text-blue-700">
      <span className="font-medium">Near {crossedThreshold.toLocaleString()} {currency}</span>
      <span className="ml-1">
        — {diff.toFixed(2)} {currency} {isAbove ? 'above' : 'below'} this threshold
      </span>
    </div>
  );
}
