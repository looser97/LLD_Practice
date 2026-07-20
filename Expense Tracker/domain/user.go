package domain

// User is a participant in the expense tracker.
// All users are assumed to exist before any expense is recorded.
type User struct {
	ID   UserID
	Name string
}
