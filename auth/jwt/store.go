package jwt

import (
	"context"
	"time"

	"github.com/AdventurerAmer/ckit/auth/store"
	"github.com/google/uuid"
)

type Store interface {
	CreateUser(ctx context.Context, email, passwordHash string) (store.User, error)
	GetUser(ctx context.Context, id uuid.UUID) (store.User, error)
	GetUserByEmail(ctx context.Context, email string) (store.User, error)
	CreateRefreshToken(ctx context.Context,
		userId uuid.UUID, tokenHash []byte, familyId uuid.UUID, parentId *uuid.UUID, expiresAt time.Time) error
	GetRefreshTokenForUpdate(ctx context.Context, tokenHash []byte) (store.RefreshToken, error)
	RevokeFamily(ctx context.Context, familyId uuid.UUID) (int64, error)
	RotateRefreshToken(ctx context.Context, id uuid.UUID) error
	RevokeFamilyOf(ctx context.Context, tokenHash []byte) error
	WithTx(ctx context.Context, fn func(tctx context.Context) error) error
}
