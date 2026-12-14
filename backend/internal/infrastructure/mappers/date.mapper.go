package mappers

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mohiramansurovna/hotels/backend/internal/core/timec"
)

func ToRowFromDomain(d timec.Date) pgtype.Date {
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
