package authentication

import (
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/sepehr/mediahub/config"
)

type Token struct{
	config config.Token
}

func New(config config.Token) Token {
	return Token{
		config: config,
	}
}

type Claims struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims
}

func (t Token) GenerateJWT(userID int64) (string, error) {
	expirationTime := time.Now().Add(t.config.ExpireTime)


	claims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(t.config.SecretKey))
}

func (t Token) ValidateJWT(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(t.config.SecretKey), nil
	})

	if err != nil || !token.Valid {
		return nil, err
	}

	return claims, nil
}
