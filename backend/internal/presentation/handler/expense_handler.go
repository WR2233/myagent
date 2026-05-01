package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	expenseusecase "github.com/yourorg/kakeibo/internal/usecase/expense"
)

type ExpenseHandler struct {
	uc expenseusecase.ExpenseUsecase
}

func NewExpenseHandler(uc expenseusecase.ExpenseUsecase) *ExpenseHandler {
	return &ExpenseHandler{uc: uc}
}

func (h *ExpenseHandler) Create(c echo.Context) error {
	var req struct {
		AmountCents int64  `json:"amount_cents" validate:"required,gt=0"`
		Currency    string `json:"currency"     validate:"required,len=3"`
		Category    string `json:"category"     validate:"required"`
		Description string `json:"description"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if err := c.Validate(&req); err != nil {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, err.Error())
	}

	output, err := h.uc.Create(c.Request().Context(), expenseusecase.CreateExpenseInput{
		AmountCents: req.AmountCents,
		Currency:    req.Currency,
		Category:    req.Category,
		Description: req.Description,
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"id":           output.Expense.ID().String(),
		"amount_cents": output.Expense.Amount().AmountCents(),
		"currency":     output.Expense.Amount().Currency(),
		"category":     output.Expense.Category().String(),
		"description":  output.Expense.Description(),
		"recorded_at":  output.Expense.RecordedAt(),
	})
}

func (h *ExpenseHandler) List(c echo.Context) error {
	output, err := h.uc.List(c.Request().Context(), expenseusecase.ListExpensesInput{})
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	expenses := make([]map[string]interface{}, 0, len(output.Expenses))
	for _, e := range output.Expenses {
		expenses = append(expenses, map[string]interface{}{
			"id":           e.ID().String(),
			"amount_cents": e.Amount().AmountCents(),
			"currency":     e.Amount().Currency(),
			"category":     e.Category().String(),
			"description":  e.Description(),
			"recorded_at":  e.RecordedAt(),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"expenses": expenses,
	})
}
