'use client';

import { useState, useEffect, useCallback } from 'react';
import { listExpenses } from '@/lib/api/expenses';
import type { Expense } from '@/types/expense';

export function useExpenses() {
  const [expenses, setExpenses] = useState<Expense[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<Error | null>(null);

  const fetch = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await listExpenses();
      setExpenses(data.expenses);
    } catch (e) {
      setError(e instanceof Error ? e : new Error('Unknown error'));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetch();
  }, [fetch]);

  return { expenses, loading, error, refetch: fetch };
}
