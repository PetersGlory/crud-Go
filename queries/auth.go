package auth

import (
	"database/sql"
	"time"
)

// User represents a user in the database
type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  string    `json:"password,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateUser inserts a new user into the database
func CreateUser(db *sql.DB, username, email, hashedPassword string) (*User, error) {
	user := &User{}
	query := `INSERT INTO users (username, email, password) VALUES ($1, $2, $3) RETURNING id, created_at`
	
	err := db.QueryRow(query, username, email, hashedPassword).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	
	user.Username = username
	user.Email = email
	
	return user, nil
}

// GetUserByUsername retrieves a user by their username
func GetUserByUsername(db *sql.DB, username string) (*User, error) {
	user := &User{}
	query := `SELECT id, username, email, password FROM users WHERE username = $1`
	
	err := db.QueryRow(query, username).Scan(&user.ID, &user.Username, &user.Email, &user.Password)
	if err != nil {
		return nil, err
	}
	
	return user, nil
}

// GetUserByID retrieves a user by their ID
func GetUserByID(db *sql.DB, id string) (*User, error) {
	user := &User{}
	query := `SELECT id, username, email, created_at FROM users WHERE id = $1`
	
	err := db.QueryRow(query, id).Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	
	return user, nil
}

// GetAllUsers retrieves all users from the database
func GetAllUsers(db *sql.DB) ([]User, error) {
	query := `SELECT id, username, email, created_at FROM users ORDER BY created_at DESC`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	users := []User{}
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt); err != nil {
			continue
		}
		users = append(users, user)
	}
	
	return users, nil
}

// UpdateUserEmail updates a user's email address
func UpdateUserEmail(db *sql.DB, id, email string) (*User, error) {
	user := &User{}
	query := `UPDATE users SET email = $1 WHERE id = $2 RETURNING id, username, email, created_at`
	
	err := db.QueryRow(query, email, id).Scan(&user.ID, &user.Username, &user.Email, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	
	return user, nil
}

// DeleteUser deletes a user from the database
func DeleteUser(db *sql.DB, id string) (bool, error) {
	query := `DELETE FROM users WHERE id = $1`
	result, err := db.Exec(query, id)
	if err != nil {
		return false, err
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	
	return rowsAffected > 0, nil
}