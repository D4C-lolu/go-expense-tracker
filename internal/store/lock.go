package store

import (
	"errors"
	"fmt"
	"os"
	"time"
)

const lockFile = "data/expenses.lock"

func AcquireLock() error {
	deadline := time.Now().Add(3 * time.Second)

	for time.Now().Before(deadline) {
		f, err := os.OpenFile(lockFile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			if closeErr := f.Close(); closeErr != nil {
				return closeErr
			}
			return nil // created the file → we own the lock
		}

		if errors.Is(err, os.ErrExist) {
			time.Sleep(50 * time.Millisecond)
			continue // someone else owns it → retry
		}

		return err // unexpected error
	}

	return errors.New("could not acquire lock: another instance may be running")
}

func ReleaseLock() error {
	return os.Remove(lockFile)
}

func WithLock(fn func() error) error {
	err := AcquireLock()
	if err != nil {
		return err
	}
	defer func() {
		if err := ReleaseLock(); err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "warning: failed to release lock: %v\n", err)
		}
	}()
	return fn()
}
