package split

import (
	"fmt"

	"expense-tracker/domain"
)

// Exact uses caller-provided paise amounts per participant.
type Exact struct{}

func (Exact) Validate(amount domain.Money, participants []domain.UserID, params domain.SplitParams) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}
	if len(participants) == 0 {
		return fmt.Errorf("participants required")
	}
	if err := uniqueParticipants(participants); err != nil {
		return err
	}
	if params.ExactAmounts == nil {
		return fmt.Errorf("exact amounts required")
	}
	var sum domain.Money
	for _, id := range participants {
		share, ok := params.ExactAmounts[id]
		if !ok {
			return fmt.Errorf("missing exact amount for participant %s", id)
		}
		if share < 0 {
			return fmt.Errorf("exact amount cannot be negative for %s", id)
		}
		sum += share
	}
	if sum != amount {
		return fmt.Errorf("exact amounts sum to %d, want %d", sum, amount)
	}
	return nil
}

func (e Exact) Compute(amount domain.Money, participants []domain.UserID, params domain.SplitParams) ([]domain.Split, error) {
	if err := e.Validate(amount, participants, params); err != nil {
		return nil, err
	}
	splits := make([]domain.Split, len(participants))
	for i, id := range participants {
		splits[i] = domain.Split{UserID: id, Amount: params.ExactAmounts[id]}
	}
	return splits, nil
}
