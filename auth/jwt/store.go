package jwt

import (
	"context"

	"github.com/AdventurerAmer/ckit/auth/store"
	"github.com/google/uuid"
)

type Store interface {
	CreateUser(ctx context.Context, email, passwordHash string) (store.User, error)
	GetUser(ctx context.Context, id uuid.UUID) (store.User, error)
	GetUserByEmail(ctx context.Context, email string) (store.User, error)
}
