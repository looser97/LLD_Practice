package split

import (
	"fmt"

	"expense-tracker/domain"
)

// Percentage splits by integer percents that must sum to 100.
// Remainder paise from integer division go to the first participants in order.
type Percentage struct{}

func (Percentage) Validate(amount domain.Money, participants []domain.UserID, params domain.SplitParams) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}
	if len(participants) == 0 {
		return fmt.Errorf("participants required")
	}
	if err := uniqueParticipants(participants); err != nil {
		return err
	}
	if params.Percentages == nil {
		return fmt.Errorf("percentages required")
	}
	var sum int64
	for _, id := range participants {
		pct, ok := params.Percentages[id]
		if !ok {
			return fmt.Errorf("missing percentage for participant %s", id)
		}
		if pct < 0 || pct > 100 {
			return fmt.Errorf("percentage out of range for %s", id)
		}
		sum += pct
	}
	if sum != 100 {
		return fmt.Errorf("percentages sum to %d, want 100", sum)
	}
	return nil
}

func (p Percentage) Compute(amount domain.Money, participants []domain.UserID, params domain.SplitParams) ([]domain.Split, error) {
	if err := p.Validate(amount, participants, params); err != nil {
		return nil, err
	}

	splits := make([]domain.Split, len(participants))
	var allocated domain.Money
	for i, id := range participants {
		share := amount * domain.Money(params.Percentages[id]) / 100
		splits[i] = domain.Split{UserID: id, Amount: share}
		allocated += share
	}

	rem := amount - allocated
	for i := 0; rem > 0; i++ {
		splits[i].Amount++
		rem--
	}
	return splits, nil
}
