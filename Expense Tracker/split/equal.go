package split

import (
	"fmt"

	"expense-tracker/domain"
)

// Equal divides the amount evenly across participants.
// Remainder paise go to the first rem participants (stable order).
type Equal struct{}

func (Equal) Validate(amount domain.Money, participants []domain.UserID, _ domain.SplitParams) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}
	if len(participants) == 0 {
		return fmt.Errorf("participants required")
	}
	if err := uniqueParticipants(participants); err != nil {
		return err
	}
	return nil
}

func (e Equal) Compute(amount domain.Money, participants []domain.UserID, params domain.SplitParams) ([]domain.Split, error) {
	if err := e.Validate(amount, participants, params); err != nil {
		return nil, err
	}
	n := int64(len(participants))
	base := amount / domain.Money(n)
	rem := amount % domain.Money(n)

	splits := make([]domain.Split, len(participants))
	for i, id := range participants {
		share := base
		if int64(i) < int64(rem) {
			share++
		}
		splits[i] = domain.Split{UserID: id, Amount: share}
	}
	return splits, nil
}
