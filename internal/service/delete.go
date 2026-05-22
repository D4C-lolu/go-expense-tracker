package service

import (
	"expense-tracker/internal/store"
	"fmt"
)

func DeleteExpense(id int) error {
	expenses, err := store.LoadExpenses()
	if err != nil {
		return err
	}

	filtered := expenses[:0]

	for _, expense := range expenses {
		if expense.ID != id {
			filtered = append(filtered, expense)
		}
	}

	if len(filtered) == len(expenses) {
		return fmt.Errorf("No expense found with id: %v", id)
	}

	return store.SaveExpenses(filtered)
}

func DeleteBudget(category string) error {

	budgets, err := store.LoadBudgets()
	if err != nil {
		return err
	}

	filtered := budgets[:0]

	for _, budget := range budgets {
		if budget.Category != category {
			filtered = append(filtered, budget)
		}
	}

	if len(filtered) == len(budgets) {
		return fmt.Errorf("No budgets found with category: %v", category)
	}

	return store.SaveBudgets(filtered)
}
