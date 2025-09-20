package auth

import (
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const TokenExpireTime = 8 * time.Hour // Время жизни токена

// GenerateToken генерирует JWT-токен на основе пароля
func GenerateToken(password string) (string, error) {
	// Хэшируем пароль
	hash := sha256.Sum256([]byte(password))
	claims := jwt.MapClaims{
		"hash": fmt.Sprintf("%x", hash),
		"exp":  time.Now().Add(TokenExpireTime).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(password))
}

// ValidateToken проверяет валидность JWT-токена
func ValidateToken(tokenString, password string) (bool, error) {
	// Хэшируем текущий пароль
	hash := sha256.Sum256([]byte(password))
	currentHash := fmt.Sprintf("%x", hash)

	// Парсим токен
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("invalid signing method")
		}
		return []byte(password), nil
	})

	if err != nil {
		return false, err
	}

	// Проверяем подпись и содержимое
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if hashStr, ok := claims["hash"].(string); ok && hashStr == currentHash {
			return true, nil
		}
	}
	return false, fmt.Errorf("invalid token")
}
