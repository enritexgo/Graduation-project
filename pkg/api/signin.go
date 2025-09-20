package api

import (
	"Graduation-project/pkg/auth"
	"encoding/json"
	"net/http"
	"os"
)

type SigninRequest struct {
	Password string `json:"password"`
}

type SigninResponse struct {
	Token string `json:"token"`
}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	var req SigninRequest

	// Десериализация JSON
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	// Получение пароля из переменной окружения
	password := os.Getenv("TODO_PASSWORD")

	// Сравнение введённого пароля
	if req.Password != password {
		http.Error(w, "invalid password", http.StatusUnauthorized)
		return
	}

	// Генерация токена
	token, err := auth.GenerateToken(password)
	if err != nil {
		http.Error(w, "invalid generating token", http.StatusInternalServerError)
		return
	}

	// Установка куки
	http.SetCookie(w, &http.Cookie{
		Name:   "token",
		Value:  token,
		MaxAge: int(auth.TokenExpireTime.Seconds()),
		Path:   "/",
	})

	// Ответ с токеном
	writeJson(w, SigninResponse{Token: token})
}

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Проверяем, установлен ли пароль
		password := os.Getenv("TODO_PASSWORD")
		if password == "" {
			next(w, r)
			return
		}

		// Получаем куки
		cookie, err := r.Cookie("token")
		if err != nil {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		// Проверяем валидность токена
		valid, err := auth.ValidateToken(cookie.Value, password)
		if err != nil || !valid {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}
