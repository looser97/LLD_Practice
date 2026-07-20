package service

import (
	"time"

	"expense-tracker/domain"
)

// AddExpenseRequest is the input for recording a shared expense.
type AddExpenseRequest struct {
	PaidBy       domain.UserID
	Amount       domain.Money
	Description  string
	Timestamp    time.Time
	Participants []domain.UserID
	SplitType    domain.SplitType
	SplitParams  domain.SplitParams
}

// ExpenseTracker is the application facade for all supported operations.
type ExpenseTracker interface {
	AddExpense(req AddExpenseRequest) (domain.Expense, error)

	ShowBalance(a, b domain.UserID) (domain.Balance, error)
	ShowUserBalances(userID domain.UserID) ([]domain.Balance, error)
	ShowAllBalances() ([]domain.Balance, error)

	GetExpenseHistory(userID domain.UserID) ([]domain.Expense, error)

	GetTopKSpenders(k int) ([]domain.UserAmount, error)
	GetTopKBorrowers(k int) ([]domain.UserAmount, error)
	GetMonthlySpending(year int, month time.Month) ([]domain.UserAmount, error)
}
