package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/rajendra912/dapur-ibu-erp/internal/models"
	"github.com/rajendra912/dapur-ibu-erp/internal/repository"
)

const (
	defaultJWTSecret = "dapur-ibu-erp-dev-secret-key"
	tokenTTL         = 24 * time.Hour
)

var (
	ErrInvalidCredentials = errors.New("username atau password salah")
	ErrInvalidToken       = errors.New("token tidak valid atau sudah kedaluwarsa")
)

var validUserRoles = map[string]bool{
	"OWNER":     true,
	"ADMIN":     true,
	"KITCHEN":   true,
	"WAREHOUSE": true,
}

// AuthClaims merepresentasikan payload token Bearer JWT HS256.
type AuthClaims struct {
	UserID    int    `json:"sub"`
	Username  string `json:"username"`
	Role      string `json:"role"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}

// AuthService menangani registrasi user, autentikasi login, validasi token, dan daftar user.
type AuthService struct {
	repo *repository.UserRepository
}

// NewAuthService membuat instance AuthService baru.
func NewAuthService(repo *repository.UserRepository) *AuthService {
	return &AuthService{repo: repo}
}

func jwtSecret() []byte {
	if s := strings.TrimSpace(os.Getenv("JWT_SECRET")); s != "" {
		return []byte(s)
	}
	return []byte(defaultJWTSecret)
}

// GenerateToken membuat token JWT HS256 untuk user yang berhasil login.
func GenerateToken(user *models.User) (string, error) {
	if user == nil || user.Username == "" || user.Role == "" {
		return "", errors.New("data user tidak lengkap untuk pembuatan token")
	}

	now := time.Now()
	headerJSON, err := json.Marshal(map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	})
	if err != nil {
		return "", err
	}

	claims := AuthClaims{
		UserID:    user.ID,
		Username:  user.Username,
		Role:      user.Role,
		IssuedAt:  now.Unix(),
		ExpiresAt: now.Add(tokenTTL).Unix(),
	}
	payloadJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	headerB64 := base64.RawURLEncoding.EncodeToString(headerJSON)
	payloadB64 := base64.RawURLEncoding.EncodeToString(payloadJSON)
	signingInput := headerB64 + "." + payloadB64

	mac := hmac.New(sha256.New, jwtSecret())
	mac.Write([]byte(signingInput))
	sigB64 := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	return signingInput + "." + sigB64, nil
}

// ValidateToken memverifikasi tanda tangan dan masa berlaku token Bearer JWT.
func ValidateToken(token string) (*AuthClaims, error) {
	token = strings.TrimSpace(token)
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return nil, ErrInvalidToken
	}

	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, jwtSecret())
	mac.Write([]byte(signingInput))
	expectedSig := mac.Sum(nil)

	actualSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(actualSig, expectedSig) {
		return nil, ErrInvalidToken
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var hdr struct {
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(headerBytes, &hdr); err != nil || hdr.Alg != "HS256" {
		return nil, ErrInvalidToken
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var claims AuthClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, ErrInvalidToken
	}

	if claims.Username == "" || !validUserRoles[strings.ToUpper(claims.Role)] {
		return nil, ErrInvalidToken
	}
	if time.Now().Unix() >= claims.ExpiresAt {
		return nil, ErrInvalidToken
	}

	claims.Role = strings.ToUpper(claims.Role)
	return &claims, nil
}

// Register memvalidasi input, mengenkripsi password dengan bcrypt, dan menyimpan user baru.
func (s *AuthService) Register(req models.UserCredentials) (*models.User, error) {
	req.Username = strings.TrimSpace(req.Username)
	req.Role = strings.ToUpper(strings.TrimSpace(req.Role))

	if req.Username == "" || strings.TrimSpace(req.Password) == "" || req.Role == "" {
		return nil, ValidationError{Message: "username, password, dan role wajib diisi"}
	}
	if len(req.Username) > 100 {
		return nil, ValidationError{Message: "username maksimal 100 karakter"}
	}
	if !validUserRoles[req.Role] {
		return nil, ValidationError{Message: "role harus salah satu dari OWNER, ADMIN, KITCHEN, atau WAREHOUSE"}
	}

	if err := s.repo.CreateUser(&req); err != nil {
		return nil, err
	}

	user, err := s.repo.GetUserByUsername(req.Username)
	if err != nil {
		return &models.User{
			Username: req.Username,
			Role:     req.Role,
		}, nil
	}
	return user, nil
}

// Login memverifikasi kredensial user dan menerbitkan Bearer token.
func (s *AuthService) Login(req models.LoginRequest) (*models.LoginResponse, error) {
	username := strings.TrimSpace(req.Username)
	if username == "" || req.Password == "" {
		return nil, ValidationError{Message: "username dan password wajib diisi"}
	}

	user, err := s.repo.GetUserByUsername(username)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if !repository.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	token, err := GenerateToken(user)
	if err != nil {
		return nil, err
	}

	return &models.LoginResponse{
		Token:    token,
		Username: user.Username,
		Role:     user.Role,
	}, nil
}

// ValidateToken memverifikasi token Bearer dan mengembalikan klaim user.
func (s *AuthService) ValidateToken(token string) (*AuthClaims, error) {
	return ValidateToken(token)
}

// GetAllUsers mengambil daftar seluruh pengguna terdaftar (tanpa password hash).
func (s *AuthService) GetAllUsers() ([]models.User, error) {
	return s.repo.ListUsers()
}
