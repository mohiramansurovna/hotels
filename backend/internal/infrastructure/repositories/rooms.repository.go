package repositories

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mohiramansurovna/hotels/backend/internal/core/rooms"
	"github.com/mohiramansurovna/hotels/backend/internal/core/timec"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/db"
)

type RoomsRepository struct {
	pool *pgxpool.Pool
}

var _ rooms.IRepository = (*RoomsRepository)(nil)

func NewRoomsRepository(pool *pgxpool.Pool) *RoomsRepository {
	return &RoomsRepository{pool: pool}
}

func (r *RoomsRepository) FindByID(ctx context.Context, id string) (rooms.Room, error) {
	rows, err := r.pool.Query(ctx, `SELECT * FROM room_types WHERE id = $1`, id)
	if err != nil {
		return rooms.Room{}, err
	}

	row, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[roomRow])
	if errors.Is(err, pgx.ErrNoRows) {
		return rooms.Room{}, rooms.ErrNotFound
	}
	if err != nil {
		return rooms.Room{}, err
	}

	return toRoomDomain(row), nil
}

func (r *RoomsRepository) IsAvailable(ctx context.Context, roomID string, checkIn, checkOut timec.Date) (bool, error) {
	var available bool
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(i.date) = ($3::date - $2::date)
			AND COALESCE(MIN(i.total_inventory - i.total_reserved), 0) >= 1
		FROM room_types r
		LEFT JOIN room_type_inventory i
			ON i.room_type_id = r.id
			AND i.date >= $2
			AND i.date < $3
		WHERE r.id = $1
		GROUP BY r.id
	`, roomID, checkIn.Value, checkOut.Value).Scan(&available)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, rooms.ErrNotFound
	}
	if err != nil {
		return false, err
	}

	return available, nil
}

func (r *RoomsRepository) ListByHotelID(ctx context.Context, hotelID string) ([]rooms.Room, error) {
	q := `SELECT * FROM room_types WHERE hotel_id=$1`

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

func (r *RoomsRepository) ListByIDs(ctx context.Context, IDs []string) ([]rooms.Room, error) {

	q := `SELECT * FROM room_types WHERE id = ANY($1)`

	rows, err := r.pool.Query(ctx, q, IDs)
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
func (r *RoomsRepository) ReserveInventory(ctx context.Context, roomID string, checkIn, checkOut timec.Date, quantity int) error {
	log.Print(roomID, checkIn, checkOut, quantity)
	nights := checkIn.Nights(checkOut)

	q := `
		UPDATE room_type_inventory
		SET total_reserved = total_reserved + $4
		WHERE room_type_id = $1
		  AND date >= $2
		  AND date < $3
		  AND total_reserved + $4 <= total_inventory
	`
	tag, err := db.Conn(ctx, r.pool).Exec(ctx, q, roomID, checkIn.Value, checkOut.Value, quantity)
	if err != nil {
		return err
	}

	if int(tag.RowsAffected()) != nights {
		return rooms.ErrNotAvailable
	}
	return nil
}

func (r *RoomsRepository) ReleaseInventory(ctx context.Context, roomID string, checkIn, checkOut timec.Date, quantity int) error {
	nights := checkIn.Nights(checkOut)
	tag, err := db.Conn(ctx, r.pool).Exec(ctx, `
		UPDATE room_type_inventory
		SET total_reserved = total_reserved - $4
		WHERE room_type_id = $1
		  AND date >= $2
		  AND date < $3
		  AND total_reserved >= $4
	`, roomID, checkIn.Value, checkOut.Value, quantity)
	if err != nil {
		return err
	}
	if int(tag.RowsAffected()) != nights {
		return rooms.ErrReservationNotFound
	}
	return nil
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
