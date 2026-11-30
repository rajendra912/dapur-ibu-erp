# Panduan Pengerjaan Frontend Tim — Dapur Ibu ERP

Dokumen ini adalah panduan resmi pengembangan antarmuka **Frontend (`web/templates/*.html`)** untuk seluruh anggota **Kelompok 7 (Dzaki, Syarif, Fiko, Leo)**. Seluruh kontrak API, nama field JSON, dan aturan role RBAC di panduan ini sudah disesuaikan **100% dengan implementasi backend aktual** di branch `main`.

---

## Bagian Umum (Wajib Dibaca Semua Anggota)

### 1. Menjalankan Server Backend & Static Frontend
Pastikan MySQL lokal menyala di `127.0.0.1:3306` dengan database `dapur_ibu_db` (hasil impor [migrations/001_init_12_tables.sql](../migrations/001_init_12_tables.sql)), lalu jalankan dari root folder `dapur-ibu-erp`:

```bash
# Opsi A: pakai binary yang sudah dikompilasi
./server.exe

# Opsi B: jalankan langsung dari source Go
go run ./cmd/server
```

Setelah server aktif di `http://localhost:8080`:
* Buka browser ke `http://localhost:8080/login.html` (atau daftar akun baru lewat `http://localhost:8080/register.html`).
* Static asset disajikan dari `/static/*` → folder `web/static/`.
* Halaman HTML disajikan dari `/*` → folder `web/templates/`.

### 2. Aturan Git Tim (Anti Merge Conflict)
1. **Selalu sinkronkan branch masing-masing dengan `main` terbaru sebelum mulai membuat HTML:**
   ```bash
   git checkout modul-[nama-fitur]-[nama-kamu]
   git fetch origin
   git merge origin/main
   ```
2. **Jangan edit file bersama** (`cmd/server/main.go`, `web/static/js/api.js`, `web/static/css/style.css`, atau `.html` milik anggota lain).
3. Setiap anggota **hanya membuat tepat 1 file HTML** di `web/templates/`:
   * **Dzaki:** `web/templates/inventory.html`
   * **Syarif:** `web/templates/recipes.html`
   * **Fiko:** `web/templates/orders.html`
   * **Leo:** `web/templates/mrp.html`

### 3. Cara Memakai `_template_modul.html` & Helper `web/static/js/api.js`
Salin struktur dasar dari `web/templates/_template_modul.html`. Seluruh layout (Bootstrap 5.3.3 CDN, Bootstrap Icons 1.11.3 CDN, sidebar navigasi berbasis role, topbar, dan tombol Logout) sudah ditangani otomatis oleh `web/static/js/api.js`.

**Daftar Helper yang Tersedia di `/static/js/api.js`:**
* `requireAuth(allowedRoles)`:
  * Mengecek `dapur_ibu_token` dan `dapur_ibu_user` di `localStorage`. Jika belum login, otomatis redirect ke `/login.html`.
  * Jika `allowedRoles` diisi (mis. `["OWNER", "WAREHOUSE"]`) dan role user tidak termasuk, menandai `user._forbidden = true` agar `renderLayout()` menampilkan banner `403`.
* `renderLayout(activePage, pageTitle)`:
  * Membungkus `<div id="app-content">...</div>` ke dalam sidebar + topbar.
  * `activePage` harus sama persis dengan nama file menu (`"inventory.html"`, `"recipes.html"`, `"orders.html"`, `"mrp.html"`).
  * Otomatis menyembunyikan menu sidebar yang tidak sesuai role user yang login.
* `apiFetch(endpoint, options)`:
  * Otomatis menyisipkan header `Authorization: Bearer <token>`.
  * Jika `options.body` berupa objek JavaScript, otomatis dikonversi dengan `JSON.stringify()` dan menyertakan `Content-Type: application/json`.
  * Otomatis mem-parse respons JSON.
  * Jika menerima HTTP `401`, otomatis menghapus sesi dan redirect ke `/login.html`.
  * Jika status bukan `2xx`, melempar `Error(data.error || ...)` dengan properti `err.status` dan `err.data`.
* Helper utilitas tambahan:
  * `getCurrentUser()` → mengembalikan `{ username, role }`
  * `formatRupiah(value)` → format angka ke `Rp ...`
  * `formatNumber(value, decimals = 2)` → format angka lokal `id-ID`
  * `escapeHtml(str)` → sanitasi teks sebelum dimasukkan ke `innerHTML`
  * `showAlert(containerId, message, type = "danger")` → menampilkan Bootstrap alert (`success`, `danger`, `warning`, `info`)

**Contoh Pola Pemakaian di `<script>` Halaman Anda:**
```html
<script>
  const user = requireAuth(["OWNER", "WAREHOUSE"]);
  if (user) {
    renderLayout("inventory.html", "Gudang & Master Bahan");
    if (!user._forbidden) {
      // Tulis seluruh logika load data & event listener di sini
    }
  }
</script>
```

---

## Bagian 1: DZAKI — `web/templates/inventory.html` (Master Data & Gudang)

### 1.1 Daftar Lengkap Endpoint Aktual

| Method | Endpoint | Role Diizinkan | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/units` | `OWNER`, `WAREHOUSE` | Daftar seluruh satuan (`units`) |
| `POST` | `/api/units` | `WAREHOUSE` | Tambah satuan baru |
| `GET` | `/api/items` | `OWNER`, `WAREHOUSE` | Daftar item aktif (`is_active = TRUE`) |
| `POST` | `/api/items` | `WAREHOUSE` | Tambah item (`RAW`, `WIP`, `COMP`, `MENU`) |
| `PUT` | `/api/items/{id}` | `WAREHOUSE` | Ubah data master item (tidak mengubah stok/HPP) |
| `DELETE` | `/api/items/{id}` | `WAREHOUSE` | Soft delete item (`is_active = FALSE`) |
| `POST` | `/api/inventory/movements` | `WAREHOUSE` | Catat mutasi stok `IN`, `OUT`, atau `WASTE` |

> [!IMPORTANT]
> Pada backend Go, field `conversion_ratio`, `stock_qty`, `moving_avg_cost`, dan `balance_after` memakai tipe `shopspring/decimal`. Saat diserialisasi ke JSON, nilainya berupa **string** (misalnya `"1000"`, `"2000"`, `"40"`), dan saat dikirim ke backend boleh berupa angka maupun string. Di JavaScript, konversikan memakai `Number(item.stock_qty)` sebelum membandingkan atau memformat angka.

#### Contoh JSON Request & Response Aktual

* **`POST /api/units`**
  * Request:
    ```json
    { "code": "gr", "name": "Gram" }
    ```
  * Response `201 Created`:
    ```json
    { "id": 1, "code": "gr", "name": "Gram" }
    ```
* **`GET /api/units`** → Response `200 OK`:
  ```json
  [
    { "id": 1, "code": "gr", "name": "Gram" },
    { "id": 2, "code": "kg", "name": "Kilogram" }
  ]
  ```
* **`POST /api/items`** *(Untuk `item_type: "RAW"`, `usage_unit_id > 0`, `purchase_unit_id > 0`, dan `conversion_ratio > 0` wajib diisi)*
  * Request:
    ```json
    {
      "sku": "RAW-AYAM-01",
      "name": "Daging Ayam",
      "item_type": "RAW",
      "usage_unit_id": 1,
      "purchase_unit_id": 2,
      "conversion_ratio": 1000
    }
    ```
  * Response `201 Created`:
    ```json
    {
      "id": 1,
      "sku": "RAW-AYAM-01",
      "name": "Daging Ayam",
      "item_type": "RAW",
      "usage_unit_id": 1,
      "purchase_unit_id": 2,
      "conversion_ratio": "1000",
      "stock_qty": "0",
      "moving_avg_cost": "0"
    }
    ```
* **`GET /api/items`** → Response `200 OK`:
  ```json
  [
    {
      "id": 1,
      "sku": "RAW-AYAM-01",
      "name": "Daging Ayam",
      "item_type": "RAW",
      "usage_unit_id": 1,
      "purchase_unit_id": 2,
      "usage_unit": "gr",
      "purchase_unit": "kg",
      "conversion_ratio": "1000",
      "stock_qty": "2000",
      "moving_avg_cost": "40"
    }
  ]
  ```
* **`PUT /api/items/{id}`**
  * Request sama seperti `POST /api/items`; Response `200 OK` mengembalikan objek item terbaru.
* **`DELETE /api/items/{id}`**
  * Response `200 OK`:
    ```json
    { "message": "bahan dinonaktifkan" }
    ```
* **`POST /api/inventory/movements`** *(`unit_cost` wajib positif bila ingin memperbarui `moving_avg_cost` saat `move_type = "IN"`)*
  * Request:
    ```json
    {
      "item_id": 1,
      "move_type": "IN",
      "qty_change": 2000,
      "unit_cost": 40
    }
    ```
  * Response `201 Created`:
    ```json
    {
      "message": "Mutasi stok tercatat",
      "item_id": 1,
      "balance_after": "2000"
    }
    ```

### 1.2 Checklist Fitur UI `inventory.html`
* [ ] Proteksi halaman dengan `requireAuth(["OWNER", "WAREHOUSE"])` dan `renderLayout("inventory.html", "Gudang & Master Bahan")`.
* [ ] Tab/bagian **Master Satuan (Units)**: tabel daftar satuan (`id`, `code`, `name`) + form tambah satuan (`POST /api/units`).
* [ ] Tab/bagian **Master Barang (Items)**: filter pencarian/tipe (`RAW`, `WIP`, `COMP`, `MENU`), tabel item lengkap dengan `sku`, `name`, badge `item_type`, satuan pakai/beli, `conversion_ratio`, `stock_qty`, dan `moving_avg_cost` (format Rupiah).
* [ ] Modal/Form **Tambah & Edit Item** (`POST /api/items` dan `PUT /api/items/{id}`) dengan dropdown `usage_unit_id` & `purchase_unit_id` terisi dari `GET /api/units`, serta tombol **Nonaktifkan (Soft Delete)** (`DELETE /api/items/{id}`) dengan konfirmasi.
* [ ] Form/Modal **Mutasi Stok** (`POST /api/inventory/movements`) memilih `item_id`, `move_type` (`IN`, `OUT`, `WASTE`), `qty_change`, dan `unit_cost` (aktif saat `move_type === "IN"`), lalu auto-refresh daftar item.
* [ ] **RBAC UI:** Jika `user.role === "OWNER"`, sembunyikan/nonaktifkan seluruh form dan tombol tulis/ubah/hapus (hanya mode baca).

### 1.3 Prompt Siap Tempel untuk AI Agent (Dzaki)

````text
Buatkan file `web/templates/inventory.html` untuk modul Warehouse & Master Data pada proyek Dapur Ibu ERP.

ATURAN WAJIB:
1. Gunakan struktur template `web/templates/_template_modul.html` (Bootstrap 5.3.3 CDN, Bootstrap Icons 1.11.3 CDN, `/static/css/style.css`, `/static/js/api.js`) dan letakkan seluruh UI di dalam `<div id="app-content">...</div>`.
2. Panggil `const user = requireAuth(["OWNER", "WAREHOUSE"]);` dan `renderLayout("inventory.html", "Gudang & Master Bahan");` (jalankan logika fetch hanya jika `user && !user._forbidden`).
3. Gunakan helper `apiFetch()`, `formatRupiah()`, `formatNumber()`, `escapeHtml()`, dan `showAlert()` dari `/static/js/api.js`. Jangan pernah menulis `fetch()` manual tanpa `apiFetch()`.
4. Jika `user.role === "OWNER"`, sembunyikan semua form/tombol Create, Update, Delete, dan Mutasi Stok (mode read-only), karena aksi tulis hanya diizinkan untuk role `WAREHOUSE`.

SPESIFIKASI ENDPOINT AKTUAL:
- `GET /api/units` -> array `[{ "id": 1, "code": "gr", "name": "Gram" }]`
- `POST /api/units` -> body `{ "code": "gr", "name": "Gram" }` -> `201`
- `GET /api/items` -> array `[{ "id": 1, "sku": "RAW-AYAM-01", "name": "Daging Ayam", "item_type": "RAW", "usage_unit_id": 1, "purchase_unit_id": 2, "usage_unit": "gr", "purchase_unit": "kg", "conversion_ratio": "1000", "stock_qty": "2000", "moving_avg_cost": "40" }]`
  (Catatan: `conversion_ratio`, `stock_qty`, dan `moving_avg_cost` dikirim backend sebagai string decimal; konversi pakai `Number(...)` sebelum ditampilkan/dihitung).
- `POST /api/items` -> body `{ "sku": "...", "name": "...", "item_type": "RAW|WIP|COMP|MENU", "usage_unit_id": 1, "purchase_unit_id": 2, "conversion_ratio": 1000 }`
- `PUT /api/items/{id}` -> body sama dengan POST (tidak mengubah stok/moving_avg_cost)
- `DELETE /api/items/{id}` -> soft delete, response `{ "message": "bahan dinonaktifkan" }`
- `POST /api/inventory/movements` -> body `{ "item_id": 1, "move_type": "IN|OUT|WASTE", "qty_change": 2000, "unit_cost": 40 }` -> `201` `{ "message": "Mutasi stok tercatat", "item_id": 1, "balance_after": "2000" }`

FITUR UI YANG HARUS DIBUAT:
1. Alert container `<div id="inventory-alert"></div>` untuk pesan sukses/error.
2. Ringkasan singkat jumlah unit, item aktif, dan item stok menipis (`stock_qty <= 0`).
3. Bagian/Tab **Master Item & Stok**:
   - Pencarian berdasarkan nama/SKU dan filter `item_type` (`ALL`, `RAW`, `WIP`, `COMP`, `MENU`).
   - Tabel item: ID, SKU, Nama, Tipe (badge warna), Satuan Pakai/Beli, Rasio Konversi, Stok Saat Ini, Moving Avg Cost (`formatRupiah`), dan tombol aksi (Mutasi Cepat, Edit, Nonaktifkan).
   - Modal Tambah/Edit Item dengan dropdown `usage_unit_id` & `purchase_unit_id` dari `/api/units` (pastikan angka dikirim sebagai `Number`, bukan string).
4. Bagian/Tab **Mutasi Stok (`IN` / `OUT` / `WASTE`)**:
   - Form pilih Item (`item_id`), Jenis Mutasi (`IN`, `OUT`, `WASTE`), Jumlah Satuan Pakai (`qty_change`), dan `unit_cost` (per satuan pakai, tampil/aktif saat `IN`). Setelah sukses, refresh tabel item otomatis.
5. Bagian/Tab **Master Satuan (`Units`)**:
   - Tabel unit dan form tambah unit (`code`, `name`). Setelah sukses, refresh daftar unit & dropdown item.
````

---

## Bagian 2: SYARIF — `web/templates/recipes.html` (Recipe Builder & Kalkulasi HPP)

### 2.1 Daftar Lengkap Endpoint Aktual

| Method | Endpoint | Role Diizinkan | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/recipes` | `OWNER`, `KITCHEN`, `ADMIN` | Daftar seluruh header resep |
| `POST` | `/api/recipes` | `OWNER`, `KITCHEN` | Buat header resep baru (tanpa komponen) |
| `GET` | `/api/recipes/{id}` | `OWNER`, `KITCHEN`, `ADMIN` | Detail resep beserta array `components` |
| `POST` | `/api/recipes/{id}/components` | `OWNER`, `KITCHEN` | Tambah komponen BOM + auto-update `std_hpp` |
| `GET` | `/api/recipes/{id}/hpp` | `OWNER`, `KITCHEN`, `ADMIN` | Hitung & tampilkan rincian HPP bertingkat |

> [!CAUTION]
> 1. Berbeda dengan rancangan awal di `README.md`, `POST /api/recipes` pada kode aktual **hanya membuat header resep** (`output_item_id`, `recipe_name`, `batch_yield`). Komponen bahan ditambahkan melalui `POST /api/recipes/{id}/components`, dan kalkulasi HPP menggunakan `GET /api/recipes/{id}/hpp` (bukan `/calculate-hpp`).
> 2. Endpoint `GET /api/items` hanya mengizinkan `OWNER` & `WAREHOUSE` (role `KITCHEN` akan mendapat `403` jika memanggil `/api/items`). Oleh karena itu, pada form tambah resep & tambah komponen, **wajib sediakan input angka ID item (`output_item_id` dan `component_item_id`)**, dan hanya muat helper dropdown dari `GET /api/items` secara opsional jika `user.role === "OWNER"`.

#### Contoh JSON Request & Response Aktual

* **`POST /api/recipes`**
  * Request:
    ```json
    {
      "output_item_id": 3,
      "recipe_name": "Resep Paket Nasi Ayam",
      "batch_yield": 1
    }
    ```
  * Response `201 Created`:
    ```json
    {
      "id": 1,
      "output_item_id": 3,
      "output_item_name": "Paket Nasi Ayam",
      "recipe_name": "Resep Paket Nasi Ayam",
      "batch_yield": 1,
      "std_hpp": 0
    }
    ```
* **`GET /api/recipes`** → Response `200 OK`:
  ```json
  [
    {
      "id": 1,
      "output_item_id": 3,
      "output_item_name": "Paket Nasi Ayam",
      "recipe_name": "Resep Paket Nasi Ayam",
      "batch_yield": 1,
      "std_hpp": 10250
    }
  ]
  ```
* **`POST /api/recipes/{id}/components`** *(mendukung array `components` maupun single `component_item_id` + `qty_req`)*
  * Request:
    ```json
    {
      "components": [
        { "component_item_id": 1, "qty_req": 200 },
        { "component_item_id": 2, "qty_req": 150 }
      ]
    }
    ```
  * Response `201 Created`:
    ```json
    {
      "message": "komponen resep berhasil ditambahkan",
      "recipe_id": 1,
      "components": [
        {
          "id": 1,
          "recipe_id": 1,
          "component_item_id": 1,
          "component_name": "Daging Ayam",
          "component_type": "RAW",
          "usage_unit": "gr",
          "qty_req": 200,
          "moving_avg_cost": 40
        }
      ]
    }
    ```
* **`GET /api/recipes/{id}`** → Response `200 OK`:
  Header resep (`id`, `output_item_id`, `output_item_name`, `recipe_name`, `batch_yield`, `std_hpp`) ditambah array `components` seperti di atas.
* **`GET /api/recipes/{id}/hpp`** → Response `200 OK`:
  ```json
  {
    "recipe_id": 1,
    "output_item_id": 3,
    "recipe_name": "Resep Paket Nasi Ayam",
    "batch_yield": 1,
    "total_batch_cost": 10250,
    "std_hpp": 10250,
    "components": [
      {
        "component_item_id": 1,
        "component_name": "Daging Ayam",
        "component_type": "RAW",
        "usage_unit": "gr",
        "qty_req": 200,
        "unit_cost": 40,
        "subtotal_cost": 8000
      },
      {
        "component_item_id": 2,
        "component_name": "Beras Putih",
        "component_type": "RAW",
        "usage_unit": "gr",
        "qty_req": 150,
        "unit_cost": 15,
        "subtotal_cost": 2250
      }
    ]
  }
  ```

### 2.2 Checklist Fitur UI `recipes.html`
* [ ] Proteksi halaman dengan `requireAuth(["OWNER", "KITCHEN", "ADMIN"])` dan `renderLayout("recipes.html", "Resep & HPP")`.
* [ ] Daftar resep (`GET /api/recipes`) menampilkan `id`, `recipe_name`, `output_item_name` + `output_item_id`, `batch_yield`, dan `std_hpp` (`formatRupiah`), serta tombol "Detail & BOM" dan "Hitung HPP".
* [ ] Form **Buat Resep Baru** (`POST /api/recipes`) mengisi `output_item_id`, `recipe_name`, `batch_yield` (disembunyikan/disabled jika `user.role === "ADMIN"`).
* [ ] Panel/Modal **Detail Resep & Komponen BOM** (`GET /api/recipes/{id}`) yang menampilkan daftar komponen penyusun beserta `component_type`, `qty_req`, `usage_unit`, dan `moving_avg_cost`.
* [ ] Form dinamis (bisa tambah 1 atau banyak baris sekaligus) untuk **Tambah Komponen BOM** (`POST /api/recipes/{id}/components`) agar `std_hpp` langsung terhitung (disembunyikan jika `user.role === "ADMIN"`).
* [ ] Panel/Modal **Rincian Kalkulasi HPP Standar** (`GET /api/recipes/{id}/hpp`) menampilkan `total_batch_cost`, `batch_yield`, `std_hpp` per output, serta tabel breakdown `unit_cost` dan `subtotal_cost` per komponen.
* [ ] Jangan memanggil `GET /api/items` ketika `user.role !== "OWNER"` agar tidak memicu HTTP `403` (sediakan input ID item langsung dan tampilkan dropdown bantuan hanya untuk `OWNER`).

### 2.3 Prompt Siap Tempel untuk AI Agent (Syarif)

````text
Buatkan file `web/templates/recipes.html` untuk modul Recipe Builder & Kitchen Engine pada proyek Dapur Ibu ERP.

ATURAN WAJIB:
1. Gunakan struktur template `web/templates/_template_modul.html` (Bootstrap 5.3.3 CDN, Bootstrap Icons 1.11.3 CDN, `/static/css/style.css`, `/static/js/api.js`) dan letakkan seluruh UI di dalam `<div id="app-content">...</div>`.
2. Panggil `const user = requireAuth(["OWNER", "KITCHEN", "ADMIN"]);` dan `renderLayout("recipes.html", "Resep & HPP");` (jalankan logika fetch hanya jika `user && !user._forbidden`).
3. Gunakan helper `apiFetch()`, `formatRupiah()`, `formatNumber()`, `escapeHtml()`, dan `showAlert()` dari `/static/js/api.js`.
4. RBAC UI: Role `ADMIN` hanya boleh melihat daftar resep, detail resep, dan HPP (sembunyikan form Buat Resep dan Tambah Komponen). Role `OWNER` dan `KITCHEN` boleh membuat resep & menambah komponen.
5. PENTING: Endpoint `GET /api/items` hanya mengizinkan `OWNER` dan `WAREHOUSE` (jika `KITCHEN` atau `ADMIN` memanggilnya akan mendapat 403). Jadi untuk input `output_item_id` dan `component_item_id`, gunakan input angka `<input type="number">` secara langsung; Anda boleh memanggil `GET /api/items` hanya jika `user.role === "OWNER"` untuk mengisi `<datalist>` bantuan opsional.

SPESIFIKASI ENDPOINT AKTUAL:
- `GET /api/recipes` -> array `[{ "id": 1, "output_item_id": 3, "output_item_name": "Paket Nasi Ayam", "recipe_name": "Resep Paket Nasi Ayam", "batch_yield": 1, "std_hpp": 10250 }]`
- `POST /api/recipes` -> body `{ "output_item_id": 3, "recipe_name": "Resep Paket Nasi Ayam", "batch_yield": 1 }` -> `201`
- `GET /api/recipes/{id}` -> detail resep + array `components`: `[{ "id": 1, "recipe_id": 1, "component_item_id": 1, "component_name": "Daging Ayam", "component_type": "RAW", "usage_unit": "gr", "qty_req": 200, "moving_avg_cost": 40 }]`
- `POST /api/recipes/{id}/components` -> body `{ "components": [{ "component_item_id": 1, "qty_req": 200 }] }` -> `201` `{ "message": "...", "recipe_id": 1, "components": [...] }` (otomatis memperbarui `std_hpp`).
- `GET /api/recipes/{id}/hpp` -> `{ "recipe_id": 1, "output_item_id": 3, "recipe_name": "...", "batch_yield": 1, "total_batch_cost": 10250, "std_hpp": 10250, "components": [{ "component_item_id": 1, "component_name": "...", "component_type": "RAW", "usage_unit": "gr", "qty_req": 200, "unit_cost": 40, "subtotal_cost": 8000 }] }`

FITUR UI YANG HARUS DIBUAT:
1. Alert container `<div id="recipe-alert"></div>`.
2. Form Buat Header Resep Baru (`output_item_id`, `recipe_name`, `batch_yield`).
3. Tabel Daftar Resep (`GET /api/recipes`) dengan kolom ID, Nama Resep, Output Item, Batch Yield, Std HPP (`formatRupiah`), serta tombol "Detail & BOM" dan "Kalkulasi HPP".
4. Panel / Modal Detail Resep (`GET /api/recipes/{id}`):
   - Menampilkan info resep dan tabel komponen BOM saat ini.
   - Form dinamis tambah banyak komponen sekaligus (tombol "+ Baris Komponen" dan hapus baris) yang memanggil `POST /api/recipes/{id}/components`, lalu me-refresh detail & daftar resep.
5. Panel / Modal Rincian Kalkulasi HPP (`GET /api/recipes/{id}/hpp`):
   - Menampilkan Total Biaya Batch, Batch Yield, Std HPP per Output, dan tabel rincian `unit_cost` serta `subtotal_cost` setiap komponen.
````

---

## Bagian 3: FIKO — `web/templates/orders.html` (Order Management & Cutoff H-2)

### 3.1 Daftar Lengkap Endpoint Aktual

| Method | Endpoint | Role Diizinkan | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/orders` | `ADMIN`, `OWNER` | Daftar pesanan (`?status=&event_date=&q=&limit=`) |
| `POST` | `/api/orders` | `ADMIN` | Buat pesanan baru (`cutoff_date` otomatis H-1 00:00) |
| `GET` | `/api/orders/{id}` | `ADMIN`, `OWNER` | Detail pesanan beserta array `items` |
| `PUT` / `PATCH` | `/api/orders/{id}` | `ADMIN` *(+ `GuardOrderEditable`)* | Edit pesanan (ditolak `400` jika `LOCKED`/`DONE`/lewat cutoff) |
| `DELETE` | `/api/orders/{id}` | `ADMIN` *(+ `GuardOrderEditable`)* | Hapus pesanan (ditolak `400` jika `LOCKED`/`DONE`/lewat cutoff) |
| `GET` | `/api/orders/summary` | `ADMIN`, `OWNER`, `KITCHEN`, `WAREHOUSE` | Rekap porsi per menu (`?event_date=YYYY-MM-DD&status=`) |
| `POST` | `/api/cron/cutoff` | `ADMIN`, `OWNER` | Trigger manual penguncian pesanan yang jatuh tempo cutoff |

> [!CAUTION]
> 1. Response `GET /api/orders` berbentuk **objek** `{"total": ..., "data": [...]}` (ambil `res.data`), bukan array langsung!
> 2. Status pesanan di backend adalah `DRAFT`, `CONFIRMED`, `LOCKED`, `DONE` (tidak ada status `OPEN`). Gunakan field boolean `order.editable` dari response backend untuk menentukan apakah pesanan masih bisa diedit/dihapus atau terkunci.
> 3. `ADMIN` tidak diizinkan memanggil `GET /api/items`, tetapi **diizinkan** memanggil `GET /api/recipes`! Jadi untuk membantu pilihan menu di form buat/ubah pesanan, ambil daftar menu dari `GET /api/recipes` (`output_item_id` & `output_item_name`), ditambah fallback input angka `menu_item_id`.

#### Contoh JSON Request & Response Aktual

* **`POST /api/orders`** *(`order_num` opsional; `status` awal hanya `DRAFT` atau `CONFIRMED`)*
  * Request:
    ```json
    {
      "order_num": "ORD-20261130-001",
      "customer": "Bu Sari",
      "event_date": "2026-12-03",
      "status": "CONFIRMED",
      "items": [
        { "menu_item_id": 3, "portions": 50, "selling_price": 25000 }
      ]
    }
    ```
  * Response `201 Created`:
    ```json
    {
      "id": 1,
      "order_num": "ORD-20261130-001",
      "customer": "Bu Sari",
      "event_date": "2026-12-03",
      "cutoff_date": "2026-12-02T00:00:00+07:00",
      "status": "CONFIRMED",
      "locked_hpp_per_portion": 0,
      "total_portions": 50,
      "total_value": 1250000,
      "editable": true,
      "items": [
        {
          "id": 1,
          "order_id": 1,
          "menu_item_id": 3,
          "menu_name": "Paket Nasi Ayam",
          "portions": 50,
          "selling_price": 25000,
          "subtotal": 1250000
        }
      ]
    }
    ```
* **`GET /api/orders`** → Response `200 OK`:
  ```json
  {
    "total": 1,
    "data": [
      {
        "id": 1,
        "order_num": "ORD-20261130-001",
        "customer": "Bu Sari",
        "event_date": "2026-12-03",
        "cutoff_date": "2026-12-02T00:00:00+07:00",
        "status": "CONFIRMED",
        "locked_hpp_per_portion": 0,
        "total_portions": 50,
        "total_value": 1250000,
        "editable": true
      }
    ]
  }
  ```
* **`GET /api/orders/summary?event_date=2026-11-30`** → Response `200 OK`:
  ```json
  {
    "event_date": "2026-11-30",
    "total_orders": 1,
    "total_portions": 50,
    "total_value": 1250000,
    "menus": [
      {
        "menu_item_id": 3,
        "menu_name": "Paket Nasi Ayam",
        "total_portions": 50,
        "order_count": 1
      }
    ]
  }
  ```
* **`POST /api/cron/cutoff`** → Response `200 OK`:
  ```json
  {
    "message": "cutoff selesai dijalankan",
    "result": {
      "locked_count": 1,
      "orders": [
        {
          "order_id": 1,
          "order_num": "ORD-20261130-001",
          "event_date": "2026-11-30",
          "total_portions": 50,
          "locked_hpp_per_portion": 10250
        }
      ],
      "run_at": "2026-11-30T19:15:30+07:00"
    }
  }
  ```

### 3.2 Checklist Fitur UI `orders.html`
* [ ] Proteksi halaman dengan `requireAuth(["ADMIN", "OWNER"])` dan `renderLayout("orders.html", "Pesanan & Cutoff")`.
* [ ] Filter daftar pesanan (`status`, `event_date`, search `q`) memanggil `GET /api/orders` dan membaca `res.data`.
* [ ] Tabel pesanan menampilkan `order_num`, `customer`, `event_date`, `cutoff_date`, badge status (`DRAFT` / `CONFIRMED` / `LOCKED` / `DONE`), indikator `editable` (Editable vs Terkunci H-2), `total_portions`, `total_value`, dan `locked_hpp_per_portion`.
* [ ] Tombol Edit & Hapus otomatis nonaktif/tersembunyi jika `!order.editable` atau `user.role !== "ADMIN"`, plus menampilkan error jelas bila server menolak edit (`400 Bad Request`).
* [ ] Modal/Form **Buat & Edit Pesanan** (`POST /api/orders` dan `PUT /api/orders/{id}`) mendukung banyak baris menu (`menu_item_id`, `portions`, `selling_price`), dibantu daftar menu dari `GET /api/recipes`.
* [ ] Panel **Rekap Harian** (`GET /api/orders/summary?event_date=...`) menampilkan total porsi per menu.
* [ ] Tombol **Jalankan Cutoff Manual (H-2)** (`POST /api/cron/cutoff`) untuk `ADMIN`/`OWNER` dengan konfirmasi dan menampilkan jumlah pesanan yang dikunci beserta snapshot HPP-nya.

### 3.3 Prompt Siap Tempel untuk AI Agent (Fiko)

````text
Buatkan file `web/templates/orders.html` untuk modul Order Management & Automasi Cutoff H-2 pada proyek Dapur Ibu ERP.

ATURAN WAJIB:
1. Gunakan struktur template `web/templates/_template_modul.html` (Bootstrap 5.3.3 CDN, Bootstrap Icons 1.11.3 CDN, `/static/css/style.css`, `/static/js/api.js`) dan letakkan seluruh UI di dalam `<div id="app-content">...</div>`.
2. Panggil `const user = requireAuth(["ADMIN", "OWNER"]);` dan `renderLayout("orders.html", "Pesanan & Cutoff");` (jalankan logika fetch hanya jika `user && !user._forbidden`).
3. Gunakan helper `apiFetch()`, `formatRupiah()`, `formatNumber()`, `escapeHtml()`, dan `showAlert()` dari `/static/js/api.js`.
4. RBAC UI: Hanya role `ADMIN` yang boleh membuat, mengubah, atau menghapus pesanan (sembunyikan form/tombol Create/Edit/Delete jika `user.role === "OWNER"`). Tombol `POST /api/cron/cutoff` boleh untuk `ADMIN` dan `OWNER`.
5. PENTING: `GET /api/orders` mengembalikan objek `{ "total": 1, "data": [...] }`, BUKAN array langsung. Status pesanan di database adalah `DRAFT`, `CONFIRMED`, `LOCKED`, `DONE` (tidak ada `OPEN`), dan gunakan boolean `order.editable` untuk menandai pesanan yang masih bisa diedit vs terkunci. Untuk daftar pilihan menu di form, panggil `GET /api/recipes` (memakai `output_item_id` & `output_item_name`) plus fallback input angka `menu_item_id` (jangan panggil `GET /api/items` karena `ADMIN` mendapat 403).

SPESIFIKASI ENDPOINT AKTUAL:
- `GET /api/orders?status=&event_date=&q=&limit=50` -> `{ "total": 1, "data": [{ "id": 1, "order_num": "ORD-...", "customer": "Bu Sari", "event_date": "2026-12-03", "cutoff_date": "2026-12-02T00:00:00+07:00", "status": "CONFIRMED", "locked_hpp_per_portion": 0, "total_portions": 50, "total_value": 1250000, "editable": true }] }`
- `POST /api/orders` -> body `{ "order_num": "opsional", "customer": "Bu Sari", "event_date": "YYYY-MM-DD", "status": "DRAFT|CONFIRMED", "items": [{ "menu_item_id": 3, "portions": 50, "selling_price": 25000 }] }` -> `201`
- `GET /api/orders/{id}` -> detail order beserta array `items`
- `PUT /api/orders/{id}` -> body `{ "customer": "...", "event_date": "YYYY-MM-DD", "status": "DRAFT|CONFIRMED", "items": [...] }` -> `200` (atau `400` jika `LOCKED`/`DONE`/lewat cutoff)
- `DELETE /api/orders/{id}` -> `200` `{ "message": "pesanan berhasil dihapus" }`
- `GET /api/orders/summary?event_date=YYYY-MM-DD` -> `{ "event_date": "...", "total_orders": 1, "total_portions": 50, "total_value": 1250000, "menus": [{ "menu_item_id": 3, "menu_name": "Paket Nasi Ayam", "total_portions": 50, "order_count": 1 }] }`
- `POST /api/cron/cutoff` -> `{ "message": "cutoff selesai dijalankan", "result": { "locked_count": 1, "orders": [...], "run_at": "..." } }`

FITUR UI YANG HARUS DIBUAT:
1. Alert container `<div id="order-alert"></div>`.
2. Toolbar atas: filter `status` (`ALL`, `DRAFT`, `CONFIRMED`, `LOCKED`, `DONE`), filter `event_date`, pencarian `q`, dan tombol merah/amber **"Picu Cutoff Manual (H-2)"** (`POST /api/cron/cutoff`).
3. Tabel Daftar Pesanan: Nomor Order, Customer, Tanggal Acara, Batas Cutoff (`cutoff_date`), Badge Status (`DRAFT`/`CONFIRMED`/`LOCKED`/`DONE`), Status Kunci (`order.editable ? "Bisa Diedit" : "Terkunci H-2"`), Total Porsi, Total Nilai, Snapshot HPP, serta tombol Detail, Edit, dan Hapus (tombol Edit & Hapus disabled jika `!order.editable`).
4. Modal Detail Pesanan (`GET /api/orders/{id}`) & Modal/Form Tambah/Edit Pesanan dengan baris dinamis menu (`menu_item_id`, `portions`, `selling_price`).
5. Panel Rekap Harian (`GET /api/orders/summary?event_date=...`) dengan input pilih tanggal untuk melihat total porsi per menu.
````

---

## Bagian 4: LEO — `web/templates/mrp.html` (MRP Exploding BOM, Daftar Belanja & Pembelian)

### 4.1 Daftar Lengkap Endpoint Aktual

| Method | Endpoint | Role Diizinkan | Keterangan |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/mrp/explode` | `OWNER`, `WAREHOUSE` | Exploding BOM dari pesanan `LOCKED` & simpan daftar belanja |
| `GET` | `/api/mrp/production-runs` | `OWNER`, `WAREHOUSE`, `KITCHEN` | Riwayat jadwal produksi (`PLANNED` / `DONE`) |
| `GET` | `/api/mrp/shopping-lists` | `OWNER`, `WAREHOUSE` | Daftar belanja untuk `?production_run_id={id}` |
| `POST` | `/api/purchases` | `OWNER`, `WAREHOUSE` | Catat nota pembelian + mutasi stok `IN` & Moving Avg otomatis |
| `GET` | `/api/purchases` | `OWNER`, `WAREHOUSE` | Riwayat nota pembelian (100 terbaru) |

> [!NOTE]
> * Tidak ada endpoint *receive PO* terpisah: memanggil `POST /api/purchases` langsung menyimpan nota pembelian, mengonversi `qty_purchase_unit × conversion_ratio`, menambah `stock_qty` item, memperbarui `moving_avg_cost`, serta mencatat `material_price_logs` dan `stock_movements` (`IN`) dalam 1 transaksi.
> * Untuk dropdown pilih item bahan baku (`RAW`) di form pembelian, `OWNER` dan `WAREHOUSE` boleh memanggil `GET /api/items` (filter `item_type === "RAW"`).
> * Jika login sebagai `KITCHEN`, role tersebut hanya diizinkan membaca `GET /api/mrp/production-runs` — sembunyikan form Explode BOM, Shopping List, dan Pembelian agar tidak terkena `403`.

#### Contoh JSON Request & Response Aktual

* **`POST /api/mrp/explode`**
  * Request:
    ```json
    {
      "production_date": "2026-11-30",
      "apply_buffer": false
    }
    ```
  * Response `200 OK` *(catatan: mengembalikan `422` jika belum ada pesanan berstatus `LOCKED` pada tanggal tersebut)*:
    ```json
    {
      "production_run_id": 1,
      "production_date": "2026-11-30",
      "locked_order_count": 1,
      "menu_demand": { "3": 50 },
      "buffer_applied": false,
      "skipped_stock_cukup": 0,
      "shopping_list": [
        {
          "production_run_id": 1,
          "raw_item_id": 1,
          "raw_item_name": "Daging Ayam",
          "gross_req": 10000,
          "stock_on_hand": 2000,
          "net_req": 8000,
          "purchase_qty_rounded": 8,
          "purchase_unit": "kg"
        }
      ]
    }
    ```
* **`GET /api/mrp/production-runs`** → Response `200 OK`:
  ```json
  [
    { "id": 1, "production_date": "2026-11-30", "status": "PLANNED" }
  ]
  ```
* **`GET /api/mrp/shopping-lists?production_run_id=1`** → Response `200 OK`:
  ```json
  [
    {
      "id": 1,
      "production_run_id": 1,
      "raw_item_id": 1,
      "raw_item_name": "Daging Ayam",
      "gross_req": 10000,
      "stock_on_hand": 2000,
      "net_req": 8000,
      "purchase_qty_rounded": 8,
      "purchase_unit": "kg"
    }
  ]
  ```
* **`POST /api/purchases`**
  * Request:
    ```json
    {
      "invoice_no": "INV-20261130-001",
      "supplier": "Pasar Induk",
      "purchase_date": "2026-11-30",
      "items": [
        { "item_id": 1, "qty_purchase_unit": 8, "unit_price": 45000 }
      ]
    }
    ```
  * Response `201 Created`:
    ```json
    {
      "id": 1,
      "invoice_no": "INV-20261130-001",
      "supplier": "Pasar Induk",
      "purchase_date": "2026-11-30",
      "total_amount": 360000,
      "lines": [
        {
          "item_id": 1,
          "qty_usage_unit": 8000,
          "cost_per_usage_unit": 45,
          "old_moving_avg_cost": 40,
          "new_moving_avg_cost": 44,
          "stock_after": 10000
        }
      ]
    }
    ```
* **`GET /api/purchases`** → Response `200 OK`:
  ```json
  [
    {
      "id": 1,
      "invoice_no": "INV-20261130-001",
      "supplier": "Pasar Induk",
      "purchase_date": "2026-11-30",
      "total_amount": 360000
    }
  ]
  ```

### 4.2 Checklist Fitur UI `mrp.html`
* [ ] Proteksi halaman dengan `requireAuth(["OWNER", "WAREHOUSE", "KITCHEN"])` dan `renderLayout("mrp.html", "MRP & Pembelian")`.
* [ ] Form **Jalankan Exploding BOM** (`POST /api/mrp/explode`) dengan input `production_date` dan checkbox `apply_buffer` (Buffer 5%), menampilkan ringkasan `locked_order_count`, `skipped_stock_cukup`, dan daftar belanja hasil explode.
* [ ] Tabel **Riwayat Production Runs** (`GET /api/mrp/production-runs`) dengan tombol "Lihat Daftar Belanja" per baris yang memanggil `GET /api/mrp/shopping-lists?production_run_id={id}`.
* [ ] Tabel **Daftar Belanja (Shopping List)** menampilkan `raw_item_name`, `gross_req`, `stock_on_hand`, `net_req`, serta `purchase_qty_rounded` + `purchase_unit`, disertai tombol cepat **"Salin ke Form Belanja"** untuk mengisi baris nota pembelian otomatis.
* [ ] Form **Catat Nota Pembelian** (`POST /api/purchases`) dengan `invoice_no`, `supplier`, `purchase_date`, dan daftar baris item (`item_id` dari dropdown `RAW` `GET /api/items`, `qty_purchase_unit`, `unit_price`), lalu menampilkan rincian perubahan `old_moving_avg_cost` → `new_moving_avg_cost` dan `stock_after` setelah berhasil.
* [ ] Tabel **Riwayat Pembelian** (`GET /api/purchases`).
* [ ] **RBAC UI:** Jika `user.role === "KITCHEN"`, hanya tampilkan panel **Riwayat Production Runs** dan sembunyikan tab/form Explode BOM, Shopping List, dan Pembelian.

### 4.3 Prompt Siap Tempel untuk AI Agent (Leo)

````text
Buatkan file `web/templates/mrp.html` untuk modul MRP Engine, Daftar Belanja & Pembelian pada proyek Dapur Ibu ERP.

ATURAN WAJIB:
1. Gunakan struktur template `web/templates/_template_modul.html` (Bootstrap 5.3.3 CDN, Bootstrap Icons 1.11.3 CDN, `/static/css/style.css`, `/static/js/api.js`) dan letakkan seluruh UI di dalam `<div id="app-content">...</div>`.
2. Panggil `const user = requireAuth(["OWNER", "WAREHOUSE", "KITCHEN"]);` dan `renderLayout("mrp.html", "MRP & Pembelian");` (jalankan logika fetch hanya jika `user && !user._forbidden`).
3. Gunakan helper `apiFetch()`, `formatRupiah()`, `formatNumber()`, `escapeHtml()`, dan `showAlert()` dari `/static/js/api.js`.
4. RBAC UI: Jika `user.role === "KITCHEN"`, hanya tampilkan tabel `GET /api/mrp/production-runs` (sembunyikan form Explode BOM, Shopping List, dan Pembelian karena endpoint tersebut hanya untuk `OWNER` & `WAREHOUSE`).
5. Tidak ada endpoint receive PO terpisah; `POST /api/purchases` langsung menambah stok & memperbarui moving average item. Untuk pilihan bahan `RAW`, ambil dari `GET /api/items` (filter `item_type === "RAW"`) ketika role `OWNER`/`WAREHOUSE`.

SPESIFIKASI ENDPOINT AKTUAL:
- `POST /api/mrp/explode` -> body `{ "production_date": "YYYY-MM-DD", "apply_buffer": false }` -> `200` `{ "production_run_id": 1, "production_date": "...", "locked_order_count": 1, "menu_demand": {"3": 50}, "buffer_applied": false, "skipped_stock_cukup": 0, "shopping_list": [...] }`
- `GET /api/mrp/production-runs` -> array `[{ "id": 1, "production_date": "2026-11-30", "status": "PLANNED" }]`
- `GET /api/mrp/shopping-lists?production_run_id=1` -> array `[{ "id": 1, "production_run_id": 1, "raw_item_id": 1, "raw_item_name": "Daging Ayam", "gross_req": 10000, "stock_on_hand": 2000, "net_req": 8000, "purchase_qty_rounded": 8, "purchase_unit": "kg" }]`
- `POST /api/purchases` -> body `{ "invoice_no": "INV-001", "supplier": "Pasar Induk", "purchase_date": "YYYY-MM-DD", "items": [{ "item_id": 1, "qty_purchase_unit": 8, "unit_price": 45000 }] }` -> `201` `{ "id": 1, "invoice_no": "...", "supplier": "...", "purchase_date": "...", "total_amount": 360000, "lines": [{ "item_id": 1, "qty_usage_unit": 8000, "cost_per_usage_unit": 45, "old_moving_avg_cost": 40, "new_moving_avg_cost": 44, "stock_after": 10000 }] }`
- `GET /api/purchases` -> array `[{ "id": 1, "invoice_no": "...", "supplier": "...", "purchase_date": "...", "total_amount": 360000 }]`

FITUR UI YANG HARUS DIBUAT:
1. Alert container `<div id="mrp-alert"></div>`.
2. Panel **Explode BOM**: input `production_date` (default hari ini), checkbox `apply_buffer` (+5%), tombol "Hitung Kebutuhan Bahan", dan ringkasan hasil (`locked_order_count`, `skipped_stock_cukup`).
3. Panel **Jadwal Produksi (`production_runs`) & Daftar Belanja (`shopping_lists`)**:
   - Tabel daftar production runs dengan tombol "Buka Daftar Belanja" yang memuat `GET /api/mrp/shopping-lists?production_run_id={id}`.
   - Tabel shopping list menampilkan kebutuhan kotor, stok gudang, kebutuhan bersih, dan jumlah beli bulat (`purchase_qty_rounded` + `purchase_unit`), plus tombol "Buat Nota dari Daftar Ini" yang otomatis mengisi baris item di form Pembelian.
4. Panel **Catat Pembelian Pasar (`POST /api/purchases`) & Riwayat Pembelian (`GET /api/purchases`)**:
   - Form invoice (`invoice_no`, `supplier`, `purchase_date`) dengan baris item dinamis (`item_id` dropdown bahan `RAW`, `qty_purchase_unit`, `unit_price`), menampilkan estimasi total dan hasil perubahan moving average (`old_moving_avg_cost` -> `new_moving_avg_cost`) serta `stock_after` setelah submit.
   - Tabel riwayat pembelian dari `GET /api/purchases`.
````
