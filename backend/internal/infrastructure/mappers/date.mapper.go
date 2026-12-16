package mappers

import (
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mohiramansurovna/hotels/backend/internal/core/timec"
)

func DateToRowFromDomain(d timec.Date) pgtype.Date {
	return pgtype.Date{
		Time: time.Date(
			d.Value.Year(),
			d.Value.Month(),
			d.Value.Day(),
			0, 0, 0, 0,
			time.UTC,
		),
		Valid: true,
	}
}

func DateToDomainFromRow(d pgtype.Date) (timec.Date, error) {
	if !d.Valid {
		return timec.Date{}, fmt.Errorf("invalid database date")
	}

	return timec.Date{Value: d.Time}, nil
}
