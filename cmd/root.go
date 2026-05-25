package cmd

import (
	"expense-tracker/internal/display"
	"expense-tracker/internal/service"
	"expense-tracker/internal/store"
	"expense-tracker/internal/util"
	"expense-tracker/internal/validate"
	"flag"
	"fmt"
	"os"
)

func Run() int {
	if len(os.Args) < 2 {
		printUsage()
		return 1
	}

	switch os.Args[1] {
	case "-h", "--help":
		printUsage()
		return 1
	case "add":
		return runAdd(os.Args[2:])
	case "list":
		return runList(os.Args[2:])
	case "edit":
		return runEdit(os.Args[2:])
	case "delete":
		return runDelete(os.Args[2:])
	case "summarize":
		return runSummary(os.Args[2:])
	case "export":
		return runExport(os.Args[2:])
	case "budget":
		return runBudget(os.Args[2:])
	default:
		_, _ = fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		return 1
	}
}

func printUsage() {
	_, _ = fmt.Fprintf(os.Stderr, `Usage: expense <command> [options]
                                                                                                                                                                                                                                    
  Commands:       
    add       Add a new expense                                                                                                                                                                                                     
    list      List expenses (with filters)
    edit      Edit an expense by ID
    delete    Delete an expense by ID                                                                                                                                                                                               
    summary   Show spending summary
    export    Export expenses to CSV                                                                                                                                                                                                
    budget    Manage budgets (add, list, edit, delete, check, warnings)
                                                                                                                                                                                                                                    
  Run 'expense <command> -h' for command-specific options.
  `)
}

func runAdd(args []string) int {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	amount := fs.Float64("amount", 0, "expense amount (required)")
	category := fs.String("category", "", "category (required)")
	desc := fs.String("desc", "", "description")
	dateStr := fs.String("date", "", "date YYYY-MM-DD (default: today)")
	recurring := fs.Bool("recurring", false, "recurring expense")
	if err := fs.Parse(args); err != nil {
		return util.Fail(err)
	}

	if err := validate.Amount(*amount); err != nil {
		return util.Fail(err)
	}

	if err := validate.Category(*category); err != nil {
		return util.Fail(err)
	}

	date, err := validate.Date(*dateStr)
	if err != nil {
		return util.Fail(err)
	}

	// wrap in lock
	err = store.WithLock(func() error {
		return service.Add(*amount, *desc, *category, date, *recurring)
	})

	if err != nil {
		return util.Fail(err)
	}

	fmt.Println("Expense added.")
	return 0
}

func runList(args []string) int {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	category := fs.String("category", "", "filter by category")
	fromStr := fs.String("from", "", "from date YYYY-MM-DD")
	toStr := fs.String("to", "", "to date YYYY-MM-DD")
	minAmount := fs.Float64("min", 0, "minimum amount")
	maxAmount := fs.Float64("max", 0, "maximum amount")
	recurringStr := fs.String("recurring", "", "filter: true/false")
	sortBy := fs.String("sort", "date", "sort by: date, category, amount")
	page := fs.Int("page", 1, "page number")
	pageSize := fs.Int("size", 10, "page size")

	if err := fs.Parse(args); err != nil {
		util.Fail(err)
	}

	from, to, err := validate.DateRange(*fromStr, *toStr)
	if err != nil {
		return util.Fail(err)
	}

	recurring, err := validate.OptionalBool(*recurringStr)
	if err != nil {
		return util.Fail(err)
	}

	opts := service.ListOptions{
		Category:  *category,
		SortBy:    *sortBy,
		From:      from,
		To:        to,
		Recurring: recurring,
		MinAmount: *minAmount,
		MaxAmount: *maxAmount,
		Pagination: util.Pagination{
			Page:     *page,
			PageSize: *pageSize,
		},
	}

	expenses, total, err := service.ListExpenses(opts)
	if err != nil {
		return util.Fail(err)
	}

	display.PrintExpenses(expenses, total, *page)
	return 0
}

func runEdit(args []string) int {
	fs := flag.NewFlagSet("edit", flag.ContinueOnError)
	id := fs.Int("id", 0, "expense ID (required)")
	amount := fs.Float64("amount", 0, "new amount")
	category := fs.String("category", "", "new category")
	desc := fs.String("desc", "", "new description")
	dateStr := fs.String("date", "", "new date YYYY-MM-DD")
	recurringStr := fs.String("recurring", "", "true/false")

	if err := fs.Parse(args); err != nil {
		return util.Fail(err)
	}

	if err := validate.ID(*id); err != nil {
		return util.Fail(err)
	}

	patch := service.ExpensePatch{ID: *id}

	var visitErr error
	fs.Visit(func(f *flag.Flag) {
		if visitErr != nil {
			return
		}
		switch f.Name {
		case "amount":
			patch.Amount = amount
		case "category":
			patch.Category = category
		case "desc":
			patch.Description = desc
		case "date":
			d, err := validate.Date(*dateStr)
			if err != nil {
				visitErr = err
				return
			}
			patch.Date = &d
		case "recurring":
			r, err := validate.OptionalBool(*recurringStr)
			if err != nil {
				visitErr = err
				return
			}
			patch.Recurring = r
		}
	})
	if visitErr != nil {
		return util.Fail(visitErr)
	}

	err := store.WithLock(func() error {
		return service.Edit(patch)
	})
	if err != nil {
		return util.Fail(err)
	}

	fmt.Println("Expense edited.")
	return 0
}

func runDelete(args []string) int {
	fs := flag.NewFlagSet("delete", flag.ContinueOnError)
	id := fs.Int("id", 0, "expense ID (required)")

	if err := fs.Parse(args); err != nil {
		return util.Fail(err)
	}

	if err := validate.ID(*id); err != nil {
		return util.Fail(err)
	}

	err := store.WithLock(func() error {
		return service.DeleteExpense(*id)
	})

	if err != nil {
		return util.Fail(err)
	}
	fmt.Println("Expense deleted.")
	return 0
}

func runSummary(args []string) int {
	fs := flag.NewFlagSet("summarize", flag.ContinueOnError)

	category := fs.String("category", "", "filter by category")
	fromStr := fs.String("from", "", "from date YYYY-MM-DD")
	toStr := fs.String("to", "", "to date YYYY-MM-DD")
	minAmount := fs.Float64("min", 0, "minimum amount")
	maxAmount := fs.Float64("max", 0, "maximum amount")
	recurringStr := fs.String("recurring", "", "filter: true/false")

	if err := fs.Parse(args); err != nil {
		return util.Fail(err)
	}

	from, to, err := validate.DateRange(*fromStr, *toStr)
	if err != nil {
		return util.Fail(err)
	}

	recurring, err := validate.OptionalBool(*recurringStr)
	if err != nil {
		return util.Fail(err)
	}

	opts := service.ListOptions{
		Category:  *category,
		From:      from,
		To:        to,
		Recurring: recurring,
		MinAmount: *minAmount,
		MaxAmount: *maxAmount,
	}

	summary, err := service.Summarize(opts)
	if err != nil {
		return util.Fail(err)
	}

	display.PrintSummary(summary)
	return 0
}

func runExport(args []string) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)

	category := fs.String("category", "", "filter by category")
	fromStr := fs.String("from", "", "from date YYYY-MM-DD")
	toStr := fs.String("to", "", "to date YYYY-MM-DD")
	minAmount := fs.Float64("min", 0, "minimum amount")
	maxAmount := fs.Float64("max", 0, "maximum amount")
	recurringStr := fs.String("recurring", "", "filter: true/false")
	outFile := fs.String("out", "", "output file (default: stdout)")

	if err := fs.Parse(args); err != nil {
		return util.Fail(err)
	}

	from, to, err := validate.DateRange(*fromStr, *toStr)
	if err != nil {
		return util.Fail(err)
	}

	recurring, err := validate.OptionalBool(*recurringStr)
	if err != nil {
		return util.Fail(err)
	}

	opts := service.ListOptions{
		Category:  *category,
		From:      from,
		To:        to,
		Recurring: recurring,
		MinAmount: *minAmount,
		MaxAmount: *maxAmount,
	}

	csv, err := service.Export(opts)
	if err != nil {
		return util.Fail(err)
	}

	if *outFile == "" {
		fmt.Print(csv)
	} else {
		if err := os.WriteFile(*outFile, []byte(csv), 0644); err != nil {
			return util.Fail(err)
		}
		fmt.Printf("Exported to %s\n", *outFile)
	}

	return 0
}

func runBudget(args []string) int {
	if len(args) < 1 {
		printBudgetUsage()
		return 1
	}

	switch args[0] {
	case "-h", "--help":
		printBudgetUsage()
		return 0
	case "add":
		return runBudgetAdd(args[1:])
	case "edit":
		return runBudgetEdit(args[1:])
	case "delete":
		return runBudgetDelete(args[1:])
	case "list":
		return runBudgetList(args[1:])
	case "check":
		return runBudgetCheck(args[1:])
	case "warnings":
		return runBudgetWarnings(args[1:])
	default:
		_, _ = fmt.Fprintf(os.Stderr, "unknown budget subcommand: %s\n", args[0])
		printBudgetUsage()
		return 1
	}
}

func printBudgetUsage() {
	_, _ = fmt.Fprintln(os.Stderr, `Usage: expense budget <subcommand> [options]

  Subcommands:
    add       Add a new budget (--category, --limit)
    edit      Edit a budget limit (--category, --limit)
    delete    Delete a budget (--category)
    list      List all budgets with spending summary
    check     Check budget statuses (spent vs limit)
    warnings  Show budgets nearing or exceeding limit (--threshold)

  Run 'expense budget <subcommand> -h' for options.
`)
}

func runBudgetAdd(args []string) int {
	fs := flag.NewFlagSet("budget add", flag.ContinueOnError)
	category := fs.String("category", "", "category (required)")
	limit := fs.Float64("limit", 0, "monthly limit (required)")
	if err := fs.Parse(args); err != nil {
		return util.Fail(err)
	}
	if err := validate.Category(*category); err != nil {
		return util.Fail(err)
	}
	if err := validate.Amount(*limit); err != nil {
		return util.Fail(err)
	}
	err := store.WithLock(func() error {
		return service.AddBudget(*category, *limit)
	})
	if err != nil {
		return util.Fail(err)
	}
	fmt.Println("Budget added.")
	return 0
}

func runBudgetEdit(args []string) int {
	fs := flag.NewFlagSet("budget edit", flag.ContinueOnError)
	category := fs.String("category", "", "category (required)")
	limit := fs.Float64("limit", 0, "new monthly limit (required)")
	if err := fs.Parse(args); err != nil {
		return util.Fail(err)
	}
	if err := validate.Category(*category); err != nil {
		return util.Fail(err)
	}
	if err := validate.Amount(*limit); err != nil {
		return util.Fail(err)
	}
	err := store.WithLock(func() error {
		return service.EditBudget(*category, *limit)
	})
	if err != nil {
		return util.Fail(err)
	}
	fmt.Println("Budget edited.")
	return 0
}

func runBudgetDelete(args []string) int {
	fs := flag.NewFlagSet("budget delete", flag.ContinueOnError)
	category := fs.String("category", "", "category (required)")
	if err := fs.Parse(args); err != nil {
		return util.Fail(err)
	}
	if err := validate.Category(*category); err != nil {
		return util.Fail(err)
	}
	err := store.WithLock(func() error {
		return service.DeleteBudget(*category)
	})
	if err != nil {
		return util.Fail(err)
	}
	fmt.Println("Budget deleted.")
	return 0
}

func runBudgetList(args []string) int {
	fs := flag.NewFlagSet("budget list", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return util.Fail(err)
	}
	summaries, err := service.ListBudgetSummaries(service.ListOptions{})
	if err != nil {
		return util.Fail(err)
	}
	display.PrintBudgetSummaries(summaries)
	return 0
}

func runBudgetCheck(args []string) int {
	fs := flag.NewFlagSet("budget check", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return util.Fail(err)
	}
	statuses, err := service.CheckBudgets()
	if err != nil {
		return util.Fail(err)
	}
	display.PrintBudgetWarnings(statuses)
	return 0
}

func runBudgetWarnings(args []string) int {
	fs := flag.NewFlagSet("budget warnings", flag.ContinueOnError)
	threshold := fs.Float64("threshold", 0.8, "warning threshold (0.0-1.0)")
	if err := fs.Parse(args); err != nil {
		return util.Fail(err)
	}
	if *threshold < 0 || *threshold > 1 {
		return util.Fail(fmt.Errorf("threshold must be between 0.0 and 1.0"))
	}
	statuses, err := service.GetBudgetWarnings(*threshold)
	if err != nil {
		return util.Fail(err)
	}
	if len(statuses) == 0 {
		fmt.Println("No budget warnings.")
		return 0
	}
	display.PrintBudgetWarnings(statuses)
	return 0
}
