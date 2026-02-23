import { api } from './api';
import { API } from '../constants/api';
import { ConversionResult } from '../types/currency.types';

export const convertCurrency = (
  amount: string,
  fromCurrency: string,
  toCurrency: string,
  markupPercent?: string,
  signal?: AbortSignal
): Promise<ConversionResult> =>
  api.post<ConversionResult>(
    API.CONVERT,
    {
      amount,
      from_currency: fromCurrency,
      to_currency: toCurrency,
      markup_percent: markupPercent,
    },
    signal
  );
