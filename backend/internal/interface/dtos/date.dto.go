package dtos

import (
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/core/timec"
)

func DateDTO(d string) (timec.Date, error) {
	parsed, err := time.Parse("02-01-2006", d)
	if err != nil {
		return timec.Date{}, err
	}

	return timec.Date{
		Value: parsed.UTC(),
	}, nil

}
