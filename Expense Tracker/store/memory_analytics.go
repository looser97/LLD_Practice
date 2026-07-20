package store

import (
	"container/heap"
	"fmt"
	"time"

	"expense-tracker/domain"
)

// MemoryAnalyticsStore tracks payment, debt, and monthly aggregates.
// Top-K uses a size-k heap over current scores (O(n log k) per query).
type MemoryAnalyticsStore struct {
	paid    map[domain.UserID]domain.Money
	debt    map[domain.UserID]domain.Money
	monthly map[string]map[domain.UserID]domain.Money
}

func NewMemoryAnalyticsStore() *MemoryAnalyticsStore {
	return &MemoryAnalyticsStore{
		paid:    make(map[domain.UserID]domain.Money),
		debt:    make(map[domain.UserID]domain.Money),
		monthly: make(map[string]map[domain.UserID]domain.Money),
	}
}

func (s *MemoryAnalyticsStore) RecordPayment(userID domain.UserID, amount domain.Money) {
	if amount == 0 {
		return
	}
	s.paid[userID] += amount
}

func (s *MemoryAnalyticsStore) RecordDebtDelta(userID domain.UserID, delta domain.Money) {
	if delta == 0 {
		return
	}
	s.debt[userID] += delta
	if s.debt[userID] == 0 {
		delete(s.debt, userID)
	}
}

func (s *MemoryAnalyticsStore) RecordMonthlySpend(userID domain.UserID, at time.Time, amount domain.Money) {
	if amount == 0 {
		return
	}
	key := monthKey(at)
	inner, ok := s.monthly[key]
	if !ok {
		inner = make(map[domain.UserID]domain.Money)
		s.monthly[key] = inner
	}
	inner[userID] += amount
}

func (s *MemoryAnalyticsStore) TopSpenders(k int) []domain.UserAmount {
	return topK(s.paid, k)
}

func (s *MemoryAnalyticsStore) TopBorrowers(k int) []domain.UserAmount {
	return topK(s.debt, k)
}

func (s *MemoryAnalyticsStore) MonthlySpending(year int, month time.Month) []domain.UserAmount {
	key := fmt.Sprintf("%04d-%02d", year, int(month))
	inner := s.monthly[key]
	if len(inner) == 0 {
		return nil
	}
	return topK(inner, len(inner))
}

func monthKey(at time.Time) string {
	return fmt.Sprintf("%04d-%02d", at.Year(), int(at.Month()))
}

func topK(scores map[domain.UserID]domain.Money, k int) []domain.UserAmount {
	if k <= 0 || len(scores) == 0 {
		return nil
	}
	h := &minScoreHeap{}
	heap.Init(h)
	for id, amount := range scores {
		if amount <= 0 {
			continue
		}
		entry := domain.UserAmount{UserID: id, Amount: amount}
		if h.Len() < k {
			heap.Push(h, entry)
			continue
		}
		if amount > (*h)[0].Amount || (amount == (*h)[0].Amount && id < (*h)[0].UserID) {
			heap.Pop(h)
			heap.Push(h, entry)
		}
	}
	out := make([]domain.UserAmount, h.Len())
	for i := len(out) - 1; i >= 0; i-- {
		out[i] = heap.Pop(h).(domain.UserAmount)
	}
	return out
}

// minScoreHeap is a min-heap by Amount, then UserID (for tie-break when replacing).
type minScoreHeap []domain.UserAmount

func (h minScoreHeap) Len() int { return len(h) }
func (h minScoreHeap) Less(i, j int) bool {
	if h[i].Amount != h[j].Amount {
		return h[i].Amount < h[j].Amount
	}
	return h[i].UserID > h[j].UserID
}
func (h minScoreHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *minScoreHeap) Push(x any)   { *h = append(*h, x.(domain.UserAmount)) }
func (h *minScoreHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}
