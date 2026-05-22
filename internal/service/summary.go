package service

import (
	"expense-tracker/internal/models"
	"expense-tracker/internal/store"
	"expense-tracker/internal/util"
)

type Summary struct {
	Total      float64
	ByCategory map[string]float64
	Count      int
}

type BudgetSummary struct {
	Budget    models.Budget
	Expenses  []models.Expense
	Spent     float64
	Remaining float64 // MonthLimit - Spent, can go negative
	Status    string  // "ok", "warning", "exceeded"
}

func Summarize(opts ListOptions) (Summary, error) {
	expenses, _, err := ListExpenses(opts)
	if err != nil {
		return Summary{}, err
	}

	summary := Summary{
		ByCategory: make(map[string]float64),
	}

	for _, e := range expenses {
		summary.Total += e.Amount
		summary.ByCategory[e.Category] += e.Amount
		summary.Count++
	}

	return summary, nil
}

func ListBudgetSummaries(opts ListOptions) ([]BudgetSummary, error) {

	budgetCh := util.Fetch(store.LoadBudgets)
	expensesCh := util.Fetch(func() ([]models.Expense, error) {
		expenses, _, err := ListExpenses(opts)
		return expenses, err
	})

	br := <-budgetCh
	er := <-expensesCh

	if br.Err != nil {
		return nil, br.Err
	}

	if er.Err != nil {
		return nil, er.Err
	}

	budgets, expenses := br.Val, er.Val

	byCategory := make(map[string][]models.Expense)
	for _, e := range expenses {
		byCategory[e.Category] = append(byCategory[e.Category], e)
	}

	summaries := make([]BudgetSummary, 0, len(budgets))
	for _, b := range budgets {
		exps := byCategory[b.Category]
		var spent float64
		for _, exp := range exps {
			spent += exp.Amount
		}
		limit := b.MonthLimit
		remaining := limit - spent

		status := "ok"
		if spent >= limit {
			status = "exceeded"
		} else if spent >= limit*0.8 {
			status = "warning"
		}

		summaries = append(summaries, BudgetSummary{
			Budget:    b,
			Expenses:  exps,
			Spent:     spent,
			Remaining: remaining,
			Status:    status,
		})
	}
	return summaries, nil
}
