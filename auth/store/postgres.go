package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	pool *pgxpool.Pool
}

func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (p *Postgres) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
	query := `
		INSERT INTO users(email, password_hash)
		VALUES ($1, $2)
		RETURNING id, created_at
	`
	u := User{
		Email:        email,
		PasswordHash: passwordHash,
	}
	if err := p.pool.QueryRow(ctx, query, email, passwordHash).Scan(&u.Id, &u.CreatedAt); err != nil {
		return User{}, err
	}

	return u, nil
}

func (p *Postgres) GetUser(ctx context.Context, id uuid.UUID) (User, error) {
	query := `
		SELECT email, password_hash, created_at FROM users
		WHERE id = $1
	`
	u := User{Id: id}
	if err := p.queryRow(ctx, query, id).Scan(&u.Email, &u.PasswordHash, &u.CreatedAt); err != nil {
		return User{}, err
	}

	return u, nil
}

func (p *Postgres) GetUserByEmail(ctx context.Context, email string) (User, error) {
	query := `
		SELECT id, password_hash, created_at FROM users
		WHERE email = $1
	`
	u := User{Email: email}
	if err := p.queryRow(ctx, query, email).Scan(&u.Id, &u.PasswordHash, &u.CreatedAt); err != nil {
		return User{}, err
	}

	return u, nil
}

func (p *Postgres) CreateRefreshToken(ctx context.Context,
	userId uuid.UUID, tokenHash []byte, familyId uuid.UUID, parentId *uuid.UUID, expiresAt time.Time) error {
	query := `
		INSERT INTO refresh_tokens (user_id, token_hash, family_id, parent_id, expires_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	if _, err := p.exec(ctx, query, userId, tokenHash, familyId, parentId, expiresAt); err != nil {
		return err
	}

	return nil
}

func (p *Postgres) GetRefreshTokenForUpdate(ctx context.Context, tokenHash []byte) (RefreshToken, error) {
	query := `
		SELECT id, user_id, family_id, parent_id, rotated_at, revoked_at, expires_at, created_at
		FROM refresh_tokens
		WHERE token_hash = $1
		FOR UPDATE
	`
	t := RefreshToken{
		TokenHash: tokenHash,
	}
	if err := p.pool.QueryRow(ctx, query, tokenHash).Scan(
		&t.Id, &t.UserId, &t.FamilyId, &t.ParentId,
		&t.RotatedAt, &t.RevokedAt, &t.ExpiresAt, &t.CreatedAt); err != nil {
		return RefreshToken{}, nil
	}
	return t, nil
}

func (p *Postgres) RevokeFamily(ctx context.Context, familyId uuid.UUID) (int64, error) {
	query := `
		UPDATE refresh_tokens SET revoked_at = now()
		WHERE family_id = $1 AND revoked_at IS NULL`
	result, err := p.exec(ctx, query, familyId)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

func (p *Postgres) RevokeFamilyOf(ctx context.Context, tokenHash []byte) error {
	query := `
		UPDATE refresh_tokens SET revoked_at = now()
		WHERE revoked_at IS NULL
  		AND family_id = (SELECT t.family_id FROM refresh_tokens t WHERE t.token_hash = $1)
	`
	if _, err := p.exec(ctx, query, tokenHash); err != nil {
		return err
	}
	return nil
}

func (p *Postgres) RotateRefreshToken(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE refresh_tokens SET rotated_at = now()
		WHERE id = $1`
	if _, err := p.exec(ctx, query, id); err != nil {
		return err
	}
	return nil
}

type txCtxKey struct{}

func (p *Postgres) WithTx(ctx context.Context, fn func(tctx context.Context) error) error {
	if _, ok := inTx(ctx); ok {
		if err := fn(ctx); err != nil {
			return fmt.Errorf("fn: %w", err)
		}
		return nil
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx)

	tctx := context.WithValue(ctx, txCtxKey{}, tx)
	if err := fn(tctx); err != nil {
		return fmt.Errorf("fn: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func inTx(ctx context.Context) (pgx.Tx, bool) {
	tx, ok := ctx.Value(txCtxKey{}).(pgx.Tx)
	return tx, ok
}

func (p *Postgres) exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	if tx, ok := inTx(ctx); ok {
		return tx.Exec(ctx, query, args...)
	}
	return p.pool.Exec(ctx, query)
}

func (p *Postgres) queryRow(ctx context.Context, query string, args ...any) pgx.Row {
	if tx, ok := inTx(ctx); ok {
		return tx.QueryRow(ctx, query, args...)
	}
	return p.pool.QueryRow(ctx, query)
}
