package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwt_secret = []byte(os.Getenv("JWT_SECRET"))

func GenerateToken(userID string) (string, error) {
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"user_id": userID,
			"exp": time.Now().Add(
				time.Hour * 24,
			).Unix(),
		},
	)

	return token.SignedString(jwt_secret)
}
