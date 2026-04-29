package pkg

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// SigninHandler проверяет пароль и выдает JWT-токен.
func SigninHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "метод не поддерживается"})
		return
	}

	pass := os.Getenv("TODO_PASSWORD")
	if strings.TrimSpace(pass) == "" {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "пароль не задан"})
		return
	}

	var req signinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ошибка чтения запроса"})
		return
	}
	if req.Password != pass {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "неверный пароль"})
		return
	}

	token, err := makeToken(pass)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "не удалось создать токен"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

// Auth — middleware для проверки cookie token.
// Если TODO_PASSWORD не задан, проверка пропускается.
func Auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if strings.TrimSpace(pass) == "" {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil || !checkToken(cookie.Value, pass) {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}
		next(w, r)
	})
}

// makeToken формирует токен на 8 часов.
func makeToken(password string) (string, error) {
	claims := jwt.MapClaims{
		"ph":  passwordHash(password),
		"exp": time.Now().Add(8 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(password))
}

// checkToken валидирует токен и проверяет контрольную сумму пароля.
func checkToken(tokenString, password string) bool {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid token method")
		}
		return []byte(password), nil
	})
	if err != nil || !token.Valid {
		return false
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false
	}
	hash, ok := claims["ph"].(string)
	if !ok {
		return false
	}
	return hash == passwordHash(password)
}

// passwordHash вычисляет sha256-хэш пароля.
func passwordHash(password string) string {
	sum := sha256.Sum256([]byte(password))
	return fmt.Sprintf("%x", sum)
}
