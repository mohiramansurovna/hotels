package users

import "context"

type IRepository interface {
	FindByCognitoSub(ctx context.Context, sub string) (User, error)
	Upsert(ctx context.Context, user User) (User, error)
}
