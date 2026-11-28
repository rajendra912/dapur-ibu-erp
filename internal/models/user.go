package models

// User mencerminkan tabel 'users' di database
type User struct {
	ID           int    `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"` // Tanda "-" artinya password tidak akan pernah dimunculkan saat data diubah ke JSON (demi keamanan)
	Role         string `json:"role"`
}

// UserCredentials untuk menerima data saat registrasi user baru
type UserCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// LoginRequest untuk menerima payload POST /api/auth/login
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse untuk respons sukses POST /api/auth/login
type LoginResponse struct {
	Token    string `json:"token"`
	Username string `json:"username"`
	Role     string `json:"role"`
}
