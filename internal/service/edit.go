package service

import (
	"expense-tracker/internal/store"
	"fmt"
	"time"
)

type ExpensePatch struct {
	ID          int
	Amount      *float64
	Category    *string
	Description *string
	Date        *time.Time
	Recurring   *bool
}

func Edit(patch ExpensePatch) error {
	expenses, err := store.LoadExpenses()
	if err != nil {
		return err
	}

	found := false

	for i := range expenses {
		if expenses[i].ID == patch.ID {
			if patch.Amount != nil {
				expenses[i].Amount = *patch.Amount
			}
			if patch.Category != nil {
				budgets, err := store.LoadBudgets()
				if err != nil {
					return err
				}
				seenCategory := false
				for _, budget := range budgets {
					if budget.Category == *patch.Category {
						seenCategory = true
						break
					}
				}

				if !seenCategory {
					return fmt.Errorf("Category not found in budgets")
				}
				expenses[i].Category = *patch.Category
			}
			if patch.Description != nil {
				expenses[i].Description = *patch.Description
			}
			if patch.Date != nil {
				expenses[i].Date = *patch.Date
			}
			if patch.Recurring != nil {
				expenses[i].Recurring = *patch.Recurring
			}
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("No expense with ID '%d'", patch.ID)
	}

	return store.SaveExpenses(expenses)

}

func EditBudget(category string, monthLimit float64) error {

	budgets, err := store.LoadBudgets()
	if err != nil {
		return err
	}

	found := false
	for i := range budgets {
		if budgets[i].Category == category {
			budgets[i].MonthLimit = monthLimit
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("no budget found with category: %v", category)
	}

	return store.SaveBudgets(budgets)
}
