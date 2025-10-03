package repository

import (
	"database/sql"
	"myapp/internal/models"
	"fmt"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}


func (r *UserRepository) GetById(id int) (models.User, error) {
	var user models.User
	err := r.db.QueryRow(
		"SELECT id, username, hashed_password FROM users WHERE id=$1", id).
		Scan(&user.Id, &user.Username, &user.HashedPassword)
	return  user, err
}

func (r *UserRepository) GetbyName(username string) (models.User, error) {
	var user models.User
	err := r.db.QueryRow(
		"SELECT id, username, hashed_password FROM users WHERE username=$1", username).
		Scan(&user.Id, &user.Username, &user.HashedPassword)
	return  user, err
}


func (r *UserRepository) GetAll() ([]models.User, error) {
	rows, err := r.db.Query("SELECT id, username, hashed_password FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.Id, &u.Username, &u.HashedPassword); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	
	if err := rows.Err(); err != nil {
		return  nil, err
	}
	return users, nil
}

func (r *UserRepository) Create(user models.UserCreate) (int, error) {
	var id int
	err := r.db.QueryRow(
		"INSERT INTO users (username, hashed_password) VALUES ($1, $2) RETURNING id", user.Username, user.Password).
		Scan(&id)
	return id, err
}

func (r *UserRepository) Update(id int, updates models.UserUpdate) error {
    query := "UPDATE users SET "
    args := []interface{}{}
    i := 1

    if updates.Username != nil {
        query += fmt.Sprintf("username=$%d,", i)
        args = append(args, *updates.Username)
        i++
    }

    if updates.Password != nil {
        query += fmt.Sprintf("hashed_password=$%d,", i)
        args = append(args, *updates.Password)
        i++
    }

    query = query[:len(query)-1]
    query += fmt.Sprintf(" WHERE id=$%d", i)
    args = append(args, id)

    _, err := r.db.Exec(query, args...)
    return err	
}

func (r *UserRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id=$1", id)
	return err
}



