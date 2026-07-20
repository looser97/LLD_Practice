package store

import "expense-tracker/domain"

// BalanceStore maintains pairwise debts with O(1) lookup.
type BalanceStore interface {
	// Get returns how much a owes b (positive means a owes b). O(1).
	Get(a, b domain.UserID) domain.Money
	// Adjust records that from owes to an additional deltaPaise (may net/cancel existing debt).
	Adjust(from, to domain.UserID, delta domain.Money)
	// ForUser returns all non-zero balances involving the user.
	ForUser(userID domain.UserID) []domain.Balance
	// All returns all non-zero pairwise balances.
	All() []domain.Balance
}
