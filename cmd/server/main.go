package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/rajendra912/dapur-ibu-erp/config"
	"github.com/rajendra912/dapur-ibu-erp/internal/handler"
	"github.com/rajendra912/dapur-ibu-erp/internal/middleware"
	"github.com/rajendra912/dapur-ibu-erp/internal/repository"
	"github.com/rajendra912/dapur-ibu-erp/internal/service"
	"github.com/rajendra912/dapur-ibu-erp/internal/worker"

	"github.com/gorilla/mux"
)

func main() {
	// 1. Inisialisasi koneksi Database
	config.ConnectDB()

	// 2. Inisialisasi Router
	r := mux.NewRouter()

	// 3. Buat rute uji coba (Health Check)
	r.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "🚀 Server ERP Katering Dapur Ibu API berjalan lancar!")
	}).Methods("GET")

	// 4. Modul Auth & RBAC (Rajen)
	authSvc := service.NewAuthService(repository.NewUserRepository(config.DB))
	handler.NewAuthHandler(authSvc).RegisterRoutes(r, middleware.RequireRoles)

	rbac := func(fn http.HandlerFunc, roles ...string) http.Handler {
		return middleware.RequireRoles(roles...)(fn)
	}

	// 5. Modul Warehouse & Master Data (Dzaki)
	r.Handle("/api/units", rbac(handler.GetUnits, "OWNER", "WAREHOUSE")).Methods("GET")
	r.Handle("/api/units", rbac(handler.CreateUnit, "WAREHOUSE")).Methods("POST")
	r.Handle("/api/items", rbac(handler.GetItems, "OWNER", "WAREHOUSE")).Methods("GET")
	r.Handle("/api/items", rbac(handler.CreateItem, "WAREHOUSE")).Methods("POST")
	r.Handle("/api/items/{id}", rbac(handler.UpdateItem, "WAREHOUSE")).Methods("PUT")
	r.Handle("/api/items/{id}", rbac(handler.DeleteItem, "WAREHOUSE")).Methods("DELETE")
	r.Handle("/api/inventory/movements", rbac(handler.RecordMovement, "WAREHOUSE")).Methods("POST")

	// 6. Modul MRP & Pembelian (Leo)
	mrpSvc := service.NewMRPService(repository.NewMRPRepo(config.DB))
	purSvc := service.NewPurchaseService(repository.NewPurchaseRepo(config.DB))
	handler.NewMRPHandler(mrpSvc, purSvc).RegisterRoutes(r, middleware.RequireRoles)

	// 7. Modul Order Management & Automasi Cutoff H-2 (Fiko)
	cutoffGuard := middleware.GuardOrderEditable(config.DB)
	r.Handle("/api/orders", rbac(handler.ListOrders, "ADMIN", "OWNER")).Methods("GET")
	r.Handle("/api/orders", rbac(handler.CreateOrder, "ADMIN")).Methods("POST")
	r.Handle("/api/orders/summary", rbac(handler.GetOrderSummary, "ADMIN", "OWNER", "KITCHEN", "WAREHOUSE")).Methods("GET")
	r.Handle("/api/orders/{id}", rbac(handler.GetOrder, "ADMIN", "OWNER")).Methods("GET")
	r.Handle("/api/orders/{id}", middleware.RequireRoles("ADMIN")(cutoffGuard(http.HandlerFunc(handler.UpdateOrder)))).Methods("PUT", "PATCH")
	r.Handle("/api/orders/{id}", middleware.RequireRoles("ADMIN")(cutoffGuard(http.HandlerFunc(handler.DeleteOrder)))).Methods("DELETE")
	r.Handle("/api/cron/cutoff", rbac(handler.RunCutoff, "ADMIN", "OWNER")).Methods("POST")
	go worker.StartCutoffWorker(config.DB)

	// 8. Modul Recipe & Kitchen Engine (Syarif)
	recipeSvc := service.NewRecipeService(repository.NewRecipeRepo(config.DB))
	handler.NewRecipeHandler(recipeSvc).RegisterRoutes(r, middleware.RequireRoles)

	// 9. Static Frontend Assets & Templates (Rajen)
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static"))))
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./web/templates")))

	// 10. Nyalakan Server
	port := ":8080"
	log.Printf("Server siap menerima pesanan di http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, r))
}