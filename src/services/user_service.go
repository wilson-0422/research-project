package services

import (
	"research-project/src/config"
	"research-project/src/models"

	"golang.org/x/crypto/bcrypt"
)

func CreateUser(username, password, role, name, email string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = config.DB.Exec(
		"INSERT INTO users (username, password, role, name, email) VALUES (?, ?, ?, ?, ?)",
		username, string(hashed), role, name, email,
	)
	return err
}

func GetUserByUsername(username string) (*models.User, error) {
	row := config.DB.QueryRow(
		"SELECT id, username, password, role, name, email, created_at FROM users WHERE username = ?",
		username,
	)
	var u models.User
	err := row.Scan(&u.ID, &u.Username, &u.Password, &u.Role, &u.Name, &u.Email, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func GetUserByID(id int64) (*models.User, error) {
	row := config.DB.QueryRow(
		"SELECT id, username, password, role, name, email, created_at FROM users WHERE id = ?",
		id,
	)
	var u models.User
	err := row.Scan(&u.ID, &u.Username, &u.Password, &u.Role, &u.Name, &u.Email, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func VerifyPassword(username, password string) (*models.User, error) {
	user, err := GetUserByUsername(username)
	if err != nil {
		return nil, err
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, err
	}
	return user, nil
}

func UserExists(username string) bool {
	var count int
	config.DB.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&count)
	return count > 0
}
