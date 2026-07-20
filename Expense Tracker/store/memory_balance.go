package store

import "expense-tracker/domain"

// MemoryBalanceStore keeps net pairwise debts with O(1) lookup.
// Stored under canonical (lo, hi) where lo < hi:
// positive value means lo owes hi; negative means hi owes lo.
type MemoryBalanceStore struct {
	net map[domain.UserID]map[domain.UserID]domain.Money
}

func NewMemoryBalanceStore() *MemoryBalanceStore {
	return &MemoryBalanceStore{net: make(map[domain.UserID]map[domain.UserID]domain.Money)}
}

func (s *MemoryBalanceStore) Get(a, b domain.UserID) domain.Money {
	if a == b {
		return 0
	}
	lo, hi, sign := canonical(a, b)
	inner, ok := s.net[lo]
	if !ok {
		return 0
	}
	return inner[hi] * domain.Money(sign)
}

func (s *MemoryBalanceStore) Adjust(from, to domain.UserID, delta domain.Money) {
	if from == to || delta == 0 {
		return
	}
	lo, hi, sign := canonical(from, to)
	inner, ok := s.net[lo]
	if !ok {
		inner = make(map[domain.UserID]domain.Money)
		s.net[lo] = inner
	}
	inner[hi] += delta * domain.Money(sign)
	if inner[hi] == 0 {
		delete(inner, hi)
		if len(inner) == 0 {
			delete(s.net, lo)
		}
	}
}

func (s *MemoryBalanceStore) ForUser(userID domain.UserID) []domain.Balance {
	var out []domain.Balance
	for lo, inner := range s.net {
		for hi, amount := range inner {
			if amount == 0 {
				continue
			}
			if lo != userID && hi != userID {
				continue
			}
			out = append(out, directed(lo, hi, amount))
		}
	}
	return out
}

func (s *MemoryBalanceStore) All() []domain.Balance {
	var out []domain.Balance
	for lo, inner := range s.net {
		for hi, amount := range inner {
			if amount == 0 {
				continue
			}
			out = append(out, directed(lo, hi, amount))
		}
	}
	return out
}

// canonical returns lo < hi and sign such that:
// stored * sign == (how much a owes b) when adjusting/getting for pair (a,b).
func canonical(a, b domain.UserID) (lo, hi domain.UserID, sign int64) {
	if a < b {
		return a, b, 1
	}
	return b, a, -1
}

func directed(lo, hi domain.UserID, stored domain.Money) domain.Balance {
	if stored > 0 {
		return domain.Balance{From: lo, To: hi, Amount: stored}
	}
	return domain.Balance{From: hi, To: lo, Amount: -stored}
}
