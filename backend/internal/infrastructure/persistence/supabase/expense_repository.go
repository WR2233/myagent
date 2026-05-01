package supabaseinfra

import (
	"context"
	"database/sql"
	"time"

	"github.com/yourorg/kakeibo/internal/domain/entity"
	domainerrors "github.com/yourorg/kakeibo/internal/domain/errors"
	"github.com/yourorg/kakeibo/internal/domain/repository"
	"github.com/yourorg/kakeibo/internal/domain/valueobject"
)

type supabaseExpenseRepository struct {
	db *sql.DB
}

func NewSupabaseExpenseRepository(db *sql.DB) repository.ExpenseRepository {
	return &supabaseExpenseRepository{db: db}
}

func (r *supabaseExpenseRepository) Save(ctx context.Context, expense *entity.Expense) error {
	const q = `
		INSERT INTO expenses (id, amount_cents, currency, category, description, recorded_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.ExecContext(ctx, q,
		expense.ID().String(),
		expense.Amount().AmountCents(),
		expense.Amount().Currency(),
		expense.Category().String(),
		expense.Description(),
		expense.RecordedAt(),
	)
	if err != nil {
		return domainerrors.NewDomainError("DB_SAVE_FAILED", "failed to save expense", err)
	}
	return nil
}

func (r *supabaseExpenseRepository) FindByID(ctx context.Context, id valueobject.ExpenseID) (*entity.Expense, error) {
	const q = `
		SELECT id, amount_cents, currency, category, description, recorded_at
		FROM expenses WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, q, id.String())
	return scanExpense(row)
}

func (r *supabaseExpenseRepository) FindAll(ctx context.Context, filter repository.ExpenseFilter) ([]*entity.Expense, error) {
	const q = `
		SELECT id, amount_cents, currency, category, description, recorded_at
		FROM expenses
		ORDER BY recorded_at DESC
	`
	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expenses []*entity.Expense
	for rows.Next() {
		expense, err := scanExpenseRow(rows)
		if err != nil {
			return nil, err
		}
		expenses = append(expenses, expense)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return expenses, nil
}

func (r *supabaseExpenseRepository) Delete(ctx context.Context, id valueobject.ExpenseID) error {
	const q = `DELETE FROM expenses WHERE id = $1`
	result, err := r.db.ExecContext(ctx, q, id.String())
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return domainerrors.ErrExpenseNotFound
	}
	return nil
}

func scanExpense(row *sql.Row) (*entity.Expense, error) {
	var (
		idStr       string
		amountCents int64
		currency    string
		categoryStr string
		description string
		recordedAt  time.Time
	)
	if err := row.Scan(&idStr, &amountCents, &currency, &categoryStr, &description, &recordedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, domainerrors.ErrExpenseNotFound
		}
		return nil, err
	}
	return buildExpenseFromScan(idStr, amountCents, currency, categoryStr, description, recordedAt)
}

func scanExpenseRow(rows *sql.Rows) (*entity.Expense, error) {
	var (
		idStr       string
		amountCents int64
		currency    string
		categoryStr string
		description string
		recordedAt  time.Time
	)
	if err := rows.Scan(&idStr, &amountCents, &currency, &categoryStr, &description, &recordedAt); err != nil {
		return nil, err
	}
	return buildExpenseFromScan(idStr, amountCents, currency, categoryStr, description, recordedAt)
}

func buildExpenseFromScan(idStr string, amountCents int64, currency string, categoryStr string, description string, recordedAt time.Time) (*entity.Expense, error) {
	id, err := valueobject.ExpenseIDFromString(idStr)
	if err != nil {
		return nil, err
	}
	money, err := valueobject.NewMoney(amountCents, currency)
	if err != nil {
		return nil, err
	}
	category, err := valueobject.NewCategory(categoryStr)
	if err != nil {
		return nil, err
	}

	return entity.ReconstructExpense(id, money, category, description, recordedAt), nil
}
