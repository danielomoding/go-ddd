package repositories

import (
	"go-ddd/models"

	"github.com/jackc/pgx"
)

type UserRepository struct {
	db *pgx.Conn
}

func NewUserRepo(db *pgx.Conn) *UserRepository {

	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) RegisterUser(email, password string) (models.User, error) {
	r.db.Exec("INSERT INTO users (email, password) VALUES ($1,$2)")
	return models.User{}, nil
}
