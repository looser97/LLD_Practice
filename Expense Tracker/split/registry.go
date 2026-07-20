package split

import (
	"fmt"

	"expense-tracker/domain"
)

func uniqueParticipants(participants []domain.UserID) error {
	seen := make(map[domain.UserID]struct{}, len(participants))
	for _, id := range participants {
		if id == "" {
			return fmt.Errorf("participant id cannot be empty")
		}
		if _, ok := seen[id]; ok {
			return fmt.Errorf("duplicate participant %s", id)
		}
		seen[id] = struct{}{}
	}
	return nil
}

// DefaultStrategies returns the built-in split strategies keyed by type.
func DefaultStrategies() map[domain.SplitType]Strategy {
	return map[domain.SplitType]Strategy{
		domain.SplitEqual:      Equal{},
		domain.SplitExact:      Exact{},
		domain.SplitPercentage: Percentage{},
	}
}
