package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
	"github.com/mohiramansurovna/hotels/backend/internal/infrastructure/db"
)

type UsersRepository struct {
	pool *pgxpool.Pool
}

func NewUsersRepository(pool *pgxpool.Pool) *UsersRepository {
	return &UsersRepository{pool: pool}
}

const userColumns = `id, cognito_sub, email, first_name, last_name, phone_number`

func (r *UsersRepository) FindByCognitoSub(ctx context.Context, sub string) (users.User, error) {
	row := db.Conn(ctx, r.pool).QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE cognito_sub = $1`, sub)
	return scanUser(row)
}

func (r *UsersRepository) Upsert(ctx context.Context, u users.User) (users.User, error) {
	//QUESTION: EXCLUDED??
	row := db.Conn(ctx, r.pool).QueryRow(ctx, `
		INSERT INTO users (cognito_sub, email, first_name, last_name, phone_number)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (cognito_sub) DO UPDATE SET
			email        = EXCLUDED.email,
			first_name   = EXCLUDED.first_name,
			last_name    = EXCLUDED.last_name,
			phone_number = EXCLUDED.phone_number,
			updated_at   = now()
		RETURNING `+userColumns,
		u.CognitoSub, u.Email, u.FirstName, u.LastName, u.PhoneNumber)
	return scanUser(row)
}

func scanUser(row pgx.Row) (users.User, error) {
	var u users.User
	err := row.Scan(&u.ID, &u.CognitoSub, &u.Email, &u.FirstName, &u.LastName, &u.PhoneNumber)
	if errors.Is(err, pgx.ErrNoRows) {
		return users.User{}, users.ErrUserNotFound
	}
	return u, err
}
