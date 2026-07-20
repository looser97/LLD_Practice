package main

import (
	"fmt"
	"time"

	"expense-tracker/domain"
	"expense-tracker/service"
	"expense-tracker/store"
)

func main() {
	users := store.NewMemoryUserStore()
	expenses := store.NewMemoryExpenseStore()
	balances := store.NewMemoryBalanceStore()
	analytics := store.NewMemoryAnalyticsStore()
	tracker := service.NewTracker(users, expenses, balances, analytics, nil)

	_ = users.Add(domain.User{ID: "alice", Name: "Alice"})
	_ = users.Add(domain.User{ID: "bob", Name: "Bob"})
	_ = users.Add(domain.User{ID: "charlie", Name: "Charlie"})

	ts := time.Date(2026, time.March, 15, 12, 0, 0, 0, time.UTC)

	// Equal: Alice pays 120000 paise (₹1200), split 3 ways
	_, err := tracker.AddExpense(service.AddExpenseRequest{
		PaidBy:       "alice",
		Amount:       120000,
		Description:  "Dinner",
		Timestamp:    ts,
		Participants: []domain.UserID{"alice", "bob", "charlie"},
		SplitType:    domain.SplitEqual,
	})
	must(err)

	// Exact: Alice pays 100000; Bob 30000, Charlie 70000
	_, err = tracker.AddExpense(service.AddExpenseRequest{
		PaidBy:       "alice",
		Amount:       100000,
		Description:  "Groceries",
		Timestamp:    ts.Add(time.Hour),
		Participants: []domain.UserID{"bob", "charlie", "alice"},
		SplitType:    domain.SplitExact,
		SplitParams: domain.SplitParams{
			ExactAmounts: map[domain.UserID]domain.Money{
				"alice":   0,
				"bob":     30000,
				"charlie": 70000,
			},
		},
	})
	must(err)

	bal, err := tracker.ShowBalance("bob", "alice")
	must(err)
	fmt.Printf("%s owes %s %d paise\n", bal.From, bal.To, bal.Amount)

	fmt.Println("\nAlice balances:")
	for _, b := range mustBalances(tracker.ShowUserBalances("alice")) {
		fmt.Printf("  %s owes %s %d\n", b.From, b.To, b.Amount)
	}

	fmt.Println("\nTop spenders:")
	for _, u := range mustAmounts(tracker.GetTopKSpenders(3)) {
		fmt.Printf("  %s %d\n", u.UserID, u.Amount)
	}

	fmt.Println("\nMarch spending:")
	for _, u := range mustAmounts(tracker.GetMonthlySpending(2026, time.March)) {
		fmt.Printf("  %s %d\n", u.UserID, u.Amount)
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func mustBalances(b []domain.Balance, err error) []domain.Balance {
	must(err)
	return b
}

func mustAmounts(a []domain.UserAmount, err error) []domain.UserAmount {
	must(err)
	return a
}
