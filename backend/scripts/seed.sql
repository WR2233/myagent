-- Sample data for development and testing
-- NOTE: Run after migrations/001_create_expenses_table.sql

-- Clear existing data (for idempotent seeding)
DELETE FROM expenses;

-- Insert sample expenses
INSERT INTO expenses (id, amount_cents, currency, category, description, recorded_at) VALUES
  ('550e8400-e29b-41d4-a716-446655440000', 1500, 'JPY', 'food', 'Lunch at ramen shop', '2026-05-01 12:00:00+00:00'),
  ('550e8400-e29b-41d4-a716-446655440001', 3000, 'JPY', 'transport', 'Monthly train pass', '2026-04-30 08:30:00+00:00'),
  ('550e8400-e29b-41d4-a716-446655440002', 5000, 'JPY', 'utility', 'Electricity bill', '2026-04-28 14:15:00+00:00'),
  ('550e8400-e29b-41d4-a716-446655440003', 2000, 'JPY', 'entertainment', 'Movie ticket', '2026-04-27 19:45:00+00:00'),
  ('550e8400-e29b-41d4-a716-446655440004', 1200, 'JPY', 'food', 'Coffee and snack', '2026-04-25 15:30:00+00:00'),
  ('550e8400-e29b-41d4-a716-446655440005', 8000, 'JPY', 'other', 'New desk lamp', '2026-04-20 10:00:00+00:00'),
  ('550e8400-e29b-41d4-a716-446655440006', 950, 'JPY', 'food', 'Convenience store dinner', '2026-04-19 18:20:00+00:00'),
  ('550e8400-e29b-41d4-a716-446655440007', 4500, 'JPY', 'entertainment', 'Concert tickets', '2026-04-15 11:00:00+00:00'),
  ('550e8400-e29b-41d4-a716-446655440008', 1800, 'JPY', 'transport', 'Taxi ride home', '2026-04-14 22:00:00+00:00'),
  ('550e8400-e29b-41d4-a716-446655440009', 6500, 'JPY', 'utility', 'Internet bill', '2026-04-10 09:00:00+00:00');

-- Verify data
SELECT
  COUNT(*) as total_records,
  SUM(amount_cents) as total_amount_cents,
  COUNT(DISTINCT category) as unique_categories,
  MIN(recorded_at) as earliest_transaction,
  MAX(recorded_at) as latest_transaction
FROM expenses;

-- Show all records
SELECT
  id,
  amount_cents,
  currency,
  category,
  description,
  recorded_at
FROM expenses
ORDER BY recorded_at DESC;
