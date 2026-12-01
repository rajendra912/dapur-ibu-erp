# Peta Kode & Panduan Belajar Ujian Coding — `dapur-ibu-erp`

Dokumen ini memetakan kepemilikan kode aktual di repositori **`dapur-ibu-erp`** (hasil pemindaian langsung pada `cmd/`, `config/`, `internal/`, `migrations/`, dan `web/`) untuk membantu 5 anggota tim (**Rajen, Dzaki, Syarif, Fiko, Leo**) mempersiapkan diri menghadapi ujian coding / tanya-jawab baris demi baris bersama dosen penguji.

---

## 1. Gambaran Arsitektur Global

`dapur-ibu-erp` menggunakan arsitektur **Layered Monolith (Go + `gorilla/mux` + MySQL 8)** yang sekaligus menyajikan **Static Frontend (HTML5 + Bootstrap 5.3 + Vanilla JS)** dari satu binary server (`http://localhost:8080`):

```text
Browser (web/templates/*.html + web/static/js/api.js + style.css)
   │  fetch() + Header "Authorization: Bearer <JWT>"
   ▼
Router & Middleware (cmd/server/main.go -> internal/middleware/)
   │  RequireRoles(...) [+ GuardOrderEditable(...) untuk edit/hapus Order]
   ▼
Handler (internal/handler/)       -> Parse JSON/URL param, validasi input awal, mapping HTTP status
   ▼
Service (internal/service/)       -> Aturan bisnis, transaksi, rekursi BOM/HPP, Moving Avg, Cutoff
   ▼
Repository (internal/repository/) -> Query SQL (prepared/parameterized), SELECT ... FOR UPDATE
   ▼
MySQL (dapur_ibu_db — 12 tabel di migrations/001_init_12_tables.sql)
```

### Peta Kepemilikan Modul & 12 Tabel MySQL

| Anggota | Fokus Modul | Halaman Frontend | Tabel MySQL Utama | Titik Integrasi Lintas Modul |
| :--- | :--- | :--- | :--- | :--- |
| **Rajen** | Core Server, DB, Auth JWT, RBAC & Pondasi UI | `login.html`, `register.html`, `index.html`, `users.html`, `api.js`, `style.css` | `users` (plus skema 12 tabel di `001_init_12_tables.sql`) | Merakit semua route & RBAC di `cmd/server/main.go`; menyediakan `apiFetch`/`renderLayout` untuk semua halaman. |
| **Dzaki** | Master Unit & Item, Mutasi Stok & Moving Average | `inventory.html` | `units`, `items`, `stock_movements`, `material_price_logs` | `service.RecordMovement(tx, ...)` dipakai ulang langsung oleh `PurchaseService.Create` milik Leo. |
| **Syarif** | Recipe Builder, Multi-Level BOM & Standar HPP | `recipes.html` | `recipes`, `recipe_bom_items` (baca `items`, `units`) | Resep & `std_hpp` menjadi sumber data BOM untuk MRP (Leo) dan HPP snapshot Order (Fiko). |
| **Fiko** | Order Management, Proteksi Cutoff H-2 & Cron Worker | `orders.html` | `orders`, `order_items` (baca `items`, `recipes`, `recipe_bom_items`) | Order berstatus `LOCKED` menjadi input demand utama bagi `MRPService.Explode` milik Leo; `orders.html` memuat daftar menu dari `GET /api/recipes` (Syarif). |
| **Leo** | MRP Exploding BOM, Production Run, Shopping List & Pembelian | `mrp.html` | `production_runs`, `shopping_lists`, `purchases` (tulis stok via Dzaki) | Membaca `orders` (`LOCKED`) & `recipes`/`recipe_bom_items`; saat simpan pembelian memanggil `service.RecordMovement` (Dzaki). |

---

## 2. Rajen — Core Server, Auth JWT, RBAC & Pondasi Frontend

### A. Peta Alur End-to-End

| Fitur / Alur | Frontend (`web/`) | Endpoint API & RBAC | Handler | Service | Repository | Tabel MySQL |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Health Check | `index.html` (`loadDashboard`) | `GET /api/health` (Publik) | Inline closure di `cmd/server/main.go` | — | — | — |
| Registrasi User | `register.html` -> `apiFetch("/api/auth/register")` | `POST /api/auth/register` & `POST /api/register` (Publik) | `AuthHandler.Register` | `AuthService.Register` | `UserRepository.CreateUser` + `HashPassword` | `users` |
| Login & Terbit JWT | `login.html` -> `apiFetch("/api/auth/login")` + `setAuthSession()` | `POST /api/auth/login` (Publik) | `AuthHandler.Login` | `AuthService.Login` + `GenerateToken` | `UserRepository.GetUserByUsername` + `CheckPasswordHash` | `users` |
| Proteksi RBAC Global | `api.js` (`apiFetch` sisipkan header Bearer, `requireAuth`, `renderLayout`) | Semua rute `/api/...` terproteksi | `middleware.RequireRoles` (+ closure `rbac` di `main.go`) | `ValidateToken` | — (stateless JWT) | — |
| Daftar Pengguna | `users.html` (`loadUsers`) | `GET /api/users` (`OWNER`, `ADMIN`) | `AuthHandler.GetUsers` | `AuthService.GetAllUsers` | `UserRepository.ListUsers` | `users` |
| Static UI Server | Seluruh `web/templates/*.html` & `web/static/*` | `GET /static/*`, `GET /*` (paling bawah di `main.go`) | `http.FileServer` | — | — | — |

### B. Daftar File & Fungsi Wajib Dikuasai

- **Entrypoint, Konfigurasi & Skema Database**
  - `cmd/server/main.go`: `main()` (wiring dependency, closure `rbac`, urutan registrasi route `/api/...` sebelum `/static/` dan `/`, spawn goroutine `worker.StartCutoffWorker`).
  - `config/database.go`: `ConnectDB()` (DSN MySQL `?parseTime=true&loc=Local`, `sql.Open`, `DB.Ping()`).
  - `migrations/001_init_12_tables.sql`: seluruh 12 tabel, tipe `ENUM`, `UNIQUE`, `DECIMAL`, dan `FOREIGN KEY`.
- **Auth, RBAC & User Management (Backend)**
  - `internal/models/user.go`: struct `User` (`PasswordHash` bertag `json:"-"`), `UserCredentials`, `LoginRequest`, `LoginResponse`.
  - `internal/repository/user_repo.go`: `NewUserRepository`, `HashPassword`, `CheckPasswordHash`, `CreateUser`, `GetUserByUsername`, `ListUsers`.
  - `internal/service/auth_service.go`: `NewAuthService`, `jwtSecret`, `GenerateToken`, `ValidateToken`, `Register`, `Login`, `GetAllUsers`.
  - `internal/middleware/auth_middleware.go`: `authMiddlewareErr`, `GetAuthClaims`, `RequireRoles`.
  - `internal/handler/auth_master_handler.go`: `NewAuthHandler`, `RegisterRoutes`, `authJSON`, `authErr`, `authServiceErr`, `Register`, `Login`, `GetUsers`.
  - `internal/handler/user_handler.go`: *(file starter legacy — **tidak** didaftarkan di `main.go`; pahami bahwa rute aktif memakai `auth_master_handler.go`)*.
  - Unit Test: `internal/service/auth_service_test.go` (`TestGenerateAndValidateToken`, `TestAuthServiceRegisterValidation`), `internal/middleware/auth_middleware_test.go` (`TestRequireRoles`).
- **Pondasi Frontend & Halaman Core**
  - `web/static/js/api.js`: `getToken`, `getCurrentUser`, `setAuthSession`, `clearAuthSession`, `logout`, `escapeHtml`, `formatRupiah`, `formatNumber`, `statusPillHtml`, `roleVariant`, `showAlert`, `apiFetch`, `requireAuth`, `renderLayout`.
  - `web/static/css/style.css`: design token `:root`, layout `.app-shell` / `.app-sidebar` (sticky desktop + offcanvas mobile), `.stat-card`, `.card-erp`, `.status-pill`.
  - `web/templates/login.html`, `web/templates/register.html`, `web/templates/index.html` (`loadDashboard`), `web/templates/users.html` (`loadUsers`), `web/templates/_template_modul.html`.

### C. 5 Pertanyaan Kritis Dosen Penguji & Poin Jawaban

1. **Di `cmd/server/main.go`, kenapa `r.PathPrefix("/static/")` dan `r.PathPrefix("/")` wajib diletakkan di baris paling bawah setelah semua rute `/api/...`?**
   - **Poin Jawaban:** `gorilla/mux` mencocokkan route secara berurutan sesuai urutan registrasi (*first-match*). `PathPrefix("/")` cocok dengan **semua** path termasuk `/api/...`. Jika diletakkan di atas, semua request API akan ditelan oleh `http.FileServer` (mencari file fisik di `./web/templates/api/...`) dan mengembalikan `404 Not Found`. Begitu juga `/static/` harus sebelum `/` agar file CSS/JS dilayani dari `./web/static`, bukan `./web/templates`.
2. **Kenapa implementasi JWT di `internal/service/auth_service.go` tidak memakai library eksternal, dan bagaimana `ValidateToken` mencegah pemalsuan token?**
   - **Poin Jawaban:** Token dibuat dengan Go standard library (`crypto/hmac`, `crypto/sha256`, `encoding/base64` `RawURLEncoding`) berformat standar 3 segmen `header.payload.signature` (`HS256`, masa berlaku `tokenTTL = 24 * time.Hour`). Di `ValidateToken`, sistem memverifikasi: (a) format tepat 3 bagian, (b) signature dihitung ulang dan dibandingkan memakai `hmac.Equal` (*constant-time comparison* untuk mencegah *timing attack*), (c) header `alg == "HS256"` (mencegah serangan `alg: none`), (d) role terdaftar di `validUserRoles`, dan (e) `time.Now().Unix() >= claims.ExpiresAt` untuk menolak token kedaluwarsa.
3. **Bagaimana mekanisme penyimpanan password di `user_repo.go`, dan kenapa saat `Login` gagal (user tidak ditemukan vs password salah) pesan error-nya sengaja dibuat sama?**
   - **Poin Jawaban:** `HashPassword` memakai `bcrypt.GenerateFromPassword([]byte(password), 14)` (cost 14, otomatis menghasilkan salt acak), dan `CheckPasswordHash` memakai `bcrypt.CompareHashAndPassword`. Pada `AuthService.Login`, baik `ErrUserNotFound` maupun password tidak cocok sama-sama dikembalikan sebagai `ErrInvalidCredentials` (`401` *"Username atau password salah"*) agar penyerang tidak bisa melakukan *username enumeration* (menebak akun mana yang terdaftar). Selain itu `User.PasswordHash` diberi tag `json:"-"` dan `ListUsers()` hanya melakukan `SELECT id, username, role` agar hash password tidak pernah bocor ke JSON API.
4. **Bagaimana `middleware.RequireRoles` bekerja sama dengan handler modul lain (`AuthHandler`, `MRPHandler`, `RecipeHandler`) sekaligus dengan `main.go`?**
   - **Poin Jawaban:** Signature `RequireRoles(roles ...string) func(http.Handler) http.Handler` sengaja cocok persis dengan tipe `handler.Guard`, sehingga dapat disuntikkan langsung ke `RegisterRoutes(r, middleware.RequireRoles)` (dependency injection) maupun dibungkus oleh helper closure `rbac` di `main.go`. Di dalamnya, middleware mem-parsing header `Authorization: Bearer <token>` secara *case-insensitive*, mengembalikan `401` jika token hilang/tidak valid/kedaluwarsa, memeriksa role terhadap map `allowed`, mengembalikan `403` (`"Akses ditolak untuk role Anda"`) jika role tidak diizinkan, dan menyisipkan `*service.AuthClaims` ke `r.Context()` lewat typed key agar bisa dibaca dengan `GetAuthClaims(ctx)`.
5. **Di Frontend, jika `api.js` sudah menyembunyikan menu sidebar lewat `renderLayout()` dan mengecek role di `requireAuth()`, apakah keamanan RBAC sudah cukup di Frontend saja? Bagaimana `index.html` menghindari error `403` untuk role berbeda?**
   - **Poin Jawaban:** Tidak cukup! Kontrol di `api.js` (`SIDEBAR_MENUS`, `requireAuth`) murni untuk UX karena kode JS di browser dan `localStorage` bisa dimodifikasi user lewat DevTools. Enforcement keamanan sesungguhnya tetap di backend lewat `middleware.RequireRoles`. Di `index.html` (`loadDashboard`), frontend memanggil endpoint secara kondisional sesuai role: `GET /api/items` hanya dipanggil oleh `OWNER`/`WAREHOUSE` dan `GET /api/recipes` untuk `KITCHEN`, sehingga dashboard tetap bersih tanpa memicu `403`. Selain itu `apiFetch` otomatis memanggil `clearAuthSession()` dan redirect ke `/login.html` bila menerima `401`, serta `escapeHtml()` dipakai di seluruh render tabel untuk mencegah XSS.

### D. Prompt Belajar & Simulasi Dosen untuk AI (Rajen)

````text
Bertindaklah sebagai dosen penguji mata kuliah Pemrograman Web yang ketat, kritis, namun membimbing. Saya adalah Rajen dari kelompok proyek "dapur-ibu-erp" (Golang + gorilla/mux + MySQL + Bootstrap/Vanilla JS).

Tugas saya di proyek ini meliputi file-file berikut:
1. cmd/server/main.go (wiring router, closure rbac, urutan static file server)
2. config/database.go & migrations/001_init_12_tables.sql (koneksi MySQL & skema 12 tabel)
3. internal/models/user.go, internal/repository/user_repo.go (bcrypt cost 14, MySQL error 1062)
4. internal/service/auth_service.go & auth_service_test.go (JWT HS256 stdlib, hmac.Equal, TTL 24 jam)
5. internal/middleware/auth_middleware.go & auth_middleware_test.go (RequireRoles, context claims)
6. internal/handler/auth_master_handler.go (Register, Login, GetUsers)
7. web/static/js/api.js, web/static/css/style.css, web/templates/login.html, register.html, index.html, users.html

Aturan simulasi ujian:
- Ajukan HANYA 1 pertanyaan dalam satu waktu. Tunggu jawaban saya sebelum lanjut.
- Fokus menguji pemahaman kode baris demi baris pada file di atas (keamanan auth/JWT/bcrypt, RBAC middleware, urutan route gorilla/mux, penanganan error, koneksi DB, hingga alur apiFetch & XSS di frontend).
- Jika jawaban saya terlalu dangkal atau normatif, kejar dengan pertanyaan lanjutan seperti "bagian baris/fungsi mana yang menangani itu?" atau "apa dampaknya jika baris itu diubah/dihapus?".
- Setelah saya menjawab, beri nilai singkat (1-10), koreksi/tambahan teknis bila ada yang kurang tepat, lalu lanjutkan ke pertanyaan berikutnya (total 7 pertanyaan dari level dasar hingga studi kasus bug).
- Mulai sekarang dengan pertanyaan pertama.
````

---

## 3. Dzaki — Warehouse, Master Data, Mutasi Stok & Moving Average Cost

### A. Peta Alur End-to-End

| Fitur / Alur | Frontend (`web/templates/inventory.html`) | Endpoint API & RBAC | Handler (`warehouse_handler.go`) | Service | Repository | Tabel MySQL |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Daftar Satuan | `loadUnits()` -> `renderUnits()`, `populateUnitDropdowns()` | `GET /api/units` (`OWNER`, `WAREHOUSE`) | `GetUnits` | *(langsung repo)* | `ListUnits` (`item_repo.go`) | `units` |
| Tambah Satuan | Form `#unit-form` -> `POST /api/units` | `POST /api/units` (`WAREHOUSE`) | `CreateUnit` | *(langsung repo)* | `CreateUnit` (`item_repo.go`) | `units` |
| Daftar Item Aktif | `loadItems()` -> `renderItems()`, `updateKpis()` | `GET /api/items` (`OWNER`, `WAREHOUSE`) | `GetItems` | *(langsung repo)* | `ListItems` (`item_repo.go`) | `items`, `units` |
| Tambah Item Baru | Form `#item-form` -> `POST /api/items` | `POST /api/items` (`WAREHOUSE`) | `CreateItem` + `validateItem` | *(langsung repo)* | `CreateItem` (`item_repo.go`) | `items` |
| Edit Master Item | `openEditItem(id)` -> `PUT /api/items/{id}` | `PUT /api/items/{id}` (`WAREHOUSE`) | `UpdateItem` + `validateItem` | *(langsung repo)* | `ItemExists`, `UpdateItem` | `items` |
| Soft Delete Item | `openDeleteItem(id)` -> `DELETE /api/items/{id}` | `DELETE /api/items/{id}` (`WAREHOUSE`) | `DeleteItem` | *(langsung repo)* | `DeactivateItem` | `items` |
| Catat Mutasi Stok (`IN`/`OUT`/`WASTE`) | Form `#movement-form` (`openQuickMovement`, `toggleUnitCostField`) | `POST /api/inventory/movements` (`WAREHOUSE`) | `RecordMovement` (kelola `tx`) | `service.RecordMovement` -> `ApplyMovingAverage` | `LockItem`, `SaveItemCost`, `InsertPriceLog`, `SaveItemStock`, `InsertMovement` | `items`, `stock_movements`, `material_price_logs` |

### B. Daftar File & Fungsi Wajib Dikuasai

- **Models**
  - `internal/models/item_unit.go`: struct `Unit`, `Item` (dengan `shopspring/decimal` untuk `ConversionRatio`, `StockQty`, `MovingAvgCost`).
  - `internal/models/warehouse.go`: konstanta `MoveIn`/`MoveOut`/`MoveWaste`, struct `Movement`.
- **Handler**
  - `internal/handler/warehouse_handler.go`: `whJSON`, `whErr`, `validateItem`, `GetUnits`, `CreateUnit`, `GetItems`, `CreateItem`, `UpdateItem`, `DeleteItem`, `RecordMovement`.
- **Service**
  - `internal/service/warehouse_service.go`: `RecordMovement(tx *sql.Tx, m models.Movement)` + sentinel error `ErrItemTidakAda`, `ErrStokKurang`, `ErrTipeInvalid`, `ErrQtyInvalid`.
  - `internal/service/moving_avg_service.go`: `ApplyMovingAverage(tx *sql.Tx, itemID int64, oldStock, oldAvg, qtyIn, unitCost decimal.Decimal)`.
- **Repository**
  - `internal/repository/item_repo.go`: `ListUnits`, `CreateUnit`, `ListItems`, `CreateItem`, `ItemExists`, `UpdateItem`, `DeactivateItem`.
  - `internal/repository/warehouse_repo.go`: `LockItem`, `SaveItemStock`, `SaveItemCost`, `InsertPriceLog`, `InsertMovement`.
- **Frontend**
  - `web/templates/inventory.html`: `itemTypeVariant`, `updateKpis`, `populateUnitDropdowns`, `populateMovementItemDropdown`, `updateMovementItemInfo`, `renderUnits`, `renderItems`, `loadUnits`, `loadItems`, `openEditItem`, `openDeleteItem`, `openQuickMovement`, `toggleUnitCostField`.

### C. 5 Pertanyaan Kritis Dosen Penguji & Poin Jawaban

1. **Kenapa `service.RecordMovement(tx *sql.Tx, m models.Movement)` menerima parameter `*sql.Tx` dari luar, bukan membuka transaksi sendiri di dalam service?**
   - **Poin Jawaban:** Agar fungsi mutasi stok bisa dipakai secara atomik oleh lebih dari satu alur bisnis. Untuk mutasi manual, `handler.RecordMovement` yang memanggil `config.DB.Begin()`, `defer tx.Rollback()`, dan `tx.Commit()`. Sedangkan untuk penerimaan pembelian (modul Leo), `PurchaseService.Create` membuka **satu** transaksi untuk `INSERT purchases` dan memanggil `service.RecordMovement(tx, ...)` berulang kali dalam transaksi yang sama—jadi jika salah satu item gagal, seluruh transaksi pembelian & mutasi stok otomatis di-rollback bersama.
2. **Bagaimana sistem mencegah *race condition* jika dua user gudang menginput mutasi stok pada item yang sama di detik yang sama?**
   - **Poin Jawaban:** Di awal `service.RecordMovement`, kode memanggil `repository.LockItem(tx, m.ItemID)` yang menjalankan `SELECT stock_qty, moving_avg_cost FROM items WHERE id = ? AND is_active = TRUE FOR UPDATE`. Klausa `FOR UPDATE` memasang *pessimistic row-level lock* di InnoDB selama transaksi berlangsung, sehingga transaksi kedua harus menunggu transaksi pertama selesai `Commit()` dan selalu membaca saldo stok & `moving_avg_cost` terbaru.
3. **Kenapa pada tipe mutasi `IN`, `ApplyMovingAverage` dipanggil *sebelum* `stock = stock.Add(m.QtyChange)` dan kenapa memakai library `shopspring/decimal` alih-alih `float64`?**
   - **Poin Jawaban:** Rumus Moving Average membutuhkan stok lama (`oldStock`) sebelum penambahan:
     `newAvg = (oldStock * oldAvg + qtyIn * unitCost) / (oldStock + qtyIn)` (dibulatkan 4 desimal `Round(4)`). Jika stok ditambah dulu, nilai `oldStock` menjadi keliru. Pemakaian `shopspring/decimal` menghindari galat representasi biner IEEE-754 `float64` (misalnya `0.1 + 0.2 != 0.3`) pada perhitungan uang/HPP dan stok. Selain itu, `InsertPriceLog` dan `SaveItemCost` hanya dijalankan jika `!newAvg.Equal(oldAvg)` agar tabel `material_price_logs` tidak dipenuhi log duplikat saat harga rata-rata tidak berubah.
4. **Mengapa `DELETE /api/items/{id}` melakukan *soft delete* (`is_active = FALSE`) dan mengapa `UpdateItem` tidak ikut meng-update kolom `stock_qty` dan `moving_avg_cost`?**
   - **Poin Jawaban:** Tabel `items` direferensikan oleh banyak foreign key (`recipe_bom_items`, `recipes`, `order_items`, `shopping_lists`, `stock_movements`, `material_price_logs`). Hard `DELETE` akan gagal karena constraint FK atau merusak histori transaksi/HPP masa lalu. Dengan `DeactivateItem` (`UPDATE items SET is_active = FALSE WHERE id = ? AND is_active = TRUE`), item hilang dari `ListItems` (`WHERE i.is_active = TRUE`) namun jejak audit tetap utuh. Sementara `UpdateItem` sengaja mengecualikan `stock_qty` dan `moving_avg_cost` agar perubahan stok/harga hanya sah melalui jalur mutasi (`stock_movements`) yang tercatat di kartu stok.
5. **Apa aturan validasi khusus di `validateItem()` untuk item bertipe `RAW`, dan mengapa di `inventory.html` nilai angka dari API dikonversi dengan `Number(...)`?**
   - **Poin Jawaban:** Di `warehouse_handler.go` (`validateItem`), item bertipe `RAW` (bahan baku) wajib memiliki `UsageUnitID > 0`, `PurchaseUnitID > 0`, dan `ConversionRatio > 0` karena MRP (Leo) membutuhkan rasio konversi dari satuan pakai (mis. `gr`) ke satuan beli (mis. `kg`/`krg`). Untuk `WIP`/`COMP`/`MENU`, field tersebut boleh kosong (`NULLIF(?, 0)` di `CreateItem`). Di `inventory.html`, struct Go memakai `shopspring/decimal` yang di-serialize sebagai string JSON (mis. `"12500.0000"`), sehingga JS perlu mengonversinya dengan `Number(...)` sebelum dihitung untuk KPI maupun diformat ke Rupiah.

### D. Prompt Belajar & Simulasi Dosen untuk AI (Dzaki)

````text
Bertindaklah sebagai dosen penguji mata kuliah Pemrograman Web yang kritis dan detail. Saya adalah Dzaki dari kelompok proyek "dapur-ibu-erp" (Golang + gorilla/mux + MySQL + Bootstrap/Vanilla JS).

Tugas saya di proyek ini meliputi file-file berikut:
1. internal/models/item_unit.go & internal/models/warehouse.go
2. internal/handler/warehouse_handler.go (GetUnits, CreateUnit, GetItems, CreateItem, UpdateItem, DeleteItem, RecordMovement, validateItem)
3. internal/service/warehouse_service.go (RecordMovement, validasi stok kurang, tx dari pemanggil)
4. internal/service/moving_avg_service.go (ApplyMovingAverage dengan shopspring/decimal & log harga)
5. internal/repository/item_repo.go (LEFT JOIN 2x ke units, NULLIF, soft delete is_active = FALSE)
6. internal/repository/warehouse_repo.go (SELECT ... FOR UPDATE di LockItem, SaveItemStock, SaveItemCost, InsertPriceLog, InsertMovement)
7. web/templates/inventory.html (CRUD unit & item, quick movement modal, pembatasan UI .warehouse-only untuk OWNER)

Aturan simulasi ujian:
- Ajukan HANYA 1 pertanyaan dalam satu waktu dan tunggu jawaban saya.
- Uji pemahaman kode secara mendalam: alur transaksi SQL, locking FOR UPDATE, rumus Moving Average dan urutan eksekusinya, alasan soft delete, validasi item RAW vs MENU, hingga cara inventory.html menangani JSON decimal & role OWNER vs WAREHOUSE.
- Jika jawaban saya kurang spesifik, kejar dengan pertanyaan lanjutan tentang baris kode atau studi kasus angka (misalnya hitung manual moving average baru saat stok masuk).
- Beri penilaian singkat (1-10) dan koreksi teknis setiap selesai saya menjawab, lalu lanjut ke pertanyaan berikutnya (total 7 pertanyaan).
- Mulai sekarang dengan pertanyaan pertama.
````

---

## 4. Syarif — Recipe Builder, Multi-Level BOM & Kalkulasi Standar HPP

### A. Peta Alur End-to-End

| Fitur / Alur | Frontend (`web/templates/recipes.html`) | Endpoint API & RBAC | Handler (`recipe_handler.go`) | Service (`recipe_service.go`) | Repository (`recipe_repo.go`) | Tabel MySQL |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Daftar Semua Resep | `loadRecipes()` -> `renderRecipesTable()`, `updateKpiCards()` | `GET /api/recipes` (`OWNER`, `KITCHEN`, `ADMIN`) | `RecipeHandler.ListRecipes` | `RecipeService.ListRecipes` | `RecipeRepo.ListRecipes` | `recipes`, `items` |
| Buat Header Resep | Form `#create-recipe-form` -> `POST /api/recipes` | `POST /api/recipes` (`OWNER`, `KITCHEN`) | `RecipeHandler.CreateRecipe` | `RecipeService.CreateRecipe` | `IsActiveItem`, `CreateRecipe`, `GetRecipeByID` | `recipes`, `items` |
| Detail Resep & Komponen BOM | `openBomModal(recipeId)` -> `renderBomDetail(rec)` | `GET /api/recipes/{id}` (`OWNER`, `KITCHEN`, `ADMIN`) | `RecipeHandler.GetRecipe` | `RecipeService.GetRecipe` | `GetRecipeByID`, `ListBOMItems` | `recipes`, `recipe_bom_items`, `items`, `units` |
| Tambah Komponen BOM | Form `#add-components-form` (`createComponentRow`) | `POST /api/recipes/{id}/components` (`OWNER`, `KITCHEN`) | `RecipeHandler.AddComponents` | `RecipeService.AddComponents` -> otomatis `CalculateHPP` | `GetRecipeByID`, `IsActiveItem`, `AddBOMItems` (tx), `UpdateRecipeStdHPP` | `recipe_bom_items`, `recipes`, `items` |
| Hitung & Breakdown HPP | `openHppModal(recipeId)` -> `GET /api/recipes/{id}/hpp` | `GET /api/recipes/{id}/hpp` (`OWNER`, `KITCHEN`, `ADMIN`) | `RecipeHandler.GetHPP` | `RecipeService.CalculateHPP` + `resolveSubRecipeCost` | `GetRecipeByID`, `ListBOMItems`, `GetLatestRecipeByOutputItem`, `UpdateRecipeStdHPP` | `recipes`, `recipe_bom_items`, `items`, `units` |

### B. Daftar File & Fungsi Wajib Dikuasai

- **Models**
  - `internal/models/recipe.go`: `RecipeHeader`, `RecipeBOMItem`, `CreateRecipeRequest`, `RecipeComponentInput`, `AddRecipeComponentsRequest`, `RecipeHPPBreakdown`, `RecipeHPPResponse`.
- **Handler**
  - `internal/handler/recipe_handler.go`: `NewRecipeHandler`, `RegisterRoutes`, `rcpJSON`, `rcpErr`, `rcpServiceErr`, `rcpParseID`, `CreateRecipe`, `ListRecipes`, `GetRecipe`, `AddComponents`, `GetHPP`.
- **Service**
  - `internal/service/recipe_service.go`: `NewRecipeService`, `CreateRecipe`, `ListRecipes`, `GetRecipe`, `AddComponents`, `CalculateHPP`, `resolveSubRecipeCost`, `roundCurrency` (serta konstanta `maxRecipeBOMDepth = 10` & sentinel error `ErrRecipeNotFound`, `ErrRecipeValidation`, `ErrRecipeCycle`).
- **Repository**
  - `internal/repository/recipe_repo.go`: `NewRecipeRepo`, `IsActiveItem`, `CreateRecipe`, `GetRecipeByID`, `GetLatestRecipeByOutputItem`, `ListRecipes`, `ListBOMItems`, `AddBOMItems`, `UpdateRecipeStdHPP`.
- **Frontend**
  - `web/templates/recipes.html`: `itemTypeVariant`, `hppStatusPill`, `loadOwnerItemHints`, `updateKpiCards`, `renderRecipesTable`, `loadRecipes`, `createComponentRow`, `resetComponentRows`, `renderBomDetail`, `openBomModal`, `openHppModal`.

### C. 5 Pertanyaan Kritis Dosen Penguji & Poin Jawaban

1. **Bagaimana algoritma `CalculateHPP` & `resolveSubRecipeCost` di `recipe_service.go` menghitung HPP untuk resep bertingkat (`MENU -> COMP -> WIP -> RAW`), dan bagaimana cara mencegah *infinite recursion*?**
   - **Poin Jawaban:** Untuk setiap baris BOM, sistem mengecek `item.MovingAvgCost`: jika `> 0`, biaya per satuan langsung memakai `MovingAvgCost`. Jika `<= 0` (biasanya item setengah jadi `WIP`/`COMP` yang tidak dibeli langsung), sistem memanggil `resolveSubRecipeCost()` yang mencari resep terbaru dari item tersebut (`GetLatestRecipeByOutputItem`) dan menjumlahkan biaya sub-komponennya secara rekursif lalu membagi dengan `subRec.BatchYield`. Proteksi *infinite loop* dilakukan dengan 2 mekanisme: (a) batas kedalaman `depth > maxRecipeBOMDepth` (`10`) dan (b) map `visited[itemID] = true` -> jika `visited[itemID]` sudah `true`, langsung mengembalikan `ErrRecipeCycle`. Total biaya seluruh komponen dibagi `rec.BatchYield`, dibulatkan 2 desimal (`roundCurrency`), dan langsung disinkronkan ke kolom `recipes.std_hpp` lewat `UpdateRecipeStdHPP`.
2. **Di `resolveSubRecipeCost`, kenapa ada baris `defer delete(visited, itemID)` setelah menandai `visited[itemID] = true`?**
   - **Poin Jawaban:** Karena struktur BOM bisa berbentuk *diamond graph* (bahan atau WIP yang sama dipakai di dua cabang sub-resep yang berbeda, misalnya "Bumbu Dasar Kuning" dipakai di komponen "Ayam Goreng" sekaligus "Nasi Kuning"). Dengan `defer delete(visited, itemID)`, `visited` hanya melacak jalur rekursi aktif (*current call stack*) untuk mendeteksi siklus (`A -> B -> A`), bukan memblokir item yang sama bila muncul ulang di cabang lain yang sah.
3. **Kenapa di `RecipeService.AddComponents`, payload menerima baik satu komponen langsung maupun array `components[]`, dan kenapa setelah menyimpan BOM langsung memanggil `CalculateHPP`?**
   - **Poin Jawaban:** Mendukung fleksibilitas API (bisa kirim 1 objek `{component_item_id, qty_req}` atau batch `{components: [...]}`). Sebelum disimpan via transaksi + *prepared statement* (`AddBOMItems`), setiap baris divalidasi: `ComponentItemID != rec.OutputItemID` (mencegah *self-reference* langsung), `QtyReq > 0`, dan `IsActiveItem` harus `true`. Begitu BOM berhasil disimpan, `CalculateHPP` dipanggil otomatis agar kolom `recipes.std_hpp` di database tidak basi (*stale*), sehingga modul lain seperti Order (Fiko) atau daftar resep selalu membaca HPP terbaru.
4. **Bagaimana `RecipeRepo.AddBOMItems` menjamin penyimpanan banyak komponen BOM sekaligus tetap konsisten dan efisien?**
   - **Poin Jawaban:** `AddBOMItems` membuka transaksi dengan `r.db.BeginTx(ctx, nil)` + `defer tx.Rollback()`, lalu membuat *prepared statement* sekali saja (`tx.PrepareContext(ctx, "INSERT INTO recipe_bom_items ...")`) dan mengeksekusinya di dalam loop untuk semua komponen, baru `tx.Commit()`. Jika komponen ke-3 gagal (misalnya FK tidak valid), komponen ke-1 dan ke-2 ikut di-rollback sehingga BOM resep tidak tersimpan setengah-setengah.
5. **Di `recipes.html`, kenapa fungsi `loadOwnerItemHints()` memiliki guard `if (role !== "OWNER") return;` dan mengapa modal BOM serta modal HPP memiliki container alert masing-masing (`#bom-modal-alert`, `#hpp-modal-alert`)?**
   - **Poin Jawaban:** Endpoint `GET /api/items` hanya boleh diakses oleh `OWNER` dan `WAREHOUSE`. Role `KITCHEN` dan `ADMIN` juga membuka `recipes.html` (karena `GET /api/recipes` mengizinkan `OWNER`, `KITCHEN`, `ADMIN`), sehingga jika `recipes.html` memanggil `/api/items` tanpa cek role, user `KITCHEN`/`ADMIN` akan terkena error `403 Forbidden`. Jadi dropdown hint item hanya dimuat untuk `OWNER`, sedangkan `KITCHEN` tetap dapat mengisi `item_id` manual. Container alert terpisah di dalam modal diperlukan agar jika terjadi error validasi/siklus BOM saat modal sedang terbuka, pesan error tampil jelas di depan user di dalam modal (tidak tertutup backdrop di belakang halaman utama). Selain itu untuk role `ADMIN`, panel `#create-recipe-section` dan `#add-components-section` disembunyikan karena `ADMIN` hanya berhak *read-only* pada resep.

### D. Prompt Belajar & Simulasi Dosen untuk AI (Syarif)

````text
Bertindaklah sebagai dosen penguji mata kuliah Pemrograman Web yang kritis dan teliti. Saya adalah Syarif dari kelompok proyek "dapur-ibu-erp" (Golang + gorilla/mux + MySQL + Bootstrap/Vanilla JS).

Tugas saya di proyek ini meliputi file-file berikut:
1. internal/models/recipe.go (RecipeHeader, RecipeBOMItem, AddRecipeComponentsRequest, RecipeHPPResponse)
2. internal/handler/recipe_handler.go (RegisterRoutes dengan Guard, CreateRecipe, ListRecipes, GetRecipe, AddComponents, GetHPP, rcpServiceErr)
3. internal/service/recipe_service.go (CreateRecipe, AddComponents, CalculateHPP, resolveSubRecipeCost, visited + defer delete, maxRecipeBOMDepth = 10)
4. internal/repository/recipe_repo.go (IsActiveItem, CreateRecipe, GetLatestRecipeByOutputItem, ListBOMItems dengan LEFT JOIN, AddBOMItems pakai tx + PrepareContext, UpdateRecipeStdHPP)
5. web/templates/recipes.html (loadOwnerItemHints khusus OWNER, modal BOM & HPP, akses KITCHEN vs OWNER vs ADMIN)

Aturan simulasi ujian:
- Ajukan HANYA 1 pertanyaan dalam satu waktu dan tunggu jawaban saya sebelum lanjut.
- Fokus menguji logika kode asli: rekursi multi-level BOM, cara mendeteksi siklus vs diamond BOM (`defer delete(visited, itemID)`), transaksi prepared statement di AddBOMItems, sinkronisasi std_hpp, hingga alasan RBAC di recipes.html.
- Jika jawaban saya masih umum, minta saya menjelaskan alur variabel atau berikan kasus simulasi hitungan HPP 2-3 level (MENU -> WIP -> RAW).
- Beri penilaian singkat (1-10) dan koreksi teknis tiap jawaban saya, lalu lanjutkan ke pertanyaan berikutnya (total 7 pertanyaan).
- Mulai sekarang dengan pertanyaan pertama.
````

---

## 5. Fiko — Order Management, Proteksi Cutoff H-2, HPP Snapshot & Cron Worker

### A. Peta Alur End-to-End

| Fitur / Alur | Frontend (`web/templates/orders.html`) | Endpoint API & RBAC | Middleware & Handler | Service (`order_service.go`) | Repository (`order_repo.go`) | Tabel MySQL |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Daftar Pesanan & Filter | `loadOrders()` (filter `event_date` & `status`) | `GET /api/orders` (`ADMIN`, `OWNER`) | `RequireRoles` -> `ListOrders` | `service.ListOrders` (+ hitung `Editable` & `TotalPortions`) | `ListOrders`, `SumOrderPortions` | `orders`, `order_items` |
| Tambah Pesanan Baru | `openForm()` + `loadMenuOptions()` (via `/api/recipes`) | `POST /api/orders` (`ADMIN`) | `RequireRoles` -> `CreateOrder` | `service.CreateOrder`, `validateItems`, `ComputeCutoffDate`, `generateOrderNum` | `GetMenuItemInfo`, `CreateOrder`, `InsertOrderItems` | `orders`, `order_items`, `items` |
| Detail Pesanan | `openDetail(id)` -> modal detail | `GET /api/orders/{id}` (`ADMIN`, `OWNER`) | `RequireRoles` -> `GetOrder` | `service.GetOrderDetail` | `GetOrderByID`, `ListOrderItems` | `orders`, `order_items`, `items` |
| Edit Pesanan (terproteksi Cutoff) | `openForm(id)` -> `PUT /api/orders/{id}` | `PUT`/`PATCH /api/orders/{id}` (`ADMIN`) | `RequireRoles("ADMIN")` -> `GuardOrderEditable` -> `UpdateOrder` | `service.UpdateOrder` (cek ulang status & cutoff) | `GetOrderByID`, `UpdateOrderHeader`, `ReplaceOrderItems` | `orders`, `order_items`, `items` |
| Hapus Pesanan (terproteksi Cutoff) | Tombol hapus di tabel -> `DELETE /api/orders/{id}` | `DELETE /api/orders/{id}` (`ADMIN`) | `RequireRoles("ADMIN")` -> `GuardOrderEditable` -> `DeleteOrder` | `service.DeleteOrder` | `GetOrderByID`, `DeleteOrder` (hapus `order_items` dulu) | `order_items`, `orders` |
| Ringkasan Harian | `loadSummary()` | `GET /api/orders/summary` (semua 4 role) | `RequireRoles` -> `GetOrderSummary` | `service.GetOrderSummary` | `AggregateMenusByEventDate`, `SumOrdersByEventDate` | `orders`, `order_items`, `items` |
| Cutoff H-2 Manual & Otomatis | `runCutoff()` -> tombol Jalankan Cutoff | `POST /api/cron/cutoff` (`ADMIN`, `OWNER`) & Goroutine `StartCutoffWorker` | `RunCutoff` / `worker.runCutoff` | `service.LockDueOrders` -> `calcMenuHPP` -> `resolveItemCost` | `ListDueOrders` (`FOR UPDATE`), `ListOrderMenuPortions`, `GetItemCost`, `GetLatestRecipe`, `ListRecipeComponents`, `LockOrder` | `orders`, `order_items`, `items`, `recipes`, `recipe_bom_items` |

### B. Daftar File & Fungsi Wajib Dikuasai

- **Models**
  - `internal/models/order.go`: `Order`, `OrderItem`, `OrderRequest`, `OrderItemInput`, `OrderFilter`, `OrderSummary`, `MenuAggregate`, `CutoffResult`.
- **Middleware & Background Worker**
  - `internal/middleware/cutoff_guard.go`: `cutoffErr`, `GuardOrderEditable(db *sql.DB)`.
  - `internal/worker/cutoff_cron.go`: `StartCutoffWorker(db *sql.DB)`, `NextMidnight(t time.Time)`, `runCutoff(db *sql.DB, trigger string)`.
- **Handler**
  - `internal/handler/order_handler.go`: `ordJSON`, `ordErr`, `ordServiceErr`, `ordParseID`, `CreateOrder`, `ListOrders`, `GetOrder`, `UpdateOrder`, `DeleteOrder`, `GetOrderSummary`, `RunCutoff`, `RegisterOrderRoutes`.
- **Service**
  - `internal/service/order_service.go`: `ParseDate`, `ComputeCutoffDate`, `IsEditable`, `dateOnly`, `normalizeStatus`, `validateItems`, `generateOrderNum`, `mapWriteError`, `CreateOrder`, `GetOrderDetail`, `ListOrders`, `UpdateOrder`, `DeleteOrder`, `GetOrderSummary`, `LockDueOrders`, `calcMenuHPP`, `resolveItemCost`.
- **Repository**
  - `internal/repository/order_repo.go`: interface `ordQuerier`, `scanOrder`, `ListOrders`, `GetOrderByID`, `GetOrderByIdentifier`, `CreateOrder`, `InsertOrderItems`, `ReplaceOrderItems`, `UpdateOrderHeader`, `SetOrderStatus`, `DeleteOrder`, `ListOrderItems`, `GetMenuItemInfo`, `GetItemCost`, `GetLatestRecipe`, `ListRecipeComponents`, `ListOrderMenuPortions`, `ListDueOrders`, `LockOrder`, `SumOrderPortions`, `AggregateMenusByEventDate`, `SumOrdersByEventDate`.
- **Unit Tests**
  - `internal/service/order_service_test.go` (`TestComputeCutoffDate`, `TestIsEditable`, `TestParseDate`, `TestNormalizeStatus`).
  - `internal/worker/cutoff_cron_test.go` (`TestNextMidnight`).
- **Frontend**
  - `web/templates/orders.html`: `fmtCutoff`, `statusVariant`, `refreshTotal`, `addItemRow`, `loadMenuOptions`, `loadOrders`, `openDetail`, `openForm`, `runCutoff`, `loadSummary` (plus tanggal lokal WIB & `#order-modal-alert`).

### C. 5 Pertanyaan Kritis Dosen Penguji & Poin Jawaban

1. **Kenapa proteksi edit/hapus order diterapkan di dua tempat sekaligus (`middleware.GuardOrderEditable` DAN di dalam `service.UpdateOrder`/`DeleteOrder`), serta mengapa di `main.go` urutan chaining-nya `RequireRoles("ADMIN")(cutoffGuard(...))`?**
   - **Poin Jawaban:** Ini menerapkan *defense in depth*. `GuardOrderEditable` memblokir request lebih awal di layer HTTP (fail-fast `400` sebelum parsing body JSON) bila status sudah `LOCKED`/`DONE` atau `time.Now()` melewati `cutoff_date`. Pengecekan ulang di `service.UpdateOrder`/`DeleteOrder` menjamin aturan bisnis tetap ditegakkan walau fungsi service dipanggil tanpa middleware (misal dari test atau alur internal lain). Urutan `RequireRoles("ADMIN")` di **luar** `cutoffGuard` sangat krusial agar request tanpa token atau dari role yang tidak berwenang langsung ditolak `401`/`403` tanpa sempat melakukan query ke tabel `orders`.
2. **Bagaimana `ComputeCutoffDate` menghitung tanggal batas, dan apa hubungannya dengan parameter `&loc=Local` pada DSN MySQL di `config/database.go`?**
   - **Poin Jawaban:** `ComputeCutoffDate(eventDate)` menghitung `event_date` dikurangi 1 hari pada pukul `00:00:00` waktu lokal (artinya batas terakhir perubahan adalah H-2 pukul 23:59:59; begitu masuk H-1 jam 00:00:00 order sudah jatuh tempo dikunci). Parameter `&loc=Local` di `config/database.go` memastikan driver `go-sql-driver/mysql` membaca dan menulis kolom `DATETIME` (`cutoff_date`) dalam zona waktu lokal server (WIB), bukan UTC—tanpa `&loc=Local`, akan terjadi selisih 7 jam antara waktu Go (`time.Now()`) dan nilai `cutoff_date` di MySQL.
3. **Bagaimana `LockDueOrders` menjamin proses penguncian tidak terjadi ganda bila `StartCutoffWorker` berjalan bersamaan dengan klik manual `POST /api/cron/cutoff`, serta bagaimana nilai `locked_hpp_per_portion` dihitung?**
   - **Poin Jawaban:** `LockDueOrders` membungkus proses dalam transaksi database dan memanggil `ListDueOrders(tx, now)` yang memakai `SELECT ... FOR UPDATE`, lalu meng-update lewat `LockOrder` yang memiliki guard `WHERE id = ? AND status IN ('DRAFT', 'CONFIRMED')` sehingga bersifat *idempotent* dan aman dari *race condition*. Nilai `locked_hpp_per_portion` adalah **rata-rata tertimbang per porsi** dari semua menu dalam order tersebut (`totalCost / totalPortions`). Biaya per menu dihitung oleh `calcMenuHPP` -> `resolveItemCost` dengan rantai fallback: (1) `items.moving_avg_cost` jika `> 0`, (2) `recipes.std_hpp` jika `> 0`, (3) menghitung rekursif dari komponen BOM (`ListRecipeComponents`) dengan proteksi `visited` & `maxBOMDepth`.
4. **Mengapa `order_repo.go` mendefinisikan interface `ordQuerier`, dan mengapa `DeleteOrder` menghapus baris `order_items` terlebih dahulu sebelum `orders`?**
   - **Poin Jawaban:** Interface `ordQuerier` (berisi `Query`, `QueryRow`, `Exec`) dipenuhi oleh `*sql.DB` sekaligus `*sql.Tx`. Dengan begitu, fungsi repository yang sama (seperti `GetOrderByID`, `ListOrderItems`, `CreateOrder`) bisa dipakai baik untuk query langsung tanpa transaksi maupun di dalam transaksi tanpa duplikasi kode. Sementara pada `DeleteOrder`, tabel `order_items` memiliki foreign key `order_id REFERENCES orders(id)` tanpa `ON DELETE CASCADE`, sehingga anak (`order_items`) wajib dihapus dulu di dalam transaksi sebelum induk (`orders`) agar tidak terkena error FK constraint.
5. **Di `web/templates/orders.html`, kenapa `loadMenuOptions()` mengambil daftar menu dari `GET /api/recipes` bukan `GET /api/items`, dan kenapa tanggal default tidak lagi memakai `new Date().toISOString().slice(0, 10)`?**
   - **Poin Jawaban:** Role utama pengelola order adalah `ADMIN`, sedangkan `GET /api/items` hanya membuka akses untuk `OWNER` dan `WAREHOUSE` (akan `403` jika dipanggil `ADMIN`). Sementara `GET /api/recipes` mengizinkan `ADMIN` dan setiap resep memuat `output_item_id` dan `output_item_name`, sehingga cocok sekaligus menjamin menu yang dipilih pasti sudah punya resep. Tanggal default memakai `getFullYear()`, `getMonth() + 1`, `getDate()` lokal karena `toISOString()` mengonversi ke UTC—di WIB (UTC+7), antara pukul 00:00–06:59 WIB, `toISOString()` akan menghasilkan tanggal kemarin (mundur 1 hari).

### D. Prompt Belajar & Simulasi Dosen untuk AI (Fiko)

````text
Bertindaklah sebagai dosen penguji mata kuliah Pemrograman Web yang kritis dan teliti. Saya adalah Fiko dari kelompok proyek "dapur-ibu-erp" (Golang + gorilla/mux + MySQL + Bootstrap/Vanilla JS).

Tugas saya di proyek ini meliputi file-file berikut:
1. internal/models/order.go (Order, OrderItem, OrderRequest, OrderSummary, CutoffResult)
2. internal/middleware/cutoff_guard.go (GuardOrderEditable)
3. internal/worker/cutoff_cron.go & cutoff_cron_test.go (StartCutoffWorker, NextMidnight, startup catch-up, env CUTOFF_WORKER=off)
4. internal/handler/order_handler.go (CreateOrder, ListOrders, GetOrder, UpdateOrder, DeleteOrder, GetOrderSummary, RunCutoff)
5. internal/service/order_service.go & order_service_test.go (ComputeCutoffDate, IsEditable, validateItems, LockDueOrders, calcMenuHPP, resolveItemCost)
6. internal/repository/order_repo.go (interface ordQuerier, ListDueOrders FOR UPDATE, LockOrder, ReplaceOrderItems, AggregateMenusByEventDate)
7. web/templates/orders.html (loadMenuOptions via /api/recipes, format tanggal lokal WIB, #order-modal-alert, disable tombol edit/hapus saat !order.editable)

Aturan simulasi ujian:
- Ajukan HANYA 1 pertanyaan dalam satu waktu dan tunggu jawaban saya.
- Uji pemahaman kode baris demi baris: double-layer cutoff guard, urutan middleware di main.go, timezone &loc=Local vs UTC, idempotency & locking saat cron bentrok dengan manual cutoff, perhitungan weighted average locked_hpp_per_portion, serta kenapa orders.html hit /api/recipes.
- Jika jawaban saya kurang tajam, gali lebih dalam dengan skenario edge case (misalnya "apa yang terjadi kalau server mati tengah malam jam 00:00 lalu baru nyala lagi jam 08:00?").
- Beri skor (1-10) dan koreksi singkat tiap jawaban, lalu lanjut ke pertanyaan berikutnya (total 7 pertanyaan).
- Mulai sekarang dengan pertanyaan pertama.
````

---

## 6. Leo — MRP Exploding BOM, Production Runs, Shopping List & Pembelian

### A. Peta Alur End-to-End

| Fitur / Alur | Frontend (`web/templates/mrp.html`) | Endpoint API & RBAC | Handler (`mrp_handler.go`) | Service | Repository | Tabel MySQL |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Jalankan MRP Explode BOM | Form `#explode-form` (`production_date`, `apply_buffer`) | `POST /api/mrp/explode` (`OWNER`, `WAREHOUSE`) | `MRPHandler.Explode` | `MRPService.Explode` -> `ExplodeBOM` -> `BuildShoppingLines` | `LockedDemand`, `LoadRecipes`, `LoadItems`, `SaveShoppingList` | Baca `orders`, `order_items`, `recipes`, `recipe_bom_items`, `items`; Tulis `production_runs`, `shopping_lists` |
| Daftar Jadwal Produksi | `loadProductionRuns()` | `GET /api/mrp/production-runs` (`OWNER`, `WAREHOUSE`, `KITCHEN`) | `MRPHandler.ListRuns` | `MRPService.ListRuns` | `MRPRepo.ListRuns` | `production_runs` |
| Lihat Daftar Belanja MRP | `loadShoppingList(runId)` -> `renderShoppingList()` | `GET /api/mrp/shopping-lists?production_run_id=...` (`OWNER`, `WAREHOUSE`) | `MRPHandler.ShoppingList` | `MRPService.ShoppingList` | `MRPRepo.GetShoppingList` | `shopping_lists`, `items`, `units` |
| Input Pembelian / Penerimaan | Form `#purchase-form` (`loadRawItems`, `addPurchaseLine`, `updatePurchaseEstimate`, prefill dari shopping list) | `POST /api/purchases` (`OWNER`, `WAREHOUSE`) | `MRPHandler.CreatePurchase` | `PurchaseService.Create` -> **`service.RecordMovement` (Dzaki)** | `PurchaseRepo.WithTx`, `InsertPurchase`, `GetItemForUpdate` (+ repo Dzaki) | `purchases`, `items`, `stock_movements`, `material_price_logs` |
| Riwayat Pembelian | `loadPurchaseHistory()` | `GET /api/purchases` (`OWNER`, `WAREHOUSE`) | `MRPHandler.ListPurchases` | `PurchaseService.List` | `PurchaseRepo.List` | `purchases` |

### B. Daftar File & Fungsi Wajib Dikuasai

- **Models**
  - `internal/models/mrp_production.go`: `ProductionRun`, `ShoppingListItem`, `Purchase`, `PurchaseItemRequest`, `PurchaseRequest`, `BOMComponent`, `Recipe`, `ItemInfo`.
- **Handler**
  - `internal/handler/mrp_handler.go`: tipe `Guard` *(dipakai bersama oleh `AuthHandler` & `RecipeHandler`)*, `NewMRPHandler`, `RegisterRoutes`, `Explode`, `ListRuns`, `ShoppingList`, `CreatePurchase`, `ListPurchases`, `writeJSON`, `writeError`, `writeServiceError`.
- **Service**
  - `internal/service/mrp_service.go`: `validationErr`, `ExplodeBOM`, `BuildShoppingLines`, `round2`, `NewMRPService`, `Explode`, `ListRuns`, `ShoppingList` (konstanta `maxBOMDepth = 10`, `bufferPercent = 5.0`, `epsilon = 1e-9`; sentinel error `ErrValidation`, `ErrNoLockedOrders`, `ErrBOMCycle`, `ErrNotFound`, `ErrRunClosed`).
  - `internal/service/purchase_service.go`: `NewPurchaseService`, `Create`, `List`.
- **Repository**
  - `internal/repository/mrp_repo.go`: `NewMRPRepo`, `LockedDemand`, `LoadRecipes`, `LoadItems`, `SaveShoppingList`, `ListRuns`, `GetShoppingList`.
  - `internal/repository/purchase_repo.go`: `NewPurchaseRepo`, `WithTx`, `GetItemForUpdate`, `InsertPurchase`, `List`.
- **Unit Test**
  - `internal/service/mrp_service_test.go`: `fixtures`, `TestExplodeBOM_MultiLevel`, `TestBuildShoppingLines_NetAndCeil`, `TestBuildShoppingLines_Buffer5Persen`, `TestExplodeBOM_Siklus`.
- **Frontend**
  - `web/templates/mrp.html`: `setTableMessage`, `statusBadge`, `loadProductionRuns`, `renderShoppingList`, `loadShoppingList`, `purchaseRowMarkup`, `updatePurchaseEstimate`, `addPurchaseLine`, `loadRawItems`, `loadPurchaseHistory`.

### C. 5 Pertanyaan Kritis Dosen Penguji & Poin Jawaban

1. **Bagaimana alur matematika di `ExplodeBOM` dan `BuildShoppingLines` mengubah jumlah porsi pesanan menjadi jumlah belanja bulat (`purchase_qty_rounded`), dan apa fungsi `epsilon = 1e-9` di `math.Ceil`?**
   - **Poin Jawaban:**
     1. `LockedDemand` hanya mengambil order dengan `status = 'LOCKED'` pada `event_date` target.
     2. `ExplodeBOM` memecah setiap menu secara rekursif (`MENU -> COMP -> WIP -> RAW`): bila item punya resep, dihitung `batches = qty / rc.BatchYield`, lalu tiap komponen dikalikan `batches * c.QtyReq` dan dipecah lagi hingga menyentuh bahan `RAW` (atau item tanpa resep), lalu diakumulasikan ke `gross[itemID]` dalam satuan pakai (`usage_unit`).
     3. `BuildShoppingLines` menambahkan buffer opsional `+5%` (`gross * 1.05`), menghitung kebutuhan bersih `net = math.Max(gross - stockOnHand, 0)` (jika `net == 0`, bahan dilewati dan counter `skipped` bertambah), lalu mengonversi ke satuan beli dan membulatkan ke atas dengan `math.Ceil(net/it.ConversionRatio - epsilon)`.
     4. Fungsi `epsilon = 1e-9` mencegah *floating-point drift* menyebabkan pembulatan berlebihan—misalnya hasil pembagian matematis persis `2` tetapi representasi float menjadi `2.0000000000000004`, tanpa `epsilon` `math.Ceil` akan membulatkannya menjadi `3`.
2. **Kenapa fungsi `ExplodeBOM` dan `BuildShoppingLines` dipisahkan sebagai *pure function* tanpa ketergantungan `*sql.DB`?**
   - **Poin Jawaban:** Memisahkan logika komputasi murni dari I/O database memungkinkan unit testing yang cepat, deterministik, dan tanpa perlu menyalakan MySQL—terbukti di `mrp_service_test.go` (`TestExplodeBOM_MultiLevel`, `TestBuildShoppingLines_NetAndCeil`, `TestBuildShoppingLines_Buffer5Persen`, `TestExplodeBOM_Siklus`) yang cukup menyuntikkan map dummy dari `fixtures()`.
3. **Apa yang terjadi jika user menjalankan `POST /api/mrp/explode` dua kali pada tanggal produksi yang sama?**
   - **Poin Jawaban:** Di `MRPRepo.SaveShoppingList`, sistem membuka transaksi dan menjalankan `SELECT id, status FROM production_runs WHERE production_date = ? FOR UPDATE`. Jika `production_run` belum ada, dibuat baru berstatus `PLANNED`. Jika sudah ada dan berstatus `DONE`, transaksi dibatalkan dengan `ErrRunClosed` (`409 Conflict`) agar jadwal produksi yang sudah selesai tidak tertimpa. Jika belum `DONE`, baris `shopping_lists` lama dihapus (`DELETE FROM shopping_lists WHERE production_run_id = ?`) lalu diisi ulang hasil kalkulasi terbaru (*idempotent re-explode*).
4. **Jelaskan integrasi antara `PurchaseService.Create` (modul Leo) dengan `service.RecordMovement` (modul Dzaki) saat pembelian disimpan, terutama terkait konversi satuan!**
   - **Poin Jawaban:** Pembelian diinput dalam **satuan beli** (mis. 3 karung beras @ Rp250.000/karung dengan `conversion_ratio = 25000` gram/karung), sedangkan stok gudang disimpan dalam **satuan pakai** (gram). Di dalam satu transaksi (`repo.WithTx`), `PurchaseService.Create` menyimpan header ke `purchases`, mengunci tiap item via `GetItemForUpdate` (`FOR UPDATE`), lalu menghitung dengan `shopspring/decimal`:
     - `qtyUsage = qtyPurchase * ratio` (`3 * 25000 = 75000` gr),
     - `costPerUsage = unitPrice / ratio` (`250000 / 25000 = Rp10/gr`).
     Nilai tersebut diteruskan ke `service.RecordMovement(tx, ...)` bertipe `IN` dengan `PurchaseID: &pid`. Keuntungannya: tidak ada duplikasi rumus Moving Average/kartu stok, dan jika 1 item gagal, `purchases`, `items`, `stock_movements`, dan `material_price_logs` semuanya di-rollback atomik.
5. **Di `web/templates/mrp.html`, bagaimana perilaku halaman berbeda untuk role `KITCHEN` dibandingkan `OWNER`/`WAREHOUSE`, dan bagaimana fitur tombol "Buat Pembelian dari Daftar Ini" bekerja?**
   - **Poin Jawaban:** Role `KITCHEN` hanya punya izin `GET /api/mrp/production-runs` (tidak boleh explode MRP, lihat shopping list, atau input pembelian). Karena itu saat `isKitchen` bernilai `true`, `mrp.html` menyembunyikan `#mrp-owner-panels` (panel explode, shopping list, form & riwayat pembelian) dan kolom aksi tabel production runs, sehingga `KITCHEN` hanya melihat jadwal produksi tanpa memicu `403`. Untuk `OWNER`/`WAREHOUSE`, tombol `#btn-create-purchase-from-list` mengambil `currentShoppingList` yang sedang ditampilkan dan memanggil `addPurchaseLine(item.raw_item_id, item.purchase_qty_rounded)` untuk setiap bahan sehingga form pembelian langsung terisi otomatis dan tinggal memasukkan harga satuan + nomor faktur.

### D. Prompt Belajar & Simulasi Dosen untuk AI (Leo)

````text
Bertindaklah sebagai dosen penguji mata kuliah Pemrograman Web yang kritis dan terstruktur. Saya adalah Leo dari kelompok proyek "dapur-ibu-erp" (Golang + gorilla/mux + MySQL + Bootstrap/Vanilla JS).

Tugas saya di proyek ini meliputi file-file berikut:
1. internal/models/mrp_production.go (ProductionRun, ShoppingListItem, Purchase, PurchaseRequest, Recipe, ItemInfo)
2. internal/handler/mrp_handler.go (tipe Guard bersama, RegisterRoutes, Explode, ListRuns, ShoppingList, CreatePurchase, ListPurchases, writeServiceError)
3. internal/service/mrp_service.go & mrp_service_test.go (ExplodeBOM, BuildShoppingLines, buffer 5%, math.Ceil dengan epsilon 1e-9, deteksi siklus maxBOMDepth = 10)
4. internal/repository/mrp_repo.go (LockedDemand hanya status LOCKED, LoadRecipes, LoadItems, SaveShoppingList idempotent + FOR UPDATE + proteksi status DONE)
5. internal/service/purchase_service.go & internal/repository/purchase_repo.go (WithTx, GetItemForUpdate, konversi satuan beli -> satuan pakai pakai shopspring/decimal, pemanggilan service.RecordMovement milik Dzaki)
6. web/templates/mrp.html (tampilan khusus KITCHEN vs OWNER/WAREHOUSE, prefill form pembelian dari shopping list, kalkulasi estimasi total)

Aturan simulasi ujian:
- Ajukan HANYA 1 pertanyaan dalam satu waktu dan tunggu jawaban saya.
- Fokus menguji logika kode asli: rekursi ExplodeBOM, alasan pure function untuk unit test, peran epsilon 1e-9 di math.Ceil, idempotency SaveShoppingList, konversi satuan & atomicity transaksi di PurchaseService.Create, serta RBAC di mrp.html.
- Jika jawaban saya belum menyentuh kode spesifik, berikan studi kasus angka (mis. hitung gross, net, dan purchase_qty_rounded, atau konversi karung ke gram saat beli) dan minta saya telusuri alur fungsinya.
- Beri skor (1-10) dan koreksi singkat tiap jawaban, lalu lanjut ke pertanyaan berikutnya (total 7 pertanyaan).
- Mulai sekarang dengan pertanyaan pertama.
````

---

## 7. Checklist Cepat Persiapan Demo & Ujian Tim

1. **Verifikasi Unit Test Lokal:** Jalankan `go test ./...` sebelum ujian untuk memastikan 5 file test (`auth_service_test.go`, `auth_middleware_test.go`, `order_service_test.go`, `cutoff_cron_test.go`, `mrp_service_test.go`) seluruhnya `PASS`.
2. **Alur Demo Lintas Modul (Urutan Paling Aman):**
   `Rajen (Login/Register + RBAC)` -> `Dzaki (Buat Unit, Item RAW/MENU, Mutasi Stok Awal)` -> `Syarif (Buat Resep + Tambah BOM + Cek HPP)` -> `Fiko (Buat Order -> Cek Guard/Cutoff -> Kunci Order)` -> `Leo (Explode MRP -> Lihat Shopping List -> Input Purchase -> Cek Stok & Moving Average naik di Inventory Dzaki)`.
3. **Siap Jelaskan Batas Tanggung Jawab + Titik Sambung:** Dosen sering menanyakan *"modul kamu terhubung ke modul temanmu di baris mana?"*—hafalkan 1–2 fungsi sambungan di tabel Bagian 1 di atas.
