package domain

// Balance is a directed debt: From owes To the given Amount.
type Balance struct {
	From   UserID
	To     UserID
	Amount Money
}

// UserAmount pairs a user with a monetary total (analytics rankings, monthly spend).
type UserAmount struct {
	UserID UserID
	Amount Money
}
