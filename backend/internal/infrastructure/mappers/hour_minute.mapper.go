package mappers

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/mohiramansurovna/hotels/backend/internal/core/timec"
)

func ToDomainFromRow(t pgtype.Time) (timec.HourMinute, error) {
	if !t.Valid {
		return timec.HourMinute{}, fmt.Errorf("invalid database time")
	}

	if t.Microseconds < 0 || t.Microseconds >= 24*60*60*1_000_000 {
		return timec.HourMinute{}, fmt.Errorf("database time out of range")
	}

	// HourMinute cannot represent seconds or fractional seconds.
	if t.Microseconds%(60*1_000_000) != 0 {
		return timec.HourMinute{}, fmt.Errorf("database time contains seconds")
	}

	totalMinutes := t.Microseconds / (60 * 1_000_000)

	return timec.HourMinute{
		Hour:   int(totalMinutes / 60),
		Minute: int(totalMinutes % 60),
	}, nil
}
