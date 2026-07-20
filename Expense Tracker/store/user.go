package store

import "expense-tracker/domain"

// UserStore persists users.
// Users are seeded before expenses (no public AddUser API).
type UserStore interface {
	Add(user domain.User) error
	Get(id domain.UserID) (domain.User, error)
}
