import { apiFetch } from './client';
import type {
  CreateExpensePayload,
  CreateExpenseResponse,
  ListExpensesResponse,
} from '@/types/expense';

export function listExpenses(): Promise<ListExpensesResponse> {
  return apiFetch<ListExpensesResponse>('/api/v1/expenses');
}

export function createExpense(
  payload: CreateExpensePayload,
): Promise<CreateExpenseResponse> {
  return apiFetch<CreateExpenseResponse>('/api/v1/expenses', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
}
