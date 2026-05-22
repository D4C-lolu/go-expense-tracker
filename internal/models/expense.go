package models

import "time"

type Expense struct {
	ID          int       `json:"id"`
	Category    string    `json:"category"`
	Amount      float64   `json:"amount"`
	Description string    `json:"description"`
	Date        time.Time `json:"date"`
	Recurring   bool      `json:"recurring"`
}

type Budget struct {
	Category   string  `json:"category"`
	MonthLimit float64 `json:"month_limit"`
}

type Store struct {
	Expenses []Expense `json:"expenses"`
}

type BudgetStore struct {
	Budgets []Budget `json:"budgets"`
}
