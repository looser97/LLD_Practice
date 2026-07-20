package domain

import "time"

// Expense is an immutable record of a shared payment and its computed shares.
// Splits are owned by composition: a Split only exists as part of an Expense.
type Expense struct {
	ID           ExpenseID
	PaidBy       UserID
	Amount       Money
	Description  string
	Timestamp    time.Time
	Participants []UserID
	SplitType    SplitType
	Splits       []Split
}
