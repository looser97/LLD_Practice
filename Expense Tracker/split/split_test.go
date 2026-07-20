package split_test

import (
	"testing"

	"expense-tracker/domain"
	"expense-tracker/split"
)

func TestEqual_Compute(t *testing.T) {
	s := split.Equal{}
	participants := []domain.UserID{"alice", "bob", "charlie"}

	got, err := s.Compute(120000, participants, domain.SplitParams{})
	if err != nil {
		t.Fatal(err)
	}
	assertSplits(t, got, map[domain.UserID]domain.Money{
		"alice": 40000, "bob": 40000, "charlie": 40000,
	})
}

func TestEqual_Remainder(t *testing.T) {
	s := split.Equal{}
	got, err := s.Compute(1000, []domain.UserID{"a", "b", "c"}, domain.SplitParams{})
	if err != nil {
		t.Fatal(err)
	}
	assertSplits(t, got, map[domain.UserID]domain.Money{
		"a": 334, "b": 333, "c": 333,
	})
}

func TestExact_Compute(t *testing.T) {
	s := split.Exact{}
	params := domain.SplitParams{
		ExactAmounts: map[domain.UserID]domain.Money{
			"alice": 0, "bob": 30000, "charlie": 70000,
		},
	}
	got, err := s.Compute(100000, []domain.UserID{"alice", "bob", "charlie"}, params)
	if err != nil {
		t.Fatal(err)
	}
	assertSplits(t, got, params.ExactAmounts)
}

func TestExact_RejectsBadSum(t *testing.T) {
	s := split.Exact{}
	_, err := s.Compute(100000, []domain.UserID{"a", "b"}, domain.SplitParams{
		ExactAmounts: map[domain.UserID]domain.Money{"a": 40, "b": 50},
	})
	if err == nil {
		t.Fatal("expected error for mismatched sum")
	}
}

func TestPercentage_Compute(t *testing.T) {
	s := split.Percentage{}
	params := domain.SplitParams{
		Percentages: map[domain.UserID]int64{"bob": 40, "charlie": 60},
	}
	got, err := s.Compute(100000, []domain.UserID{"bob", "charlie"}, params)
	if err != nil {
		t.Fatal(err)
	}
	assertSplits(t, got, map[domain.UserID]domain.Money{
		"bob": 40000, "charlie": 60000,
	})
}

func TestPercentage_RejectsBadTotal(t *testing.T) {
	s := split.Percentage{}
	_, err := s.Compute(100000, []domain.UserID{"a", "b"}, domain.SplitParams{
		Percentages: map[domain.UserID]int64{"a": 30, "b": 30},
	})
	if err == nil {
		t.Fatal("expected error when percentages != 100")
	}
}

func assertSplits(t *testing.T, got []domain.Split, want map[domain.UserID]domain.Money) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("len=%d, want %d", len(got), len(want))
	}
	var sum domain.Money
	for _, s := range got {
		sum += s.Amount
		if s.Amount != want[s.UserID] {
			t.Errorf("%s: got %d, want %d", s.UserID, s.Amount, want[s.UserID])
		}
	}
	var wantSum domain.Money
	for _, a := range want {
		wantSum += a
	}
	if sum != wantSum {
		t.Errorf("sum=%d, want %d", sum, wantSum)
	}
}
