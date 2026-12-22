package token

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrJWTSecretNotFound = errors.New("no secret found")
)

// buat claim struct
type Claims struct {
	jwt.RegisteredClaims
	UserId string `json:"user_id"`
	Role   string `json:"role"`
}

func NewClaims(id string, role string) Claims {
	return Claims{
		UserId:    id,
		Role:      role,
		Issuer:    os.Getenv("JWT_ISSUER"),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * 10)),
	}
}

func (c *Claims) GenJWT() (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "", ErrJWTSecretNotFound
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	return token.SignedString([]byte(secret))
}

func (c *Claims) Decode(token string) error {
	// decode + verif key
	t, err := jwt.ParseWithClaims(token, c, func(t *jwt.Token) (any, error) {
		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			return "", ErrJWTSecretNotFound
		}
		return []byte(secret), nil
	})
	if err != nil {
		return err
	}
	// cek expiration
	if !t.Valid {
		return jwt.ErrTokenExpired
	}
	// cek issuer
	iss, err := t.Claims.GetIssuer()
	if err != nil {
		return err
	}
	if iss != os.Getenv("JWT_ISSUER") {
		return jwt.ErrTokenInvalidIssuer
	}
	return nil
}
