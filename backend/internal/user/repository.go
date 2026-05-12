package user

import (
	"fractionalERP/backend/internal/database"

	"github.com/google/uuid"
)

type repository struct {
	db *database.DB
}

type IRepository interface {
	Create(user *User) error
	GetByID(id uuid.UUID) (*User, error)
	GetAll() ([]User, error)
	GetByEmail(email string) (*User, error)
	Update(id uuid.UUID, user *User) error
	Delete(id uuid.UUID) error
}

func NewRepository(db *database.DB) IRepository {
	return &repository{db: db}
}

func (r *repository) Create(user *User) error {
	query := `INSERT INTO users (id, name, email, password, active) VALUES ($1, $2, $3, $4, $5)`
	_, err := r.db.Exec(query, user.ID, user.Name, user.Email, user.Password, user.Active)
	return err
}

func (r *repository) GetByID(id uuid.UUID) (*User, error) {
	query := `SELECT * FROM users WHERE id = $1`
	row := r.db.QueryRow(query, id)
	user := &User{}
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.Active)
	return user, err
}

func (r *repository) GetAll() ([]User, error) {
	query := `SELECT * FROM users WHERE active = true ORDER BY name ASC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		user := &User{}
		err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.Active)
		if err != nil {
			return nil, err
		}
		users = append(users, *user)
	}
	return users, nil
}

func (r *repository) GetByEmail(email string) (*User, error) {
	query := `SELECT * FROM users WHERE email = $1`
	row := r.db.QueryRow(query, email)
	user := &User{}
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.Active)
	return user, err
}

func (r *repository) Update(id uuid.UUID, user *User) error {
	query := `UPDATE users SET name = $2, email = $3, password = $4, active = $5 WHERE id = $1`
	_, err := r.db.Exec(query, id, user.Name, user.Email, user.Password, user.Active)
	return err
}

func (r *repository) Delete(id uuid.UUID) error {
	query := `UPDATE users SET active = false WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}
