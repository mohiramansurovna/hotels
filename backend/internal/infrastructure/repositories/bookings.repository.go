package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mohiramansurovna/hotels/backend/internal/core/bookings"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/db"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/mappers"
)

type BookingsRepository struct {
	pool *pgxpool.Pool
}

var _ bookings.IRepository = (*BookingsRepository)(nil)

func NewBookingsRepository(pool *pgxpool.Pool) *BookingsRepository {
	return &BookingsRepository{pool: pool}
}

func (r *BookingsRepository) Create(ctx context.Context, b bookings.Booking) (bookings.Booking, error) {
	q := `
		INSERT INTO bookings (user_id, status, total_price, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	var id pgtype.UUID
	err := db.Conn(ctx, r.pool).QueryRow(ctx, q,
		b.UserID, string(b.Status), b.TotalPrice, b.ExpiresAt, b.CreatedAt, b.UpdatedAt,
	).Scan(&id)
	if err != nil {
		return bookings.Booking{}, err
	}

	b.ID = id.String()
	return b, nil
}

func (r *BookingsRepository) CreateItem(ctx context.Context, i bookings.BookingItem) (bookings.BookingItem, error) {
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

func (r *BookingsRepository) FindByID(ctx context.Context, ID string) (bookings.Booking, error) {
	var row bookingRow
	err := db.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, user_id, status, total_price, expires_at, created_at, updated_at
		FROM bookings
		WHERE id = $1
	`, ID).Scan(
		&row.ID,
		&row.UserID,
		&row.Status,
		&row.TotalPrice,
		&row.ExpiresAt,
		&row.CreatedAt,
		&row.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return bookings.Booking{}, bookings.ErrNotFound
	}
	if err != nil {
		return bookings.Booking{}, err
	}

	return toBookingDomain(row), nil
}

func (r *BookingsRepository) CancelByID(ctx context.Context, bookingID, userID string) (bookings.Booking, bool, error) {
	var row bookingRow
	err := db.Conn(ctx, r.pool).QueryRow(ctx, `
		UPDATE bookings
		SET status = 'cancelled', updated_at = now()
		WHERE id = $1 AND user_id = $2 AND status IN ('pending', 'confirmed')
		RETURNING id, user_id, status, total_price, expires_at, created_at, updated_at
	`, bookingID, userID).Scan(
		&row.ID,
		&row.UserID,
		&row.Status,
		&row.TotalPrice,
		&row.ExpiresAt,
		&row.CreatedAt,
		&row.UpdatedAt,
	)
	if err == nil {
		return toBookingDomain(row), false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return bookings.Booking{}, false, err
	}

	err = db.Conn(ctx, r.pool).QueryRow(ctx, `
		SELECT id, user_id, status, total_price, expires_at, created_at, updated_at
		FROM bookings
		WHERE id = $1 AND user_id = $2
	`, bookingID, userID).Scan(
		&row.ID,
		&row.UserID,
		&row.Status,
		&row.TotalPrice,
		&row.ExpiresAt,
		&row.CreatedAt,
		&row.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return bookings.Booking{}, false, bookings.ErrNotFound
	}
	if err != nil {
		return bookings.Booking{}, false, err
	}

	booking := toBookingDomain(row)
	if booking.Status == bookings.StatusCancelled {
		return booking, true, nil
	}
	return bookings.Booking{}, false, bookings.ErrNotCancellable
}

func (r *BookingsRepository) ListByUserID(ctx context.Context, userID string) ([]bookings.Booking, error) {
	rows, err := db.Conn(ctx, r.pool).Query(ctx, `
		SELECT id, user_id, status, total_price, expires_at, created_at, updated_at
		FROM bookings
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
	`, userID)
	if err != nil {
		return nil, err
	}

	bookingRows, err := pgx.CollectRows(rows, pgx.RowToStructByName[bookingRow])
	if err != nil {
		return nil, err
	}

	result := make([]bookings.Booking, 0, len(bookingRows))
	for _, row := range bookingRows {
		result = append(result, toBookingDomain(row))
	}
	return result, nil
}

func (r *BookingsRepository) FindItemsByBookingID(ctx context.Context, bookingID string) ([]bookings.BookingItem, error) {
	rows, err := db.Conn(ctx, r.pool).Query(ctx, `
		SELECT id, room_id, quantity, adults, children, price_per_night, total_price, check_in, check_out
		FROM booking_items
		WHERE booking_id = $1
		ORDER BY id
	`, bookingID)
	if err != nil {
		return nil, err
	}

	itemRows, err := pgx.CollectRows(rows, pgx.RowToStructByName[bookingItemRow])
	if err != nil {
		return nil, err
	}

	items := make([]bookings.BookingItem, 0, len(itemRows))
	for _, itemRow := range itemRows {
		item, err := toBookingItemDomain(itemRow, bookingID)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

type bookingRow struct {
	ID         pgtype.UUID        `db:"id"`
	UserID     pgtype.UUID        `db:"user_id"`
	Status     string             `db:"status"`
	TotalPrice int64              `db:"total_price"`
	ExpiresAt  pgtype.Timestamptz `db:"expires_at"`
	CreatedAt  pgtype.Timestamptz `db:"created_at"`
	UpdatedAt  pgtype.Timestamptz `db:"updated_at"`
}

func toBookingDomain(r bookingRow) bookings.Booking {
	booking := bookings.Booking{
		ID:         r.ID.String(),
		UserID:     r.UserID.String(),
		Status:     bookings.Status(r.Status),
		TotalPrice: r.TotalPrice,
		CreatedAt:  r.CreatedAt.Time,
		UpdatedAt:  r.UpdatedAt.Time,
	}
	if r.ExpiresAt.Valid {
		booking.ExpiresAt = r.ExpiresAt.Time
	}
	return booking
}

type bookingItemRow struct {
	ID             pgtype.UUID `db:"id"`
	RoomID         pgtype.UUID `db:"room_id"`
	Quantity       int         `db:"quantity"`
	Adults         int16       `db:"adults"`
	Children       int16       `db:"children"`
	PricePerNight  int64       `db:"price_per_night"`
	ItemTotalPrice int64       `db:"total_price"`
	CheckIn        pgtype.Date `db:"check_in"`
	CheckOut       pgtype.Date `db:"check_out"`
}

func toBookingItemDomain(r bookingItemRow, bookingID string) (bookings.BookingItem, error) {
	checkIn, err := mappers.DateToDomainFromRow(r.CheckIn)
	if err != nil {
		return bookings.BookingItem{}, err
	}
	checkOut, err := mappers.DateToDomainFromRow(r.CheckOut)
	if err != nil {
		return bookings.BookingItem{}, err
	}

	return bookings.BookingItem{
		ID:            r.ID.String(),
		BookingID:     bookingID,
		RoomID:        r.RoomID.String(),
		Quantity:      r.Quantity,
		Adults:        r.Adults,
		Children:      r.Children,
		PricePerNight: r.PricePerNight,
		TotalPrice:    r.ItemTotalPrice,
		CheckIn:       checkIn,
		CheckOut:      checkOut,
	}, nil
}

// func (r *BookingsRepository) Update(ctx context.Context /*update args not whole booking entity*/) (bookings.Booking, error) {
// }
