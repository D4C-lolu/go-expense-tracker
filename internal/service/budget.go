package service

import (
	"expense-tracker/internal/models"
	"expense-tracker/internal/store"
	"expense-tracker/internal/util"
)

type BudgetStatus struct {
	Budget    models.Budget
	Spent     float64
	Remaining float64
	Over      bool
}

func loadBudgetStatuses() ([]BudgetStatus, error) {

	budgetCh := util.Fetch(store.LoadBudgets)
	expensesCh := util.Fetch(store.LoadExpenses)

	br := <-budgetCh
	er := <-expensesCh

	if br.Err != nil {
		return nil, br.Err
	}

	if er.Err != nil {
		return nil, er.Err
	}

	byCategory := make(map[string]float64)
	for _, e := range er.Val {
		byCategory[e.Category] += e.Amount
	}

	statuses := make([]BudgetStatus, 0, len(br.Val))
	for _, b := range br.Val {
		spent := byCategory[b.Category]
		limit := b.MonthLimit
		statuses = append(statuses, BudgetStatus{
			Budget:    b,
			Spent:     spent,
			Remaining: limit - spent,
			Over:      spent > limit,
		})
	}

	return statuses, nil
}

func CheckBudgets() ([]BudgetStatus, error) {
	return loadBudgetStatuses()
}

func GetBudgetWarnings(threshold float64) ([]BudgetStatus, error) {
	statuses, err := loadBudgetStatuses()
	if err != nil {
		return nil, err
	}

	warnings := statuses[:0]

	for _, status := range statuses {
		if status.Spent >= status.Budget.MonthLimit*threshold {
			warnings = append(warnings, status)
		}
	}

	return warnings, nil
}
