package presenters

import (
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/core/timec"
)

func ToDomainFromHttp(d string) (timec.Date, error) {
	parsed, err := time.Parse("2006-01-02", d)
	if err != nil {
		return timec.Date{}, err
	}

	return timec.Date{
		Value: parsed.UTC(),
	}, nil

}
