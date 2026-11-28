package repository

import (
	"database/sql"
	"errors"

	"github.com/go-sql-driver/mysql"
	"github.com/rajendra912/dapur-ibu-erp/internal/models"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserNotFound  = errors.New("username tidak ditemukan")
	ErrUsernameTaken = errors.New("username sudah dipakai")
)

// UserRepository adalah struct untuk menampung koneksi DB
type UserRepository struct {
	DB *sql.DB
}

// NewUserRepository membuat instance UserRepository baru.
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

// HashPassword: Mengubah teks asli menjadi password acak
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// CheckPasswordHash: Mencocokkan password yang diinput dengan yang ada di DB
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// CreateUser: Memasukkan user baru ke tabel MySQL
func (r *UserRepository) CreateUser(user *models.UserCredentials) error {
	// 1. Hash password-nya dulu sebelum masuk database
	hashedPassword, err := HashPassword(user.Password)
	if err != nil {
		return err
	}

	// 2. Eksekusi query INSERT
	query := `INSERT INTO users (username, password_hash, role) VALUES (?, ?, ?)`
	_, err = r.DB.Exec(query, user.Username, hashedPassword, user.Role)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrUsernameTaken
		}
		return err
	}

	return nil
}

// GetUserByUsername: Mencari user berdasarkan username (dipakai saat Login)
func (r *UserRepository) GetUserByUsername(username string) (*models.User, error) {
	query := `SELECT id, username, password_hash, role FROM users WHERE username = ?`

	row := r.DB.QueryRow(query, username)

	var user models.User
	err := row.Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Role)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

// ListUsers mengambil seluruh daftar user tanpa password_hash.
func (r *UserRepository) ListUsers() ([]models.User, error) {
	rows, err := r.DB.Query(`SELECT id, username, role FROM users ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Role); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}
