package service

import (
	"cmp"
	"expense-tracker/internal/models"
	"expense-tracker/internal/store"
	"expense-tracker/internal/util"
	"slices"
	"strings"
	"time"
)

type ListOptions struct {
	util.Pagination
	SortBy    string
	Category  string
	From      time.Time
	To        time.Time
	MinAmount float64
	MaxAmount float64
	Recurring *bool
}

func ListExpenses(opts ListOptions) ([]models.Expense, int, error) {
	expenses, err := store.LoadExpenses()
	if err != nil {
		return nil, 0, err
	}

	// filter
	filtered := expenses[:0]
	for _, e := range expenses {
		if opts.Category != "" && e.Category != opts.Category {
			continue
		}
		if !opts.From.IsZero() && e.Date.Before(opts.From) {
			continue
		}
		if !opts.To.IsZero() && e.Date.After(opts.To) {
			continue
		}
		if opts.MinAmount > 0 && e.Amount < opts.MinAmount {
			continue
		}
		if opts.MaxAmount > 0 && e.Amount > opts.MaxAmount {
			continue
		}
		if opts.Recurring != nil && e.Recurring != *opts.Recurring {
			continue
		}
		filtered = append(filtered, e)
	}

	// sort
	switch opts.SortBy {
	case "category":
		slices.SortFunc(filtered, func(a, b models.Expense) int {
			return strings.Compare(a.Category, b.Category)
		})
	case "amount":
		slices.SortFunc(filtered, func(a, b models.Expense) int {
			return cmp.Compare(a.Amount, b.Amount)
		})
	default: // date
		slices.SortFunc(filtered, func(a, b models.Expense) int {
			return a.Date.Compare(b.Date)
		})
	}

	// paginate
	return util.Paginate(filtered, opts.Pagination)
}

func ListBudget(p util.Pagination) ([]models.Budget, int, error) {
	budgets, err := store.LoadBudgets()
	if err != nil {
		return nil, 0, err
	}

	return util.Paginate(budgets, p)
}
