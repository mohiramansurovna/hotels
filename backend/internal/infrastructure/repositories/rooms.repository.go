package repositories

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mohiramansurovna/hotels/backend/internal/core/rooms"
)

type RoomsRepository struct {
	pool *pgxpool.Pool
}

var _ rooms.IRepository = (*RoomsRepository)(nil)

func NewRoomsRepository(pool *pgxpool.Pool) *RoomsRepository {
	return &RoomsRepository{pool: pool}
}

func (r *RoomsRepository) ListByHotelId(ctx context.Context, hotelID string) ([]rooms.Room, error) {
	q := `SELECT * FROM rooms_types WHERE hotel_id=$1`

	rows, err := r.pool.Query(ctx, q, hotelID)
	if err != nil {
		return nil, err
	}

	roomRows, err := pgx.CollectRows(rows, pgx.RowToStructByName[roomRow])
	if err != nil {
		return nil, err
	}

	result := make([]rooms.Room, 0, len(roomRows))

	for _, row := range roomRows {
		result = append(result, toRoomDomain(row))
	}

	return result, nil
}

type roomRow struct {
	ID               pgtype.UUID `db:"id"`
	HotelID          pgtype.UUID `db:"hotel_id"`
	Name             string      `db:"name"`
	CapacityAdults   int16       `db:"capacity_adults"`
	CapacityChildren int16       `db:"capacity_children"`
	AreaSqm          int         `db:"area_sqm"`
	Beds             string      `db:"beds"`
	Amenities        []string    `db:"amenities"`
	Photos           []string    `db:"photos"`
	PricePerNight    int64       `db:"price_per_night"`
	CreatedAt        time.Time   `db:"created_at"`
	UpdatedAt        time.Time   `db:"updated_at"`
}

func toRoomDomain(r roomRow) rooms.Room {
	return rooms.Room{
		ID:               r.ID.String(),
		HotelID:          r.HotelID.String(),
		Name:             r.Name,
		CapacityAdults:   int(r.CapacityAdults),
		CapacityChildren: int(r.CapacityChildren),
		AreaSqm:          r.AreaSqm,
		Beds:             r.Beds,
		Amenities:        r.Amenities,
		Photos:           r.Photos,
		PricePerNight:    r.PricePerNight,
		CreatedAt:        r.CreatedAt,
		UpdatedAt:        r.UpdatedAt,
	}
}
