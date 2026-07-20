package store

import "expense-tracker/domain"

// ExpenseStore persists expenses and supports per-user history ordered by timestamp.
type ExpenseStore interface {
	Add(expense domain.Expense) error
	// History returns expenses where the user is the payer or a participant, ordered by timestamp.
	History(userID domain.UserID) []domain.Expense
}
