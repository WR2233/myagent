package expenseusecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/yourorg/kakeibo/internal/domain/entity"
	domainerrors "github.com/yourorg/kakeibo/internal/domain/errors"
	"github.com/yourorg/kakeibo/internal/domain/repository"
	"github.com/yourorg/kakeibo/internal/domain/valueobject"
	expenseusecase "github.com/yourorg/kakeibo/internal/usecase/expense"
	"github.com/yourorg/kakeibo/pkg/clock"
)

type fixedClock struct{ t time.Time }

func (f *fixedClock) Now() time.Time { return f.t }

func newFixedClock() clock.Clock {
	return &fixedClock{t: time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)}
}

type MockExpenseRepository struct {
	mock.Mock
}

func (m *MockExpenseRepository) Save(ctx context.Context, expense *entity.Expense) error {
	args := m.Called(ctx, expense)
	return args.Error(0)
}

func (m *MockExpenseRepository) FindByID(ctx context.Context, id valueobject.ExpenseID) (*entity.Expense, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Expense), args.Error(1)
}

func (m *MockExpenseRepository) FindAll(ctx context.Context, filter repository.ExpenseFilter) ([]*entity.Expense, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Expense), args.Error(1)
}

func (m *MockExpenseRepository) Delete(ctx context.Context, id valueobject.ExpenseID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestExpenseUsecase_Create_Success(t *testing.T) {
	mockRepo := new(MockExpenseRepository)
	clk := newFixedClock()
	uc := expenseusecase.NewExpenseUsecase(mockRepo, clk)

	input := expenseusecase.CreateExpenseInput{
		AmountCents: 1500,
		Currency:    "JPY",
		Category:    "food",
		Description: "Lunch at ramen shop",
	}

	mockRepo.On("Save", mock.Anything, mock.MatchedBy(func(e *entity.Expense) bool {
		return e.Amount().AmountCents() == 1500 &&
			e.Amount().Currency() == "JPY" &&
			e.Category().String() == "food" &&
			e.RecordedAt().Equal(clk.Now())
	})).Return(nil)

	output, err := uc.Create(context.Background(), input)

	require.NoError(t, err)
	require.NotNil(t, output)
	assert.Equal(t, int64(1500), output.Expense.Amount().AmountCents())
	assert.Equal(t, "JPY", output.Expense.Amount().Currency())
	assert.Equal(t, "food", output.Expense.Category().String())
	assert.Equal(t, "Lunch at ramen shop", output.Expense.Description())
	assert.False(t, output.Expense.ID().IsZero(), "ID must be assigned")

	mockRepo.AssertExpectations(t)
}

func TestExpenseUsecase_Create_NegativeAmount_ReturnsError(t *testing.T) {
	mockRepo := new(MockExpenseRepository)
	uc := expenseusecase.NewExpenseUsecase(mockRepo, newFixedClock())

	input := expenseusecase.CreateExpenseInput{
		AmountCents: -100,
		Currency:    "JPY",
		Category:    "food",
		Description: "Refund",
	}

	output, err := uc.Create(context.Background(), input)

	assert.Nil(t, output)
	assert.Error(t, err)
	mockRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func TestExpenseUsecase_Create_ZeroAmount_ReturnsDomainError(t *testing.T) {
	mockRepo := new(MockExpenseRepository)
	uc := expenseusecase.NewExpenseUsecase(mockRepo, newFixedClock())

	input := expenseusecase.CreateExpenseInput{
		AmountCents: 0,
		Currency:    "JPY",
		Category:    "food",
		Description: "Free sample",
	}

	output, err := uc.Create(context.Background(), input)

	assert.Nil(t, output)
	assert.ErrorIs(t, err, domainerrors.ErrZeroAmount)
	mockRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func TestExpenseUsecase_Create_InvalidCategory_ReturnsError(t *testing.T) {
	mockRepo := new(MockExpenseRepository)
	uc := expenseusecase.NewExpenseUsecase(mockRepo, newFixedClock())

	input := expenseusecase.CreateExpenseInput{
		AmountCents: 500,
		Currency:    "JPY",
		Category:    "invalid_category",
		Description: "Mystery purchase",
	}

	output, err := uc.Create(context.Background(), input)

	assert.Nil(t, output)
	assert.Error(t, err)
	mockRepo.AssertNotCalled(t, "Save", mock.Anything, mock.Anything)
}

func TestExpenseUsecase_Create_RepositoryError_Propagates(t *testing.T) {
	mockRepo := new(MockExpenseRepository)
	uc := expenseusecase.NewExpenseUsecase(mockRepo, newFixedClock())

	input := expenseusecase.CreateExpenseInput{
		AmountCents: 1000,
		Currency:    "JPY",
		Category:    "transport",
		Description: "Train pass",
	}

	dbError := domainerrors.NewDomainError("DB_UNAVAILABLE", "database connection failed", nil)
	mockRepo.On("Save", mock.Anything, mock.AnythingOfType("*entity.Expense")).Return(dbError)

	output, err := uc.Create(context.Background(), input)

	assert.Nil(t, output)
	assert.ErrorContains(t, err, "database connection failed")
	mockRepo.AssertExpectations(t)
}
