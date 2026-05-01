-- Migration: Create expenses table
-- Version: 001
-- Description: Creates the core expenses table with proper constraints and indexes
-- Domain: Expense aggregate root

-- Create ENUM type for category (enforces domain constraint at DB level)
CREATE TYPE expense_category AS ENUM (
  'food',
  'transport',
  'utility',
  'entertainment',
  'other'
);

-- Main expenses table
-- Maps to domain/entity/Expense aggregate root
CREATE TABLE IF NOT EXISTS expenses (
  -- Domain: ExpenseID value object
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

  -- Domain: Money value object
  -- Stored as cents (int64) to avoid floating-point precision issues
  amount_cents BIGINT NOT NULL CONSTRAINT amount_cents_positive CHECK (amount_cents > 0),
  currency VARCHAR(3) NOT NULL DEFAULT 'JPY' CONSTRAINT currency_valid CHECK (currency ~ '^[A-Z]{3}$'),

  -- Domain: Category value object
  category expense_category NOT NULL,

  -- Domain: Expense.description
  description TEXT,

  -- Domain: Expense.recordedAt
  recorded_at TIMESTAMP WITH TIME ZONE NOT NULL,

  -- Metadata
  created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Index for efficient listing (common query: find expenses by date range)
CREATE INDEX IF NOT EXISTS idx_expenses_recorded_at ON expenses(recorded_at DESC);

-- Index for filtering by category
CREATE INDEX IF NOT EXISTS idx_expenses_category ON expenses(category);

-- Index for composite queries (date + category)
CREATE INDEX IF NOT EXISTS idx_expenses_recorded_at_category ON expenses(recorded_at DESC, category);

-- Index for efficient lookups by timestamp
CREATE INDEX IF NOT EXISTS idx_expenses_created_at ON expenses(created_at DESC);

-- Enable RLS (Row-Level Security) for multi-user support
ALTER TABLE expenses ENABLE ROW LEVEL SECURITY;

-- Policy: Users can see only their own expenses (future: add user_id column)
-- For now, all authenticated users can see all expenses
CREATE POLICY "Authenticated users can view expenses" ON expenses
  FOR SELECT
  TO authenticated
  USING (true);

CREATE POLICY "Authenticated users can insert expenses" ON expenses
  FOR INSERT
  TO authenticated
  WITH CHECK (true);

CREATE POLICY "Authenticated users can update expenses" ON expenses
  FOR UPDATE
  TO authenticated
  USING (true);

CREATE POLICY "Authenticated users can delete expenses" ON expenses
  FOR DELETE
  TO authenticated
  USING (true);

-- Comment for documentation
COMMENT ON TABLE expenses IS 'Expense aggregate root - immutable financial transaction records';
COMMENT ON COLUMN expenses.amount_cents IS 'Amount in cents (int64) to avoid floating-point precision issues - maps to Money value object';
COMMENT ON COLUMN expenses.currency IS 'ISO 4217 currency code - maps to Money value object';
COMMENT ON COLUMN expenses.category IS 'Expense category - maps to Category value object';
COMMENT ON COLUMN expenses.recorded_at IS 'Transaction timestamp - maps to Expense.recordedAt field';
COMMENT ON COLUMN expenses.id IS 'Unique identifier - maps to ExpenseID value object';
