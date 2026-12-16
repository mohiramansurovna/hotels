package repositories

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mohiramansurovna/hotels/backend/internal/core/bookings"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/db"
)

type BookingsRepository struct {
	pool *pgxpool.Pool
}

var _ bookings.IRepository = (*BookingsRepository)(nil)

func NewBookingsRepository(pool *pgxpool.Pool) *BookingsRepository {
	return &BookingsRepository{pool: pool}
}

func (r *BookingsRepository) Create(ctx context.Context, b bookings.Booking) (bookings.Booking, error) {
	log.Print(b)
	q := `
		INSERT INTO bookings (status, total_price, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	var id pgtype.UUID
	err := db.Conn(ctx, r.pool).QueryRow(ctx, q,
		string(b.Status), b.TotalPrice, b.ExpiresAt, b.CreatedAt, b.UpdatedAt,
	).Scan(&id)
	if err != nil {
		return bookings.Booking{}, err
	}

	b.ID = id.String()
	return b, nil
}

func (r *BookingsRepository) CreateItem(ctx context.Context, i bookings.BookingItem) (bookings.BookingItem, error) {
	log.Print(i)
	q := `
		INSERT INTO booking_items
			(booking_id, room_id, quantity, adults, children, price_per_night, total_price, check_in, check_out)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`

	var id pgtype.UUID
	err := db.Conn(ctx, r.pool).QueryRow(ctx, q,
		i.BookingID, i.RoomID, i.Quantity, i.Adults, i.Children,
		i.PricePerNight, i.TotalPrice, i.CheckIn.Value, i.CheckOut.Value,
	).Scan(&id)
	if err != nil {
		return bookings.BookingItem{}, err
	}

	i.ID = id.String()
	return i, nil
}

// func (r *BookingsRepository) FindByID(ctx context.Context, ID string) (bookings.Booking, error) {}
// func (r *BookingsRepository) ListByUserID(ctx context.Context, userID string) ([]bookings.Booking, error) {
// }
// func (r *BookingsRepository) Update(ctx context.Context /*update args not whole booking entity*/) (bookings.Booking, error) {
// }
