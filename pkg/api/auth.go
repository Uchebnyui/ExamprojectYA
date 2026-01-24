package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// структура для входа
type signinRequest struct {
	Password string `json:"password"`
}

// структура для ответа
type signinResponse struct {
	Token string `json:"token,omitempty"`
	Error string `json:"error,omitempty"`
}

// секрет для подписи JWT
var jwtSecret = []byte("Secret!")

// SigninHandler — обработчик авторизации
func SigninHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Метод не поддерживается"}`, http.StatusMethodNotAllowed)
		return
	}

	var req signinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Ошибка JSON"}`, http.StatusBadRequest)
		return
	}

	pass := os.Getenv("TODO_PASSWORD")
	if pass == "" {
		writeJson(w, signinResponse{Error: "Пароль не установлен на сервере"}, http.StatusUnauthorized)
		return
	}

	if req.Password != pass {
		writeJson(w, signinResponse{Error: "Неверный пароль"}, http.StatusUnauthorized)
		return
	}

	// создаём хэш пароля
	hash := sha256.Sum256([]byte(pass))
	hashStr := hex.EncodeToString(hash[:])

	// создаём JWT токен
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"hash": hashStr,
		"exp":  time.Now().Add(8 * time.Hour).Unix(),
	})
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		writeJson(w, signinResponse{Error: "Ошибка генерации токена"}, http.StatusInternalServerError)
		return
	}

	writeJson(w, signinResponse{Token: tokenString}, http.StatusOK)
}

// AuthMiddleware — проверка JWT-токена в cookie
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if pass == "" {
			// пароль не задан — аутентификация не требуется
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		tokenString := cookie.Value
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		// сравниваем текущий хэш пароля и тот, что в токене
		hash := sha256.Sum256([]byte(pass))
		currentHash := hex.EncodeToString(hash[:])

		if claims["hash"] != currentHash {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}
