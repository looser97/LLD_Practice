package split

import "expense-tracker/domain"

// Strategy computes participant shares for a given split type.
// Implementations must satisfy Split invariants:
//   - one Split per participant
//   - sum(Amounts) == amount
//   - non-negative amounts, no duplicate users
type Strategy interface {
	Validate(amount domain.Money, participants []domain.UserID, params domain.SplitParams) error
	Compute(amount domain.Money, participants []domain.UserID, params domain.SplitParams) ([]domain.Split, error)
}
