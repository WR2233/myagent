export type ExpenseCategory = 'food' | 'transport' | 'utility' | 'entertainment' | 'other';

export const EXPENSE_CATEGORIES: ExpenseCategory[] = [
  'food',
  'transport',
  'utility',
  'entertainment',
  'other',
];

export const CATEGORY_LABELS: Record<ExpenseCategory, string> = {
  food: 'Food & Dining',
  transport: 'Transportation',
  utility: 'Utilities',
  entertainment: 'Entertainment',
  other: 'Other',
};

export interface Expense {
  id: string;
  amount_cents: number;
  currency: string;
  category: ExpenseCategory;
  description: string;
  recorded_at: string;
}

export interface CreateExpensePayload {
  amount_cents: number;
  currency: string;
  category: ExpenseCategory;
  description?: string;
}

export interface ListExpensesResponse {
  expenses: Expense[];
}

export type CreateExpenseResponse = Expense;
