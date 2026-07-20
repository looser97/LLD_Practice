package service

import (
	"fmt"
	"strconv"
	"time"

	"expense-tracker/domain"
	"expense-tracker/split"
	"expense-tracker/store"
)

// Tracker implements ExpenseTracker using injected stores and split strategies.
type Tracker struct {
	users      store.UserStore
	expenses   store.ExpenseStore
	balances   store.BalanceStore
	analytics  store.AnalyticsStore
	strategies map[domain.SplitType]split.Strategy
	nextID     uint64
}

// NewTracker wires an ExpenseTracker with the given dependencies.
// If strategies is nil, built-in Equal/Exact/Percentage strategies are used.
func NewTracker(
	users store.UserStore,
	expenses store.ExpenseStore,
	balances store.BalanceStore,
	analytics store.AnalyticsStore,
	strategies map[domain.SplitType]split.Strategy,
) *Tracker {
	if strategies == nil {
		strategies = split.DefaultStrategies()
	}
	return &Tracker{
		users:      users,
		expenses:   expenses,
		balances:   balances,
		analytics:  analytics,
		strategies: strategies,
	}
}

func (t *Tracker) AddExpense(req AddExpenseRequest) (domain.Expense, error) {
	if req.Amount <= 0 {
		return domain.Expense{}, fmt.Errorf("amount must be positive")
	}
	if req.Timestamp.IsZero() {
		req.Timestamp = time.Now().UTC()
	}
	if _, err := t.users.Get(req.PaidBy); err != nil {
		return domain.Expense{}, fmt.Errorf("payer: %w", err)
	}

	payerInParticipants := false
	for _, id := range req.Participants {
		if _, err := t.users.Get(id); err != nil {
			return domain.Expense{}, fmt.Errorf("participant %s: %w", id, err)
		}
		if id == req.PaidBy {
			payerInParticipants = true
		}
	}
	if !payerInParticipants {
		return domain.Expense{}, fmt.Errorf("payer %s must be included in participants", req.PaidBy)
	}

	strategy, ok := t.strategies[req.SplitType]
	if !ok {
		return domain.Expense{}, fmt.Errorf("unsupported split type %s", req.SplitType)
	}
	splits, err := strategy.Compute(req.Amount, req.Participants, req.SplitParams)
	if err != nil {
		return domain.Expense{}, err
	}
	var sum domain.Money
	for _, s := range splits {
		sum += s.Amount
	}
	if sum != req.Amount {
		return domain.Expense{}, fmt.Errorf("split sum %d != amount %d", sum, req.Amount)
	}

	t.nextID++
	expense := domain.Expense{
		ID:           domain.ExpenseID(strconv.FormatUint(t.nextID, 10)),
		PaidBy:       req.PaidBy,
		Amount:       req.Amount,
		Description:  req.Description,
		Timestamp:    req.Timestamp,
		Participants: append([]domain.UserID(nil), req.Participants...),
		SplitType:    req.SplitType,
		Splits:       splits,
	}
	if err := t.expenses.Add(expense); err != nil {
		return domain.Expense{}, err
	}

	for _, s := range splits {
		if s.UserID == req.PaidBy || s.Amount == 0 {
			continue
		}
		t.balances.Adjust(s.UserID, req.PaidBy, s.Amount)
		t.analytics.RecordDebtDelta(s.UserID, s.Amount)
	}
	t.analytics.RecordPayment(req.PaidBy, req.Amount)
	t.analytics.RecordMonthlySpend(req.PaidBy, req.Timestamp, req.Amount)

	return expense, nil
}

func (t *Tracker) ShowBalance(a, b domain.UserID) (domain.Balance, error) {
	if _, err := t.users.Get(a); err != nil {
		return domain.Balance{}, err
	}
	if _, err := t.users.Get(b); err != nil {
		return domain.Balance{}, err
	}
	amt := t.balances.Get(a, b)
	if amt > 0 {
		return domain.Balance{From: a, To: b, Amount: amt}, nil
	}
	if amt < 0 {
		return domain.Balance{From: b, To: a, Amount: -amt}, nil
	}
	return domain.Balance{From: a, To: b, Amount: 0}, nil
}

func (t *Tracker) ShowUserBalances(userID domain.UserID) ([]domain.Balance, error) {
	if _, err := t.users.Get(userID); err != nil {
		return nil, err
	}
	return t.balances.ForUser(userID), nil
}

func (t *Tracker) ShowAllBalances() ([]domain.Balance, error) {
	return t.balances.All(), nil
}

func (t *Tracker) GetExpenseHistory(userID domain.UserID) ([]domain.Expense, error) {
	if _, err := t.users.Get(userID); err != nil {
		return nil, err
	}
	return t.expenses.History(userID), nil
}

func (t *Tracker) GetTopKSpenders(k int) ([]domain.UserAmount, error) {
	if k <= 0 {
		return nil, fmt.Errorf("k must be positive")
	}
	return t.analytics.TopSpenders(k), nil
}

func (t *Tracker) GetTopKBorrowers(k int) ([]domain.UserAmount, error) {
	if k <= 0 {
		return nil, fmt.Errorf("k must be positive")
	}
	return t.analytics.TopBorrowers(k), nil
}

func (t *Tracker) GetMonthlySpending(year int, month time.Month) ([]domain.UserAmount, error) {
	if month < time.January || month > time.December {
		return nil, fmt.Errorf("invalid month")
	}
	return t.analytics.MonthlySpending(year, month), nil
}
