package store

import (
	"fmt"

	"expense-tracker/domain"
)

// MemoryUserStore is an in-memory UserStore.
type MemoryUserStore struct {
	users map[domain.UserID]domain.User
}

func NewMemoryUserStore() *MemoryUserStore {
	return &MemoryUserStore{users: make(map[domain.UserID]domain.User)}
}

func (s *MemoryUserStore) Add(user domain.User) error {
	if user.ID == "" {
		return fmt.Errorf("user id required")
	}
	if _, exists := s.users[user.ID]; exists {
		return fmt.Errorf("user %s already exists", user.ID)
	}
	s.users[user.ID] = user
	return nil
}

func (s *MemoryUserStore) Get(id domain.UserID) (domain.User, error) {
	user, ok := s.users[id]
	if !ok {
		return domain.User{}, fmt.Errorf("user %s not found", id)
	}
	return user, nil
}
