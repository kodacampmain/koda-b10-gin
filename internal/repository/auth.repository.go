package repository

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kodacampmain/koda-b10-gin/internal/model"
)

type AuthRepo struct {
	pool *pgxpool.Pool
}

func NewAuthRepo(pool *pgxpool.Pool) *AuthRepo {
	return &AuthRepo{pool: pool}
}

func (a *AuthRepo) Register(ctx context.Context, username string, hashedPwd string) (pgconn.CommandTag, error) {
	sql := "INSERT INTO users (username, password) VALUES ($1,$2)"
	args := []any{username, hashedPwd}
	return a.pool.Exec(ctx, sql, args...)
}

func (a *AuthRepo) GetUser(ctx context.Context, username string) (model.User, error) {
	sql := "SELECT id, username, password, role FROM users WHERE username=$1"
	args := []any{username}
	var user model.User
	if err := a.pool.QueryRow(ctx, sql, args...).Scan(&user.Id, &user.Username, &user.Password, &user.Role); err != nil {
		log.Println(err.Error())
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, err
		}
		return model.User{}, errors.New("internal server error")
	}
	return user, nil
}
