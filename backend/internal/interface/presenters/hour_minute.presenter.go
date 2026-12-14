package presenters

import (
	"fmt"

	"github.com/mohiramansurovna/hotels/backend/internal/core/timec"
)

func ToHttpFromDomain(t timec.HourMinute) string {
	return fmt.Sprintf("%02d:%02d", t.Hour, t.Minute)
}
