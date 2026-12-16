package identity

import (
	"context"

	"github.com/mohiramansurovna/hotels/backend/internal/core/users"
)

type Profile struct {
	FirstName   string
	LastName    string
	PhoneNumber string
}

type Service struct {
	provider IdentityProvider
	users    users.IRepository
}

func NewService(provider IdentityProvider, users users.IRepository) *Service {
	return &Service{provider: provider, users: users}
}

func (s *Service) Get(ctx context.Context, sub string) (users.User, error) {
	return s.users.FindByCognitoSub(ctx, sub)
}

func (s *Service) Save(ctx context.Context, sub, token string, p Profile) (users.User, error) {
	email, err := s.provider.GetEmail(ctx, token)
	if err != nil {
		return users.User{}, err
	}

	return s.users.Upsert(ctx, users.User{
		CognitoSub:  sub,
		Email:       email,
		FirstName:   p.FirstName,
		LastName:    p.LastName,
		PhoneNumber: p.PhoneNumber,
	})
}
