package service

import (
	"fmt"
	"strings"
)

func Export(opts ListOptions) (string, error) {
	expenses, _, err := ListExpenses(opts)
	if err != nil {
		return "", err
	}

	var sb strings.Builder

	// header
	sb.WriteString("id,amount,category,description,date,recurring\n")

	// rows
	for _, e := range expenses {
		_, _ = fmt.Fprintf(&sb, "%d,%.2f,%s,%s,%s,%t\n",
			e.ID,
			e.Amount,
			e.Category,
			e.Description,
			e.Date.Format("2006-01-02"),
			e.Recurring,
		)
	}

	return sb.String(), nil
}

func ExportSummary(opts ListOptions) (string, error) {
	summaries, err := ListBudgetSummaries(opts)
	if err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString("Category,Monthly Limit,Spent,Remaining,Status\n")
	for _, e := range summaries {
		_, _ = fmt.Fprintf(&sb, "%s,%.2f,%.2f,%.2f,%s\n",
			e.Budget.Category,
			e.Budget.MonthLimit,
			e.Spent,
			e.Remaining,
			e.Status,
		)
	}
	return sb.String(), nil
}
