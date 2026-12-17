package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mohiramansurovna/hotels/backend/internal/core/orders"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/db"
)

type OrdersRepository struct {
	pool *pgxpool.Pool
}

func NewOrdersRepository(pool *pgxpool.Pool) *OrdersRepository {
	return &OrdersRepository{pool: pool}
}

var _ orders.IRepository = (*OrdersRepository)(nil)

func (r *OrdersRepository) Create(ctx context.Context, o orders.Order) (orders.Order, error) {
	q := `INSERT INTO orders (user_id, booking_id, guest_first_name, guest_last_name, guest_phone_number, guest_email, amount, created_at, updated_at) 
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	RETURNING id, order_number
	`
	var (
		id           pgtype.UUID
		order_number int64
	)
	err := db.Conn(ctx, r.pool).QueryRow(ctx, q,
		o.UserID, o.BookingID, o.GuestFirstName, o.GuestLastName, o.GuestPhoneNumber, o.GuestEmail, o.Amount, o.CreatedAt, o.UpdatedAt,
	).Scan(&id, &order_number)
	if err != nil {
		return orders.Order{}, err
	}

	o.ID = id.String()
	o.OrderNumber = order_number
	return o, nil
}

func (r *OrdersRepository) ListByUserId(ctx context.Context, userID string) ([]orders.Order, error) {
	rows, err := db.Conn(ctx, r.pool).Query(ctx, `
		SELECT id, order_number, user_id, booking_id, guest_first_name,
			guest_last_name, guest_phone_number, guest_email, status, amount,
			paid_at, created_at, updated_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC
	`, userID)
	if err != nil {
		return nil, err
	}

	orderRows, err := pgx.CollectRows(rows, pgx.RowToStructByName[orderRow])
	if err != nil {
		return nil, err
	}

	result := make([]orders.Order, 0, len(orderRows))
	for _, row := range orderRows {
		order := orders.Order{
			ID:               row.ID.String(),
			OrderNumber:      row.OrderNumber,
			UserID:           row.UserID.String(),
			BookingID:        row.BookingID.String(),
			GuestFirstName:   row.GuestFirstName,
			GuestLastName:    row.GuestLastName,
			GuestPhoneNumber: row.GuestPhoneNumber,
			GuestEmail:       row.GuestEmail,
			Status:           orders.Status(row.Status),
			Amount:           row.Amount,
			CreatedAt:        row.CreatedAt.Time,
			UpdatedAt:        row.UpdatedAt.Time,
		}
		if row.PaidAt.Valid {
			order.PaidAt = row.PaidAt.Time
		}
		result = append(result, order)
	}

	return result, nil
}

type orderRow struct {
	ID               pgtype.UUID        `db:"id"`
	OrderNumber      int64              `db:"order_number"`
	UserID           pgtype.UUID        `db:"user_id"`
	BookingID        pgtype.UUID        `db:"booking_id"`
	GuestFirstName   string             `db:"guest_first_name"`
	GuestLastName    string             `db:"guest_last_name"`
	GuestPhoneNumber string             `db:"guest_phone_number"`
	GuestEmail       string             `db:"guest_email"`
	Status           string             `db:"status"`
	Amount           int64              `db:"amount"`
	PaidAt           pgtype.Timestamptz `db:"paid_at"`
	CreatedAt        pgtype.Timestamptz `db:"created_at"`
	UpdatedAt        pgtype.Timestamptz `db:"updated_at"`
}
