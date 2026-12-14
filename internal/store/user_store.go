// Package store holds the data access code. Each store talks to MySQL
// and exposes simple methods that the handlers call.
package store

import (
	"database/sql"
	"errors"

	mysqlDriver "github.com/go-sql-driver/mysql"

	"secure-task-management-system/internal/models"
)

// ErrEmailTaken is returned when someone tries to register an email that already exists.
var ErrEmailTaken = errors.New("email already registered")

// mysqlDuplicateEntry is the MySQL error number for a unique-key violation.
const mysqlDuplicateEntry = 1062

// UserStore reads and writes users in the database.
type UserStore struct {
	db *sql.DB
}

// NewUserStore creates a UserStore that uses the given database connection.
func NewUserStore(db *sql.DB) *UserStore {
	return &UserStore{db: db}
}

// Create inserts a new user and sets its ID. It returns ErrEmailTaken for a duplicate email.
func (s *UserStore) Create(u *models.User) error {
	result, err := s.db.Exec(
		"INSERT INTO users (name, email, password_hash, role, created_at) VALUES (?, ?, ?, ?, ?)",
		u.Name, u.Email, u.PasswordHash, u.Role, u.CreatedAt,
	)
	if err != nil {
		// The database enforces unique emails; translate its error into our own.
		var mysqlErr *mysqlDriver.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntry {
			return ErrEmailTaken
		}
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	u.ID = id
	return nil
}

// FindByEmail returns the user with this email. The bool is false if no user was found.
func (s *UserStore) FindByEmail(email string) (*models.User, bool, error) {
	return s.findOne("WHERE email = ?", email)
}

// FindByID returns the user with this ID. The bool is false if no user was found.
func (s *UserStore) FindByID(id int64) (*models.User, bool, error) {
	return s.findOne("WHERE id = ?", id)
}

// findOne runs a single-user query. The where clause is a fixed string and the value is passed as a parameter.
func (s *UserStore) findOne(where string, arg interface{}) (*models.User, bool, error) {
	u := &models.User{}
	err := s.db.QueryRow(
		"SELECT id, name, email, password_hash, role, created_at FROM users "+where, arg,
	).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil // not found is not an error
	}
	if err != nil {
		return nil, false, err
	}
	return u, true, nil
}

// List returns every registered user (used by the admin-only user list).
func (s *UserStore) List() ([]models.User, error) {
	rows, err := s.db.Query("SELECT id, name, email, password_hash, role, created_at FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}
