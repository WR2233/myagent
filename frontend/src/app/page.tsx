'use client';

import { useExpenses } from '@/hooks/useExpenses';
import { useCreateExpense } from '@/hooks/useCreateExpense';
import { ExpenseForm } from '@/components/ExpenseForm';
import { ExpenseList } from '@/components/ExpenseList';
import type { CreateExpensePayload } from '@/types/expense';

export default function HomePage() {
  const { expenses, loading, error, refetch } = useExpenses();
  const { create, loading: creating, error: createError } = useCreateExpense();

  const handleSubmit = async (payload: CreateExpensePayload) => {
    const result = await create(payload);
    if (result) {
      await refetch();
    }
  };

  return (
    <main className="min-h-screen bg-gray-50 py-8 px-4">
      <div className="max-w-2xl mx-auto">
        <header className="mb-8">
          <h1 className="text-4xl font-bold text-gray-900">Kakeibo</h1>
          <p className="text-gray-600 mt-2">Simple household expense tracker</p>
        </header>

        <div className="space-y-8">
          <ExpenseForm
            onSubmit={handleSubmit}
            loading={creating}
            error={createError}
          />

          <ExpenseList
            expenses={expenses}
            loading={loading}
            error={error}
          />
        </div>
      </div>
    </main>
  );
}
