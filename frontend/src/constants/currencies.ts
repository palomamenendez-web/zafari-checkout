import { CurrencyMeta } from '../types/currency.types';

export const CURRENCIES: CurrencyMeta[] = [
  { code: 'NGN', name: 'Nigerian Naira', symbol: '\u20A6', flag: '\uD83C\uDDF3\uD83C\uDDEC', locale: 'en-NG' },
  { code: 'KES', name: 'Kenyan Shilling', symbol: 'KSh', flag: '\uD83C\uDDF0\uD83C\uDDEA', locale: 'en-KE' },
  { code: 'ZAR', name: 'South African Rand', symbol: 'R', flag: '\uD83C\uDDFF\uD83C\uDDE6', locale: 'en-ZA' },
  { code: 'GHS', name: 'Ghanaian Cedi', symbol: '\u20B5', flag: '\uD83C\uDDEC\uD83C\uDDED', locale: 'en-GH' },
  { code: 'USD', name: 'US Dollar', symbol: '$', flag: '\uD83C\uDDFA\uD83C\uDDF8', locale: 'en-US' },
  { code: 'EUR', name: 'Euro', symbol: '\u20AC', flag: '\uD83C\uDDEA\uD83C\uDDFA', locale: 'de-DE' },
];

export const getCurrencyMeta = (code: string): CurrencyMeta | undefined =>
  CURRENCIES.find((c) => c.code === code);
