package display

import (
	"expense-tracker/internal/models"
	"expense-tracker/internal/service"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
)

func newTabWriter() *tabwriter.Writer {
	return tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
}

func flushTabWriter(w *tabwriter.Writer) {
	err := w.Flush()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
	}
}

func PrintExpenses(expenses []models.Expense, total int, page int) {
	w := newTabWriter()
	defer flushTabWriter(w)

	_, _ = fmt.Fprintln(w, "ID\tCATEGORY\tAMOUNT\tDESCRIPTION\tDATE\tRECURRING")
	_, _ = fmt.Fprintln(w, strings.Repeat("-", 80))

	for _, e := range expenses {
		_, _ = fmt.Fprintf(w, "%d\t%s\t%.2f\t%s\t%s\t%t\n",
			e.ID,
			e.Category,
			e.Amount,
			e.Description,
			e.Date.Format("2006-01-02"),
			e.Recurring,
		)
	}
	_, _ = fmt.Fprintln(w, strings.Repeat("-", 80))
	_, _ = fmt.Fprintf(w, "Page %d | Showing %d of %d\n", page, len(expenses), total)
}

func PrintBudgetSummaries(summaries []service.BudgetSummary) {
	w := newTabWriter()
	defer flushTabWriter(w)

	_, _ = fmt.Fprintln(w, "CATEGORY\tLIMIT\tSPENT\tREMAINING\tSTATUS")
	_, _ = fmt.Fprintln(w, strings.Repeat("-", 60))
	for _, s := range summaries {
		_, _ = fmt.Fprintf(w, "%s\t%.2f\t%.2f\t%.2f\t%s\n",
			s.Budget.Category,
			s.Budget.MonthLimit,
			s.Spent,
			s.Remaining,
			s.Status,
		)
	}
}

func PrintSummary(s service.Summary) {
	w := newTabWriter()
	defer flushTabWriter(w)
	_, _ = fmt.Fprintf(w, "Total:\t%.2f\n", s.Total)
	_, _ = fmt.Fprintf(w, "Count:\t%d\n", s.Count)
	_, _ = fmt.Fprintln(w, strings.Repeat("-", 40))
	_, _ = fmt.Fprintln(w, "CATEGORY\tSPENT")
	for cat, amt := range s.ByCategory {
		_, _ = fmt.Fprintf(w, "%s\t%.2f\n", cat, amt)
	}
}

func PrintBudgetWarnings(statuses []service.BudgetStatus) {
	w := newTabWriter()
	defer flushTabWriter(w)
	_, _ = fmt.Fprintln(w, "CATEGORY\tLIMIT\tSPENT\tREMAINING\tOVER")
	_, _ = fmt.Fprintln(w, strings.Repeat("-", 60))
	for _, s := range statuses {
		_, _ = fmt.Fprintf(w, "%s\t%.2f\t%.2f\t%.2f\t%t\n",
			s.Budget.Category,
			s.Budget.MonthLimit,
			s.Spent,
			s.Remaining,
			s.Over,
		)
	}
}
