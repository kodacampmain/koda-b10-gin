package service

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/kodacampmain/koda-b10-gin/internal/apierror"
	"github.com/kodacampmain/koda-b10-gin/internal/dto"
	"github.com/kodacampmain/koda-b10-gin/internal/repository"
	"github.com/kodacampmain/koda-b10-gin/pkg/a2id"
)

type AuthService struct {
	ar *repository.AuthRepo
}

func NewAuthService(ar *repository.AuthRepo) *AuthService {
	return &AuthService{ar: ar}
}

func (a *AuthService) CreateNewUser(ctx context.Context, body dto.Register) error {
	// validasi
	// cek duplikat
	user, err := a.ar.GetUser(ctx, body.Username)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if user.Username != "" {
		return apierror.ErrDuplicate
	}
	// register proses
	// hash
	hc := a2id.NewRecommendedHashConfig()
	hashStr := hc.GenHash(body.Password)
	cmd, err := a.ar.Register(ctx, body.Username, hashStr)
	if err != nil {
		log.Println(err.Error())
		return err
	}
	if cmd.RowsAffected() == 0 {
		return apierror.ErrFailedRegister
	}
	return nil
}
