package identity

import "context"

type IdentityProvider interface {
	VerifyToken(ctx context.Context, token string) (sub string, err error)
	GetEmail(ctx context.Context, token string) (string, error)
}
