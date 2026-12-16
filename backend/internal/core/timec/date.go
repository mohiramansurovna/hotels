package timec

import (
	"time"
)

type Date struct {
	Value time.Time
}

func (d Date) Nights(to Date) int {
	y1, m1, d1 := d.Value.Date()
	y2, m2, d2 := to.Value.Date()
	a := time.Date(y1, m1, d1, 0, 0, 0, 0, time.UTC)
	b := time.Date(y2, m2, d2, 0, 0, 0, 0, time.UTC)
	return int(b.Sub(a).Hours() / 24)
}
