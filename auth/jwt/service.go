package jwt

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/AdventurerAmer/ckit/auth"
	"github.com/AdventurerAmer/ckit/errs"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Errors clients see. Login and refresh failures say as little as possible.
var (
	ErrEmailTaken          = fmt.Errorf("%w: email already registered", errs.Conflict)
	ErrInvalidCredentials  = fmt.Errorf("%w: invalid email or password", errs.Unauthenticated)
	ErrInvalidRefreshToken = fmt.Errorf("%w: invalid refresh token", errs.Unauthenticated)
	ErrUserNotFound        = fmt.Errorf("user %w", errs.NotFound)
)

type User struct {
	Id        uuid.UUID
	Email     string
	CreatedAt time.Time
}

type Tokens struct {
	Access    string
	ExpiresIn time.Duration
	Refresh   string
}

type Service struct {
	store      Store
	signer     *Signer
	refreshTTL time.Duration
	dummyHash  string
}

// NewService returns a Service that keeps users and refresh tokens in pool's
// database, and signs access tokens with signer.
func NewService(store Store, signer *Signer, refreshTTL time.Duration) *Service {
	// What Login checks a password against when the email isn't registered.
	// Its password is random, and thrown away.
	dummy, _ := auth.HashPassword(context.Background(), rand.Text()) // only fails if canceled
	return &Service{
		store:      store,
		signer:     signer,
		refreshTTL: refreshTTL,
		dummyHash:  dummy,
	}
}

func (s *Service) Register(ctx context.Context, email, password string) (User, error) {
	v := errs.NewValidation()
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email || len(email) > 254 {
		v.Add("email", "must be a valid email address")
	}
	if n := utf8.RuneCountInString(password); n < 12 || n > 128 {
		v.Add("password", "must be 12 to 128 characters long")
	}
	if err := v.Err(); err != nil {
		return User{}, fmt.Errorf("validation: %w", err)
	}

	hash, err := auth.HashPassword(ctx, password)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}

	u, err := s.store.CreateUser(ctx, email, hash)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			return User{}, ErrEmailTaken // unique_violation
		}
		return User{}, fmt.Errorf("create user: %w", err)
	}
	return User{Id: u.Id, Email: email, CreatedAt: u.CreatedAt}, nil
}

func (s *Service) Refresh(ctx context.Context, token string) (Tokens, error) {
	var tokens Tokens
	fn := func(tctx context.Context) error {
		old, err := s.store.GetRefreshTokenForUpdate(tctx, hashToken(token))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidRefreshToken
		}
		if err != nil {
			return fmt.Errorf("get refresh token: %w", err)
		}
		if old.RevokedAt != nil || !old.ExpiresAt.After(time.Now()) {
			return ErrInvalidRefreshToken
		}
		if old.RotatedAt != nil {
			n, err := s.store.RevokeFamily(tctx, old.FamilyId)
			if err != nil {
				return fmt.Errorf("revoke family: %w", err)
			}
			slog.WarnContext(tctx, "refresh token reused, family revoked",
				"user_id", old.UserId, "family_id", old.FamilyId, "revoken", n)
			return ErrInvalidRefreshToken
		}
		if err := s.store.RotateRefreshToken(tctx, old.Id); err != nil {
			return fmt.Errorf("rotate refresh token: %w", err)
		}
		tokens, err = s.issue(tctx, old.UserId, old.FamilyId, &old.Id)
		if err != nil {
			return err
		}
		return nil
	}

	if err := s.store.WithTx(ctx, fn); err != nil {
		return Tokens{}, fmt.Errorf("translation: %w", err)
	}

	return tokens, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (Tokens, error) {
	u, err := s.store.GetUserByEmail(ctx, strings.TrimSpace(email))
	if errors.Is(err, pgx.ErrNoRows) {
		auth.VerifyPassword(ctx, password, s.dummyHash)
		return Tokens{}, ErrInvalidCredentials
	}
	if err != nil {
		return Tokens{}, fmt.Errorf("get user: %w", err)
	}
	ok, err := auth.VerifyPassword(ctx, password, u.PasswordHash)
	if err != nil {
		return Tokens{}, nil
	}
	if !ok {
		return Tokens{}, ErrInvalidCredentials
	}
	return s.issue(ctx, u.Id, uuid.New(), nil)
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if err := s.store.RevokeFamilyOf(ctx, hashToken(token)); err != nil {
		return fmt.Errorf("revoke family: %w", err)
	}
	return nil
}

// User returns the user with the given ID.
func (s *Service) User(ctx context.Context, id uuid.UUID) (User, error) {
	u, err := s.store.GetUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	return User{
		Id:        u.Id,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
	}, nil
}

func (s *Service) issue(ctx context.Context, userId, family uuid.UUID, parent *uuid.UUID) (Tokens, error) {
	now := time.Now()
	access, err := s.signer.Issue(userId, now)
	if err != nil {
		return Tokens{}, err
	}
	refresh := newRefreshToken()
	if err := s.store.CreateRefreshToken(ctx, userId, hashToken(refresh), family, parent, now.Add(s.refreshTTL)); err != nil {
		return Tokens{}, fmt.Errorf("store refresh token: %w", err)
	}
	return Tokens{Access: access, ExpiresIn: s.signer.ttl, Refresh: refresh}, nil
}

func newRefreshToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
