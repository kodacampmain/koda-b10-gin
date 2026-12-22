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
	"github.com/kodacampmain/koda-b10-gin/pkg/token"
)

type AuthService struct {
	ar *repository.AuthRepo
}

func NewAuthService(ar *repository.AuthRepo) *AuthService {
	return &AuthService{ar: ar}
}

func (a *AuthService) CreateNewUser(ctx context.Context, body dto.Auth) error {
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

func (a *AuthService) UserLogin(ctx context.Context, body dto.Auth) (jwt string, err error) {
	// validasi body
	// ambil user
	user, err := a.ar.GetUser(ctx, body.Username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", apierror.ErrWrongUsernameOrPassword
		}
		return "", apierror.ErrInternalServerError
	}
	var hc a2id.HashConfig
	if err := hc.ComparePwd(user.Password, body.Password); err != nil {
		return "", err
	}
	// tidak error, berarti betul pass
	// buat token
	claims := token.NewClaims(user.Id, user.Role)
	jwt, err = claims.GenJWT()
	if err != nil {
		if errors.Is(err, token.ErrJWTSecretNotFound) {
			return "", err
		}
		return "", apierror.ErrInternalServerError
	}
	// sudah dapat jwt
	return jwt, nil
}
