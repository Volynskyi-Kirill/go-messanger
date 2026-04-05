package message

import "fmt"

const (
	minLimit = 1
	maxLimit = 500
)

var ErrLimitOutOfBounds = fmt.Errorf("limit value must be in following bounds: %d - %d", minLimit, maxLimit)

func validateLimit(limit int) error {
	if limit < minLimit || limit > maxLimit {
		return ErrLimitOutOfBounds
	}

	return nil
}
