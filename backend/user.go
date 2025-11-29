package backend

import (
	"context"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct{}

func (u *UserService) CreateUser(username, password, role string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = DB.Exec(context.Background(),
		"INSERT INTO users (username, password_hash, role) VALUES ($1, $2, $3)",
		username, string(hash), role,
	)
	if err != nil {
		fmt.Println("CreateUser error:", err)
	}
	return err
}

func (u *UserService) GetUsers() ([]User, error) {
	rows, err := DB.Query(context.Background(),
		"SELECT id, username, role FROM users ORDER BY id",
	)
	if err != nil {
		fmt.Println("GetUsers query error:", err)
		return nil, err
	}
	defer rows.Close()

	var result []User
	for rows.Next() {
		var it User
		if err := rows.Scan(&it.ID, &it.Username, &it.Role); err != nil {
			fmt.Println("GetUsers scan error:", err)
			return nil, err
		}
		result = append(result, it)
	}

	return result, nil
}

func (u *UserService) DeleteUser(id int) error {
	_, err := DB.Exec(context.Background(), "DELETE FROM users WHERE id=$1", id)
	if err != nil {
		fmt.Println("DeleteUser error:", err)
	}
	return err
}
