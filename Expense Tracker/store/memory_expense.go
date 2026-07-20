package store

import (
	"fmt"
	"sort"

	"expense-tracker/domain"
)

// MemoryExpenseStore is an in-memory ExpenseStore.
// Per-user history is kept sorted by timestamp for O(log n + k) reads.
type MemoryExpenseStore struct {
	byID   map[domain.ExpenseID]domain.Expense
	byUser map[domain.UserID][]domain.Expense
}

func NewMemoryExpenseStore() *MemoryExpenseStore {
	return &MemoryExpenseStore{
		byID:   make(map[domain.ExpenseID]domain.Expense),
		byUser: make(map[domain.UserID][]domain.Expense),
	}
}

func (s *MemoryExpenseStore) Add(expense domain.Expense) error {
	if expense.ID == "" {
		return fmt.Errorf("expense id required")
	}
	if _, exists := s.byID[expense.ID]; exists {
		return fmt.Errorf("expense %s already exists", expense.ID)
	}
	s.byID[expense.ID] = expense

	seen := make(map[domain.UserID]struct{}, len(expense.Participants)+1)
	for _, id := range expense.Participants {
		seen[id] = struct{}{}
	}
	seen[expense.PaidBy] = struct{}{}
	for id := range seen {
		s.insertHistory(id, expense)
	}
	return nil
}

func (s *MemoryExpenseStore) History(userID domain.UserID) []domain.Expense {
	src := s.byUser[userID]
	out := make([]domain.Expense, len(src))
	copy(out, src)
	return out
}

func (s *MemoryExpenseStore) insertHistory(userID domain.UserID, expense domain.Expense) {
	hist := s.byUser[userID]
	i := sort.Search(len(hist), func(i int) bool {
		ti := hist[i].Timestamp
		if ti.Equal(expense.Timestamp) {
			return hist[i].ID >= expense.ID
		}
		return !ti.Before(expense.Timestamp)
	})
	hist = append(hist, domain.Expense{})
	copy(hist[i+1:], hist[i:])
	hist[i] = expense
	s.byUser[userID] = hist
}
