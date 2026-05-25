package store

import (
	"encoding/json"
	"errors"
	"expense-tracker/internal/models"
	"fmt"
	"os"
)

const (
	expensesFile = "data/expenses.json"
	budgetsFile  = "data/budgets.json"
)

func ensureDataDir() error {
	return os.MkdirAll("data", 0755)
}

func LoadExpenses() ([]models.Expense, error) {
	if err := ensureDataDir(); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(expensesFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []models.Expense{}, nil
		}
		return nil, err
	}

	var s models.Store
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}

	return s.Expenses, nil
}

func SaveExpenses(expenses []models.Expense) error {
	if err := ensureDataDir(); err != nil {
		return err
	}

	s := models.Store{Expenses: expenses}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp("data", "expenses-*.json")
	if err != nil {
		return err
	}
	_ = tmp.Close()

	defer func() {
		if err != nil {
			if removeErr := os.Remove(tmp.Name()); removeErr != nil {
				_, _ = fmt.Fprintf(os.Stderr, "warning: failed to remove temp file: %v\n", removeErr)
			}
		}
	}()

	err = os.WriteFile(tmp.Name(), data, 0644)
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), expensesFile)
}

func LoadBudgets() ([]models.Budget, error) {
	if err := ensureDataDir(); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(budgetsFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []models.Budget{}, nil
		}
		return nil, err
	}

	var budgetStore models.BudgetStore
	if err := json.Unmarshal(data, &budgetStore); err != nil {
		return nil, err
	}

	return budgetStore.Budgets, nil
}

func SaveBudgets(budgets []models.Budget) error {
	if err := ensureDataDir(); err != nil {
		return err
	}

	b := models.BudgetStore{Budgets: budgets}
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp("data", "budgets-*.json")
	if err != nil {
		return err
	}
	_ = tmp.Close()

	defer func() {
		if err != nil {
			if removeErr := os.Remove(tmp.Name()); removeErr != nil {
				_, _ = fmt.Fprintf(os.Stderr, "warning: failed to remove temp file: %v\n", removeErr)
			}
		}
	}()

	err = os.WriteFile(tmp.Name(), data, 0644)
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), budgetsFile)

}
