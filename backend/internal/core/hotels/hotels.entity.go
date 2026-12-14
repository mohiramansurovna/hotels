package hotels

import (
	"time"

	"github.com/mohiramansurovna/hotels/backend/internal/core/rooms"
	"github.com/mohiramansurovna/hotels/backend/internal/core/timec"
)

type Hotel struct {
	ID           string //uuidv4
	Name         string
	City         string
	Address      string
	Stars        int16 //QUESTION can i force it between 0-5
	Description  string
	Amenities    []string
	Photos       []string
	CheckInTime  timec.HourMinute
	CheckOutTime timec.HourMinute
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type WithRooms struct {
	ID           string
	Name         string
	City         string
	Address      string
	Stars        int16
	Description  string
	Amenities    []string
	Photos       []string
	CheckInTime  timec.HourMinute
	CheckOutTime timec.HourMinute
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Rooms        []rooms.Room
}
