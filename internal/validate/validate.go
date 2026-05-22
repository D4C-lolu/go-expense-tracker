package validate

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

func Amount(amount float64) error {
	if amount < 0 {
		return errors.New("amount must be positive")
	}

	return nil
}

func Category(category string) error {
	if category == "" {
		return errors.New("category must not be empty")
	}
	return nil
}

func Date(date string) (time.Time, error) {
	if date == "" {
		return time.Now(), nil
	}

	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return time.Time{}, err
	}
	return t, nil
}

func ID(id int) error {
	if id < 1 {
		return errors.New("Invalid ID")
	}
	return nil
}

func DateRange(fromStr, toStr string) (time.Time, time.Time, error) {
	from, err := Date(fromStr)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("--from: %w", err)
	}
	to, err := Date(toStr)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("--to: %w", err)
	}

	if !from.IsZero() && !to.IsZero() && from.After(to) {
		return time.Time{}, time.Time{}, fmt.Errorf("--from: must be after --to")
	}
	return from, to, nil
}

func OptionalBool(s string) (*bool, error) {
	if s == "" {
		return nil, nil
	}
	switch strings.ToLower(s) {
	case "true":
		return new(true), nil
	case "false":
		return new(false), nil
	default:
		return nil, errors.New("invalid optional boolean")
	}
}
