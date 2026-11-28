package service

import (
	"errors"
	"strings"
	"testing"

	"github.com/rajendra912/dapur-ibu-erp/internal/models"
	"github.com/rajendra912/dapur-ibu-erp/internal/repository"
)

func TestGenerateAndValidateToken(t *testing.T) {
	user := &models.User{
		ID:       7,
		Username: "rajen_owner",
		Role:     "OWNER",
	}

	token, err := GenerateToken(user)
	if err != nil {
		t.Fatalf("GenerateToken gagal: %v", err)
	}

	claims, err := ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken gagal: %v", err)
	}
	if claims.UserID != 7 || claims.Username != "rajen_owner" || claims.Role != "OWNER" {
		t.Fatalf("claims tidak sesuai: %+v", claims)
	}

	// Token yang dimodifikasi harus ditolak
	parts := strings.Split(token, ".")
	tampered := parts[0] + "." + parts[1] + ".invalidsig"
	if _, err := ValidateToken(tampered); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("token palsu seharusnya ditolak dengan ErrInvalidToken, dapat %v", err)
	}
}

func TestAuthServiceRegisterValidation(t *testing.T) {
	svc := NewAuthService(repository.NewUserRepository(nil))

	if _, err := svc.Register(models.UserCredentials{}); err == nil {
		t.Fatal("register kosong seharusnya error")
	}
	if _, err := svc.Register(models.UserCredentials{
		Username: "budi",
		Password: "secret",
		Role:     "SUPERADMIN",
	}); err == nil {
		t.Fatal("role tidak valid seharusnya error")
	}
}
