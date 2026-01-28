package auth

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func getSecret() ([]byte, error) {
	secret := os.Getenv("JWT_SECRET")

	if secret == "" {
		return nil, errors.New("JWT_SECRET not set")
	}

	return []byte(secret), nil
}

func GenerateToken(userID, orgID string) (string, error) {

	secret, err := getSecret()
	if err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"sub": userID,
		"org": orgID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(secret)
}

func VerifyToken(tokenStr string) (string, string, error) {

	secret, err := getSecret()
	if err != nil {
		return "", "", err
	}

	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return secret, nil
	})

	if err != nil || !token.Valid {
		return "", "", errors.New("invalid token")
	}

	claims := token.Claims.(jwt.MapClaims)

	userID, ok1 := claims["sub"].(string)
	orgID, ok2 := claims["org"].(string)

	if !ok1 || !ok2 {
		return "", "", errors.New("invalid claims")
	}

	return userID, orgID, nil
}
