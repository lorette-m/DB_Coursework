package backend

import (
	"context"

	"golang.org/x/crypto/bcrypt"
)

type Auth struct{}

type LoginResult struct {
	Success bool   `json:"success"`
	Role    string `json:"role"`
	Error   string `json:"error,omitempty"` // Опционально, если захотите возвращать текст ошибки
}

func (a *Auth) Login(username, password string) LoginResult {
	var storedHash string
	var role string

	err := DB.QueryRow(context.Background(),
		"SELECT password_hash, role FROM users WHERE username=$1",
		username,
	).Scan(&storedHash, &role)

	if err != nil {
		// Пользователь не найден или ошибка БД
		return LoginResult{Success: false, Role: ""}
	}

	if bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password)) != nil {
		// Неверный пароль
		return LoginResult{Success: false, Role: ""}
	}

	return LoginResult{Success: true, Role: role}
}

// only for admin role
func (a *Auth) Register(username, password, role string) LoginResult {
	userService := UserService{}
	err := userService.CreateUser(username, password, role)
	if err != nil {
		return LoginResult{Success: false, Error: err.Error()}
	}
	return LoginResult{Success: true}
}
