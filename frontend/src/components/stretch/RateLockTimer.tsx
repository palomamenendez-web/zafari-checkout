import { useRateLock } from '../../hooks/useRateLock';

interface RateLockTimerProps {
  expiresAt: string;
}

export function RateLockTimer({ expiresAt }: RateLockTimerProps) {
  const { minutes, seconds, progress, isExpired } = useRateLock(expiresAt);

  if (isExpired) {
    return (
      <div className="rounded-lg border border-red-200 bg-red-50 p-3 text-center text-sm text-red-700">
        Rate lock expired. Refresh to get new rates.
      </div>
    );
  }

  return (
    <div className="rounded-lg border border-gray-200 bg-white p-3">
      <div className="mb-2 flex items-center justify-between text-xs">
        <span className="text-gray-500">Rate locked for</span>
        <span className="font-mono font-medium text-gray-900">
          {String(minutes).padStart(2, '0')}:{String(seconds).padStart(2, '0')}
        </span>
      </div>
      <div className="h-1.5 overflow-hidden rounded-full bg-gray-200">
        <div
          className={`h-full rounded-full transition-all duration-1000 ${
            progress > 30 ? 'bg-zafari-500' : progress > 10 ? 'bg-yellow-500' : 'bg-red-500'
          }`}
          style={{ width: `${progress}%` }}
        />
      </div>
    </div>
  );
}
