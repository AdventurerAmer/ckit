package store

import (
	"context"

	"github.com/google/uuid"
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
		INSERT INTO users(email, passwordHash)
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
		SELECT email, passwordHash, created_at FROM users
		WHERE id = $1
	`
	u := User{Id: id}
	if err := p.pool.QueryRow(ctx, query, id).Scan(&u.Email, &u.PasswordHash, &u.CreatedAt); err != nil {
		return User{}, err
	}

	return u, nil
}

func (p *Postgres) GetUserByEmail(ctx context.Context, email string) (User, error) {
	query := `
		SELECT id, passwordHash, created_at FROM users
		WHERE email = $1
	`
	u := User{
		Email: email,
	}
	if err := p.pool.QueryRow(ctx, query, email).Scan(&u.Id, &u.PasswordHash, &u.CreatedAt); err != nil {
		return User{}, err
	}

	return u, nil
}
