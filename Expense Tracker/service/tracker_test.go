package service_test

import (
	"testing"
	"time"

	"expense-tracker/domain"
	"expense-tracker/service"
	"expense-tracker/store"
)

func TestTracker_EqualExpenseBalances(t *testing.T) {
	tr := newTestTracker(t)

	_, err := tr.AddExpense(service.AddExpenseRequest{
		PaidBy:       "alice",
		Amount:       120000,
		Description:  "Dinner",
		Timestamp:    time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC),
		Participants: []domain.UserID{"alice", "bob", "charlie"},
		SplitType:    domain.SplitEqual,
	})
	if err != nil {
		t.Fatal(err)
	}

	bal, err := tr.ShowBalance("bob", "alice")
	if err != nil {
		t.Fatal(err)
	}
	if bal.From != "bob" || bal.To != "alice" || bal.Amount != 40000 {
		t.Fatalf("balance=%+v", bal)
	}

	userBals, err := tr.ShowUserBalances("alice")
	if err != nil {
		t.Fatal(err)
	}
	if len(userBals) != 2 {
		t.Fatalf("alice balances len=%d, want 2", len(userBals))
	}
}

func TestTracker_ExactAndPercentage(t *testing.T) {
	tr := newTestTracker(t)
	ts := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)

	_, err := tr.AddExpense(service.AddExpenseRequest{
		PaidBy:       "alice",
		Amount:       100000,
		Timestamp:    ts,
		Participants: []domain.UserID{"alice", "bob", "charlie"},
		SplitType:    domain.SplitExact,
		SplitParams: domain.SplitParams{
			ExactAmounts: map[domain.UserID]domain.Money{
				"alice": 0, "bob": 30000, "charlie": 70000,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = tr.AddExpense(service.AddExpenseRequest{
		PaidBy:       "alice",
		Amount:       100000,
		Timestamp:    ts.Add(time.Hour),
		Participants: []domain.UserID{"alice", "bob", "charlie"},
		SplitType:    domain.SplitPercentage,
		SplitParams: domain.SplitParams{
			Percentages: map[domain.UserID]int64{
				"alice": 0, "bob": 40, "charlie": 60,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	bal, err := tr.ShowBalance("bob", "alice")
	if err != nil {
		t.Fatal(err)
	}
	// exact 30000 + percentage 40000
	if bal.Amount != 70000 {
		t.Fatalf("bob owes alice %d, want 70000", bal.Amount)
	}
}

func TestTracker_HistoryAndAnalytics(t *testing.T) {
	tr := newTestTracker(t)
	ts := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)

	_, err := tr.AddExpense(service.AddExpenseRequest{
		PaidBy:       "bob",
		Amount:       50000,
		Timestamp:    ts,
		Participants: []domain.UserID{"alice", "bob"},
		SplitType:    domain.SplitEqual,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = tr.AddExpense(service.AddExpenseRequest{
		PaidBy:       "alice",
		Amount:       90000,
		Timestamp:    ts.Add(2 * time.Hour),
		Participants: []domain.UserID{"alice", "bob", "charlie"},
		SplitType:    domain.SplitEqual,
	})
	if err != nil {
		t.Fatal(err)
	}

	hist, err := tr.GetExpenseHistory("alice")
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 2 {
		t.Fatalf("history len=%d", len(hist))
	}
	if !hist[0].Timestamp.Before(hist[1].Timestamp) {
		t.Fatalf("history not ordered by timestamp")
	}

	spenders, err := tr.GetTopKSpenders(2)
	if err != nil {
		t.Fatal(err)
	}
	if spenders[0].UserID != "alice" || spenders[0].Amount != 90000 {
		t.Fatalf("top spender=%v", spenders[0])
	}

	borrowers, err := tr.GetTopKBorrowers(1)
	if err != nil {
		t.Fatal(err)
	}
	if borrowers[0].Amount <= 0 {
		t.Fatalf("expected positive borrower debt, got %v", borrowers)
	}

	monthly, err := tr.GetMonthlySpending(2026, time.March)
	if err != nil {
		t.Fatal(err)
	}
	paid := map[domain.UserID]domain.Money{}
	for _, u := range monthly {
		paid[u.UserID] = u.Amount
	}
	if paid["alice"] != 90000 || paid["bob"] != 50000 {
		t.Fatalf("monthly=%v", monthly)
	}
}

func TestTracker_RejectsMissingPayerInParticipants(t *testing.T) {
	tr := newTestTracker(t)
	_, err := tr.AddExpense(service.AddExpenseRequest{
		PaidBy:       "alice",
		Amount:       100,
		Participants: []domain.UserID{"bob", "charlie"},
		SplitType:    domain.SplitEqual,
	})
	if err == nil {
		t.Fatal("expected error when payer not in participants")
	}
}

func newTestTracker(t *testing.T) *service.Tracker {
	t.Helper()
	users := store.NewMemoryUserStore()
	for _, u := range []domain.User{
		{ID: "alice", Name: "Alice"},
		{ID: "bob", Name: "Bob"},
		{ID: "charlie", Name: "Charlie"},
	} {
		if err := users.Add(u); err != nil {
			t.Fatal(err)
		}
	}
	return service.NewTracker(
		users,
		store.NewMemoryExpenseStore(),
		store.NewMemoryBalanceStore(),
		store.NewMemoryAnalyticsStore(),
		nil,
	)
}
