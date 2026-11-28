package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rajendra912/dapur-ibu-erp/internal/models"
	"github.com/rajendra912/dapur-ibu-erp/internal/service"
)

func TestRequireRoles(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := GetAuthClaims(r.Context())
		if !ok || claims.Username == "" {
			t.Fatal("claims harus tersedia di context")
		}
		w.WriteHeader(http.StatusOK)
	})

	protected := RequireRoles("OWNER", "WAREHOUSE")(okHandler)

	// 1. Tanpa header Authorization -> 401
	req := httptest.NewRequest(http.MethodGet, "/api/mrp/shopping-lists", nil)
	rec := httptest.NewRecorder()
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("tanpa token seharusnya 401, dapat %d", rec.Code)
	}

	// 2. Token tidak valid -> 401
	req = httptest.NewRequest(http.MethodGet, "/api/mrp/shopping-lists", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.here")
	rec = httptest.NewRecorder()
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("token invalid seharusnya 401, dapat %d", rec.Code)
	}

	// 3. Role tidak diizinkan -> 403 dengan pesan tepat
	kitchenToken, err := service.GenerateToken(&models.User{ID: 2, Username: "koki1", Role: "KITCHEN"})
	if err != nil {
		t.Fatalf("GenerateToken gagal: %v", err)
	}
	req = httptest.NewRequest(http.MethodGet, "/api/mrp/shopping-lists", nil)
	req.Header.Set("Authorization", "Bearer "+kitchenToken)
	rec = httptest.NewRecorder()
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("role KITCHEN seharusnya 403, dapat %d", rec.Code)
	}
	var errBody map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil {
		t.Fatalf("gagal decode JSON 403: %v", err)
	}
	if errBody["error"] != "Akses ditolak untuk role Anda" {
		t.Fatalf("pesan error 403 tidak sesuai: %q", errBody["error"])
	}

	// 4. Role diizinkan -> 200
	warehouseToken, err := service.GenerateToken(&models.User{ID: 3, Username: "gudang1", Role: "WAREHOUSE"})
	if err != nil {
		t.Fatalf("GenerateToken gagal: %v", err)
	}
	req = httptest.NewRequest(http.MethodGet, "/api/mrp/shopping-lists", nil)
	req.Header.Set("Authorization", "Bearer "+warehouseToken)
	rec = httptest.NewRecorder()
	protected.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("role WAREHOUSE seharusnya 200, dapat %d", rec.Code)
	}
}
