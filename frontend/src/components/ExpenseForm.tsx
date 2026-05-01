'use client';

import { useState, FormEvent } from 'react';
import type { CreateExpensePayload, ExpenseCategory } from '@/types/expense';
import { EXPENSE_CATEGORIES, CATEGORY_LABELS } from '@/types/expense';

interface ExpenseFormProps {
  onSubmit: (payload: CreateExpensePayload) => Promise<void>;
  loading?: boolean;
  error?: Error | null;
}

export function ExpenseForm({ onSubmit, loading = false, error }: ExpenseFormProps) {
  const [amountCents, setAmountCents] = useState('');
  const [currency, setCurrency] = useState('JPY');
  const [category, setCategory] = useState<ExpenseCategory>('food');
  const [description, setDescription] = useState('');

  const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();

    if (!amountCents) return;

    const payload: CreateExpensePayload = {
      amount_cents: Math.round(parseFloat(amountCents) * 100),
      currency,
      category,
      description: description || undefined,
    };

    await onSubmit(payload);

    setAmountCents('');
    setDescription('');
    setCategory('food');
  };

  return (
    <form onSubmit={handleSubmit} className="bg-white rounded-lg shadow p-6 space-y-4">
      <h2 className="text-xl font-semibold">Add Expense</h2>

      <div className="grid grid-cols-2 gap-4">
        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Amount
          </label>
          <input
            type="number"
            step="0.01"
            value={amountCents}
            onChange={(e) => setAmountCents(e.target.value)}
            placeholder="0.00"
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-blue-500"
            required
            disabled={loading}
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 mb-1">
            Currency
          </label>
          <input
            type="text"
            value={currency}
            onChange={(e) => setCurrency(e.target.value.toUpperCase())}
            maxLength={3}
            className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-blue-500"
            required
            disabled={loading}
          />
        </div>
      </div>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-1">
          Category
        </label>
        <select
          value={category}
          onChange={(e) => setCategory(e.target.value as ExpenseCategory)}
          className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-blue-500"
          disabled={loading}
        >
          {EXPENSE_CATEGORIES.map((cat) => (
            <option key={cat} value={cat}>
              {CATEGORY_LABELS[cat]}
            </option>
          ))}
        </select>
      </div>

      <div>
        <label className="block text-sm font-medium text-gray-700 mb-1">
          Description (optional)
        </label>
        <input
          type="text"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
          placeholder="e.g., Lunch at ramen shop"
          className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-blue-500"
          disabled={loading}
        />
      </div>

      {error && (
        <div className="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded">
          {error.message}
        </div>
      )}

      <button
        type="submit"
        disabled={loading || !amountCents}
        className="w-full bg-blue-600 text-white font-medium py-2 rounded-md hover:bg-blue-700 disabled:bg-gray-400 disabled:cursor-not-allowed"
      >
        {loading ? 'Adding...' : 'Add Expense'}
      </button>
    </form>
  );
}
