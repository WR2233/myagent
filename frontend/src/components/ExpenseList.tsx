import type { Expense } from '@/types/expense';
import { ExpenseItem } from './ExpenseItem';

interface ExpenseListProps {
  expenses: Expense[];
  loading?: boolean;
  error?: Error | null;
}

export function ExpenseList({ expenses, loading = false, error }: ExpenseListProps) {
  if (loading && expenses.length === 0) {
    return (
      <div className="bg-white rounded-lg shadow p-8 text-center">
        <p className="text-gray-500">Loading expenses...</p>
      </div>
    );
  }

  if (error) {
    return (
      <div className="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded">
        <p className="font-semibold">Failed to load expenses</p>
        <p className="text-sm">{error.message}</p>
      </div>
    );
  }

  if (expenses.length === 0) {
    return (
      <div className="bg-white rounded-lg shadow p-8 text-center">
        <p className="text-gray-500">No expenses yet. Add one to get started!</p>
      </div>
    );
  }

  // Sort by recorded_at descending (most recent first)
  const sorted = [...expenses].sort(
    (a, b) => new Date(b.recorded_at).getTime() - new Date(a.recorded_at).getTime(),
  );

  return (
    <div className="space-y-3">
      <h2 className="text-xl font-semibold">Recent Expenses</h2>
      <div className="space-y-2">
        {sorted.map((expense) => (
          <ExpenseItem key={expense.id} expense={expense} />
        ))}
      </div>
    </div>
  );
}
