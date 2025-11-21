package errors

import "fmt"

func Wrap(err error, msg string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", msg, err)
}

func New(msg string) error {
	return fmt.Errorf(msg)
}
