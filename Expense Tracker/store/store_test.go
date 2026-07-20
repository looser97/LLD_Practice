package store_test

import (
	"testing"
	"time"

	"expense-tracker/domain"
	"expense-tracker/store"
)

func TestMemoryBalanceStore_AdjustAndGet(t *testing.T) {
	s := store.NewMemoryBalanceStore()
	s.Adjust("bob", "alice", 30000)
	s.Adjust("charlie", "alice", 50000)

	if got := s.Get("bob", "alice"); got != 30000 {
		t.Fatalf("bob owes alice: got %d", got)
	}
	if got := s.Get("alice", "bob"); got != -30000 {
		t.Fatalf("alice→bob view: got %d", got)
	}
	if got := s.Get("charlie", "alice"); got != 50000 {
		t.Fatalf("charlie owes alice: got %d", got)
	}
}

func TestMemoryBalanceStore_NetsOppositeDebts(t *testing.T) {
	s := store.NewMemoryBalanceStore()
	s.Adjust("bob", "alice", 100)
	s.Adjust("alice", "bob", 40)

	if got := s.Get("bob", "alice"); got != 60 {
		t.Fatalf("got %d, want 60", got)
	}
	if len(s.All()) != 1 {
		t.Fatalf("All() len=%d, want 1", len(s.All()))
	}
}

func TestMemoryBalanceStore_ClearsZero(t *testing.T) {
	s := store.NewMemoryBalanceStore()
	s.Adjust("bob", "alice", 50)
	s.Adjust("alice", "bob", 50)
	if len(s.All()) != 0 {
		t.Fatalf("expected settled pair cleared, got %#v", s.All())
	}
}

func TestMemoryExpenseStore_HistoryOrdered(t *testing.T) {
	s := store.NewMemoryExpenseStore()
	t1 := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)
	t3 := time.Date(2026, 3, 3, 0, 0, 0, 0, time.UTC)

	mustAdd(t, s, domain.Expense{
		ID: "2", PaidBy: "alice", Amount: 2, Timestamp: t2,
		Participants: []domain.UserID{"alice", "bob"},
	})
	mustAdd(t, s, domain.Expense{
		ID: "1", PaidBy: "alice", Amount: 1, Timestamp: t1,
		Participants: []domain.UserID{"alice", "bob"},
	})
	mustAdd(t, s, domain.Expense{
		ID: "3", PaidBy: "bob", Amount: 3, Timestamp: t3,
		Participants: []domain.UserID{"alice", "bob"},
	})

	hist := s.History("alice")
	if len(hist) != 3 {
		t.Fatalf("len=%d", len(hist))
	}
	if hist[0].ID != "1" || hist[1].ID != "2" || hist[2].ID != "3" {
		t.Fatalf("order=%v", []domain.ExpenseID{hist[0].ID, hist[1].ID, hist[2].ID})
	}
}

func TestMemoryAnalyticsStore_TopSpendersAndMonthly(t *testing.T) {
	s := store.NewMemoryAnalyticsStore()
	march := time.Date(2026, time.March, 10, 0, 0, 0, 0, time.UTC)
	april := time.Date(2026, time.April, 10, 0, 0, 0, 0, time.UTC)

	s.RecordPayment("alice", 5000)
	s.RecordPayment("bob", 3200)
	s.RecordPayment("charlie", 8000)
	s.RecordDebtDelta("bob", 1000)
	s.RecordDebtDelta("charlie", 2000)
	s.RecordMonthlySpend("alice", march, 5000)
	s.RecordMonthlySpend("bob", march, 3200)
	s.RecordMonthlySpend("alice", april, 100)

	top := s.TopSpenders(2)
	if len(top) != 2 || top[0].UserID != "charlie" || top[1].UserID != "alice" {
		t.Fatalf("top spenders=%v", top)
	}

	borrowers := s.TopBorrowers(1)
	if len(borrowers) != 1 || borrowers[0].UserID != "charlie" || borrowers[0].Amount != 2000 {
		t.Fatalf("top borrowers=%v", borrowers)
	}

	monthly := s.MonthlySpending(2026, time.March)
	byUser := map[domain.UserID]domain.Money{}
	for _, u := range monthly {
		byUser[u.UserID] = u.Amount
	}
	if byUser["alice"] != 5000 || byUser["bob"] != 3200 {
		t.Fatalf("march=%v", monthly)
	}
}

func mustAdd(t *testing.T, s *store.MemoryExpenseStore, e domain.Expense) {
	t.Helper()
	if err := s.Add(e); err != nil {
		t.Fatal(err)
	}
}
