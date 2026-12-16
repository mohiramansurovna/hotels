package presenters

import (
	"github.com/mohiramansurovna/hotels/backend/internal/core/timec"
)

const dateLayout = "2006-01-02"

func DatePresenter(d timec.Date) string {
	return d.Value.Format(dateLayout)
}
