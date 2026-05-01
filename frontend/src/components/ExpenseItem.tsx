import type { Expense } from '@/types/expense';
import { CATEGORY_LABELS } from '@/types/expense';

interface ExpenseItemProps {
  expense: Expense;
}

export function ExpenseItem({ expense }: ExpenseItemProps) {
  const displayAmount = (expense.amount_cents / 100).toFixed(2);
  const recordedDate = new Date(expense.recorded_at).toLocaleDateString('en-US', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
  });
  const recordedTime = new Date(expense.recorded_at).toLocaleTimeString('en-US', {
    hour: '2-digit',
    minute: '2-digit',
  });

  return (
    <div className="bg-white rounded-lg shadow p-4 border-l-4 border-blue-500">
      <div className="flex justify-between items-start mb-2">
        <div>
          <h3 className="font-semibold text-gray-900">{expense.description || 'No description'}</h3>
          <p className="text-sm text-gray-500">
            {CATEGORY_LABELS[expense.category]}
          </p>
        </div>
        <div className="text-right">
          <p className="text-lg font-bold text-gray-900">
            {displayAmount} {expense.currency}
          </p>
          <p className="text-xs text-gray-500">{recordedDate}</p>
          <p className="text-xs text-gray-500">{recordedTime}</p>
        </div>
      </div>
    </div>
  );
}
