package service

import (
	"expense-tracker/internal/models"
	"expense-tracker/internal/store"
	"expense-tracker/internal/util"
	"fmt"
	"time"
)

func Add(amount float64, description, category string, date time.Time, recurring bool) error {

	expenseCh := util.Fetch(store.LoadExpenses)
	budgetCh := util.Fetch(store.LoadBudgets)

	er := <-expenseCh
	br := <-budgetCh

	if er.Err != nil {
		return er.Err
	}

	if br.Err != nil {
		return br.Err
	}
	expenses := er.Val

	budgets := br.Val

	seenBudget := false

	for _, budget := range budgets {
		if budget.Category == category {
			seenBudget = true
			break
		}
	}

	if !seenBudget {
		return fmt.Errorf("category %v not found in budgets", category)
	}

	newExpense := models.Expense{
		ID:          nextID(expenses),
		Amount:      amount,
		Description: description,
		Category:    category,
		Date:        date,
		Recurring:   recurring,
	}

	expenses = append(expenses, newExpense)

	if err := store.SaveExpenses(expenses); err != nil {
		return err
	}
	return nil
}

func AddBudget(category string, monthLimit float64) error {

	budgets, err := store.LoadBudgets()
	if err != nil {
		return err
	}

	for _, budget := range budgets {
		if budget.Category == category {
			return fmt.Errorf("category %v already exists", category)
		}
	}

	newBudget := models.Budget{
		Category:   category,
		MonthLimit: monthLimit,
	}

	budgets = append(budgets, newBudget)

	if err := store.SaveBudgets(budgets); err != nil {
		return err
	}

	return nil
}

func nextID(expenses []models.Expense) int {
	maxID := 0
	for _, expense := range expenses {
		if expense.ID > maxID {
			maxID = expense.ID
		}
	}
	return maxID + 1
}
