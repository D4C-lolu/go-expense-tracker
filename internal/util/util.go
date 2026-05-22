package util

import (
	"fmt"
	"os"
)

type Pagination struct {
	Page     int
	PageSize int
}

type Result[T any] struct {
	Val T
	Err error
}

func Paginate[T any](items []T, p Pagination) ([]T, int, error) {
	total := len(items)

	if p.Page < 1 {
		p.Page = 1
	}

	if p.PageSize < 1 {
		p.PageSize = 10
	}

	start := (p.Page - 1) * p.PageSize

	if start > total {
		start = total
	}

	end := start + p.PageSize
	if end > total {
		end = total
	}

	return items[start:end], total, nil
}

func Fetch[T any](fn func() (T, error)) <-chan Result[T] {
	ch := make(chan Result[T], 1)

	go func() {
		val, err := fn()
		ch <- Result[T]{val, err}
	}()

	return ch

}

func Fail(err error) int {
	_, _ = fmt.Fprintln(os.Stderr, err)
	return 1
}
