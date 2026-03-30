package repository

import "github.com/jmoiron/sqlx"

// структура пользователя
type User struct {
	ID   int    `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
	Role string `db:"role" json:"role"`
}

// интерфейс репозитория
type UserRepo interface {
	GetAll() ([]User, error)
}

// структура с подключением к БД
type userRepo struct {
	db *sqlx.DB
}

func NewUserRepo(db *sqlx.DB) UserRepo {
	return &userRepo{db: db}
}

// получение всех пользователей
func (r *userRepo) GetAll() ([]User, error) {
	var users []User
	err := r.db.Select(&users, "SELECT id, name, role FROM users")
	return users, err
}