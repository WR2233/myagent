'use client';

import { useState } from 'react';
import { createExpense } from '@/lib/api/expenses';
import type { CreateExpensePayload, Expense } from '@/types/expense';

export function useCreateExpense() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<Error | null>(null);

  const create = async (
    payload: CreateExpensePayload,
  ): Promise<Expense | null> => {
    setLoading(true);
    setError(null);
    try {
      return await createExpense(payload);
    } catch (e) {
      setError(e instanceof Error ? e : new Error('Unknown error'));
      return null;
    } finally {
      setLoading(false);
    }
  };

  return { create, loading, error };
}
