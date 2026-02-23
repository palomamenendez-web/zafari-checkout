export function Header() {
  return (
    <header className="border-b border-gray-200 bg-white">
      <div className="mx-auto flex max-w-7xl items-center justify-between px-4 py-4 sm:px-6">
        <div className="flex items-center gap-3">
          <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-zafari-600 text-lg font-bold text-white">
            Z
          </div>
          <div>
            <h1 className="text-lg font-semibold text-gray-900">Zafari Checkout</h1>
            <p className="text-xs text-gray-500">Multi-currency payment experience</p>
          </div>
        </div>
        <span className="rounded-full bg-zafari-50 px-3 py-1 text-xs font-medium text-zafari-700">
          Prototype
        </span>
      </div>
    </header>
  );
}
