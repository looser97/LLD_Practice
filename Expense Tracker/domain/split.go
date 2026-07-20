package domain

// SplitType describes how an expense's shares were computed.
type SplitType string

const (
	SplitEqual      SplitType = "EQUAL"
	SplitExact      SplitType = "EXACT"
	SplitPercentage SplitType = "PERCENTAGE"
)

// Split is one participant's share of an expense (responsibility for part of the bill).
// It is not the debt itself; balances are derived by comparing Split to Expense.PaidBy.
type Split struct {
	UserID UserID
	Amount Money
}

// SplitParams carries request-time inputs for Exact and Percentage strategies.
// Unused fields are ignored by strategies that do not need them.
type SplitParams struct {
	// ExactAmounts maps each participant to their share in paise; must sum to expense amount.
	ExactAmounts map[UserID]Money

	// Percentages maps each participant to an integer percent (e.g. 40 for 40%); must sum to 100.
	Percentages map[UserID]int64
}
