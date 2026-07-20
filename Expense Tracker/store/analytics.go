package store

import (
	"time"

	"expense-tracker/domain"
)

// AnalyticsStore tracks spending and debt aggregates for top-K and monthly queries.
type AnalyticsStore interface {
	RecordPayment(userID domain.UserID, amount domain.Money)
	RecordDebtDelta(userID domain.UserID, delta domain.Money)
	RecordMonthlySpend(userID domain.UserID, at time.Time, amount domain.Money)

	TopSpenders(k int) []domain.UserAmount
	TopBorrowers(k int) []domain.UserAmount
	MonthlySpending(year int, month time.Month) []domain.UserAmount
}
