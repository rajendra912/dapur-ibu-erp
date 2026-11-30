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
Salin struktur dasar dari `web/templates/_template_modul.html`. Seluruh layout (Bootstrap 5.3.3 CDN, Bootstrap Icons 1.11.3 CDN, Google Fonts `Inter` & `JetBrains Mono`, sidebar terang monokrom berbasis role, topbar, dan tombol Logout) sudah ditangani otomatis oleh `web/static/js/api.js` dan `web/static/css/style.css`.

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
  * `statusPillHtml(label, variant)` → merender `<span class="status-pill ...">` dengan titik indikator `6px` (`variant`: `"success"`, `"warning"`, `"danger"`, `"info"`, `"neutral"`)
  * `escapeHtml(str)` → sanitasi teks sebelum dimasukkan ke `innerHTML`
  * `showAlert(containerId, message, type = "danger")` → menampilkan Bootstrap alert (`success`, `danger`, `warning`, `info`)

### 4. Standar UI & Sistem Desain (Shopify Polaris / Stripe / Refactoring UI)
Seluruh halaman tim wajib mengikuti sistem desain di `web/static/css/style.css` agar tampil bersih, profesional, dan seragam:
1. **Dilarang memakai emoji** di judul, tombol, label, atau pesan UI. Gunakan Bootstrap Icons secara hemat bila perlu.
2. **Dilarang membuat kotak ikon warna-warni di kartu KPI.** Gunakan komponen standar `.stat-card`:
   ```html
   <div class="stat-card">
     <div class="stat-label">Total Item Aktif</div>
     <div class="stat-value num">24</div>
     <div class="stat-sub">Item berstatus aktif di gudang</div>
   </div>
   ```
3. **Permukaan & Hairline Border:** Gunakan `.card-erp` (`background: #FFFFFF`, `border: 1px solid #E2E5E9`, tanpa shadow tebal) untuk membungkus form dan tabel.
4. **Angka & Uang (`.num`):** Wajib tambahkan class `.num` (`JetBrains Mono`, `tabular-nums`) dan rata kanan (`text-end`) untuk seluruh kolom angka, stok, rasio, dan Rupiah.
5. **Status Pill (`.status-pill`):** Jangan memakai Bootstrap `.badge` warna-warni yang mencolok. Gunakan `.status-pill` atau `statusPillHtml(label, variant)` (`is-success`, `is-warning`, `is-danger`, `is-info`, atau default netral).
6. **CTA Utama:** Gunakan `.btn-primary` (otomatis berwarna Deep Teal `--brand: #0F766E`) hanya untuk tombol aksi utama di halaman/form; aksi sekunder gunakan `.btn-outline-secondary`.
7. **Minimalis & Bebas Inline Style:** Jangan menulis `style="..."` di tag HTML maupun membungkus elemen dengan `<div>` berlapis yang tidak perlu.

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
* [ ] Kartu KPI memakai `.stat-card` (`.stat-label`, `.stat-value.num`, `.stat-sub`) tanpa kotak ikon warna-warni.
* [ ] Tab/bagian **Master Barang (Items)**: filter pencarian/tipe (`RAW`, `WIP`, `COMP`, `MENU`), tabel dalam `.card-erp` dengan `.status-pill` untuk `item_type`/status stok serta `.num` untuk stok, rasio, dan `moving_avg_cost` (`formatRupiah`).
* [ ] Modal/Form **Tambah & Edit Item** (`POST /api/items` dan `PUT /api/items/{id}`) dengan dropdown `usage_unit_id` & `purchase_unit_id` dari `GET /api/units`, serta tombol **Nonaktifkan** (`DELETE /api/items/{id}`).
* [ ] Form/Modal **Mutasi Stok** (`POST /api/inventory/movements`) memilih `item_id`, `move_type` (`IN`, `OUT`, `WASTE`), `qty_change`, dan `unit_cost` (aktif saat `move_type === "IN"`), lalu auto-refresh daftar item.
* [ ] Tab/bagian **Master Satuan (Units)**: tabel daftar satuan (`id`, `code`, `name`) + form tambah satuan (`POST /api/units`).
* [ ] **RBAC UI:** Jika `user.role === "OWNER"`, sembunyikan/nonaktifkan seluruh form dan tombol tulis/ubah/hapus (mode baca).

### 1.3 Prompt Siap Tempel untuk AI Agent (Dzaki)

````text
Buatkan file `web/templates/inventory.html` untuk modul Warehouse & Master Data pada proyek Dapur Ibu ERP dengan desain minimalis bergaya Shopify Polaris / Stripe Dashboard / Refactoring UI.

ATURAN WAJIB:
1. Gunakan struktur `web/templates/_template_modul.html` (Bootstrap 5.3.3 CDN, Bootstrap Icons 1.11.3 CDN, `/static/css/style.css`, `/static/js/api.js`) dan letakkan seluruh UI di dalam `<div id="app-content">...</div>` tanpa wrapper berlebih dan tanpa inline `style="..."`.
2. Panggil `const user = requireAuth(["OWNER", "WAREHOUSE"]);` dan `renderLayout("inventory.html", "Gudang & Master Bahan");` (jalankan logika fetch hanya jika `user && !user._forbidden`).
3. Gunakan helper `apiFetch()`, `formatRupiah()`, `formatNumber()`, `statusPillHtml()`, `escapeHtml()`, dan `showAlert()` dari `/static/js/api.js`. Jangan menulis `fetch()` manual.
4. ATURAN DESAIN UI (WAJIB):
   - Dilarang memakai emoji di mana pun.
   - Kartu KPI wajib memakai class `.stat-card` dengan `.stat-label`, `.stat-value.num`, dan `.stat-sub` (DILARANG membuat kotak ikon warna-warni).
   - Gunakan `.card-erp` (hairline border `1px solid #E2E5E9`) untuk panel & tabel, `.num` pada seluruh kolom angka/stok/rasio/Rupiah (`text-end num`), `.status-pill` via `statusPillHtml(...)` untuk tipe item dan status stok (`AMAN` -> `success`, `MENIPIS` -> `warning`, `HABIS` -> `danger`), serta `.btn-primary` hanya untuk tombol CTA utama dan `.btn-outline-secondary` untuk tombol aksi sekunder.
5. Jika `user.role === "OWNER"`, sembunyikan semua form/tombol Create, Update, Delete, dan Mutasi Stok (mode read-only), karena aksi tulis hanya diizinkan untuk `WAREHOUSE`.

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
1. Alert container `<div id="inventory-alert"></div>`.
2. 3 kartu KPI `.stat-card`: Total Item Aktif, Bahan Stok Menipis (`RAW` <= 1000), dan Total Satuan.
3. Bagian/Tab **Master Item & Stok**:
   - Pencarian berdasarkan nama/SKU dan filter `item_type` (`ALL`, `RAW`, `WIP`, `COMP`, `MENU`).
   - Tabel di dalam `.card-erp`: SKU, Nama, Tipe (`.status-pill`), Satuan Pakai/Beli, Rasio (`.num`), Stok (`.num`), Moving Avg Cost (`formatRupiah` + `.num`), Status Stok (`.status-pill`), dan tombol aksi (Mutasi, Edit, Nonaktifkan).
   - Modal Tambah/Edit Item dengan dropdown `usage_unit_id` & `purchase_unit_id` dari `/api/units` (kirim angka sebagai `Number`).
4. Bagian/Tab **Mutasi Stok (`IN` / `OUT` / `WASTE`)**:
   - Form pilih Item (`item_id`), Jenis Mutasi (`IN`, `OUT`, `WASTE`), Jumlah Satuan Pakai (`qty_change`), dan `unit_cost` (tampil/aktif saat `IN`), lalu refresh tabel item otomatis.
5. Bagian/Tab **Master Satuan (`Units`)**:
   - Tabel unit dan form tambah unit (`code`, `name`), lalu refresh daftar unit & dropdown item.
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
* [ ] Daftar resep (`GET /api/recipes`) di dalam `.card-erp` dengan `.num` untuk ID, `batch_yield`, dan `std_hpp` (`formatRupiah`), serta `.status-pill` untuk status HPP.
* [ ] Form **Buat Resep Baru** (`POST /api/recipes`) mengisi `output_item_id`, `recipe_name`, `batch_yield` (disembunyikan jika `user.role === "ADMIN"`).
* [ ] Panel/Modal **Detail Resep & Komponen BOM** (`GET /api/recipes/{id}`) menampilkan komponen dengan `.status-pill` untuk `component_type` dan `.num` untuk `qty_req` & `moving_avg_cost`.
* [ ] Form dinamis untuk **Tambah Komponen BOM** (`POST /api/recipes/{id}/components`) agar `std_hpp` langsung terhitung (disembunyikan jika `user.role === "ADMIN"`).
* [ ] Panel/Modal **Rincian Kalkulasi HPP Standar** (`GET /api/recipes/{id}/hpp`) menampilkan `.stat-card` untuk `total_batch_cost`, `batch_yield`, dan `std_hpp` per output, serta tabel breakdown `.num`.
* [ ] Jangan memanggil `GET /api/items` ketika `user.role !== "OWNER"` agar tidak memicu HTTP `403`.

### 2.3 Prompt Siap Tempel untuk AI Agent (Syarif)

````text
Buatkan file `web/templates/recipes.html` untuk modul Recipe Builder & Kitchen Engine pada proyek Dapur Ibu ERP dengan desain minimalis bergaya Shopify Polaris / Stripe Dashboard / Refactoring UI.

ATURAN WAJIB:
1. Gunakan struktur `web/templates/_template_modul.html` (Bootstrap 5.3.3 CDN, Bootstrap Icons 1.11.3 CDN, `/static/css/style.css`, `/static/js/api.js`) dan letakkan seluruh UI di dalam `<div id="app-content">...</div>` tanpa wrapper berlebih dan tanpa inline `style="..."`.
2. Panggil `const user = requireAuth(["OWNER", "KITCHEN", "ADMIN"]);` dan `renderLayout("recipes.html", "Resep & HPP");` (jalankan logika fetch hanya jika `user && !user._forbidden`).
3. Gunakan helper `apiFetch()`, `formatRupiah()`, `formatNumber()`, `statusPillHtml()`, `escapeHtml()`, dan `showAlert()` dari `/static/js/api.js`. Jangan menulis `fetch()` manual.
4. ATURAN DESAIN UI (WAJIB):
   - Dilarang memakai emoji di mana pun.
   - Ringkasan KPI/HPP wajib memakai class `.stat-card` (`.stat-label`, `.stat-value.num`, `.stat-sub`) tanpa kotak ikon warna-warni.
   - Gunakan `.card-erp` (hairline border `1px solid #E2E5E9`) untuk panel & tabel, `.num` pada seluruh angka/yield/qty/HPP (`text-end num`), `.status-pill` via `statusPillHtml(...)` untuk `component_type` & status HPP, serta `.btn-primary` hanya untuk tombol CTA utama.
5. RBAC UI: Role `ADMIN` hanya boleh melihat daftar resep, detail resep, dan HPP (sembunyikan form Buat Resep dan Tambah Komponen). Role `OWNER` dan `KITCHEN` boleh membuat resep & menambah komponen.
6. PENTING: Endpoint `GET /api/items` hanya mengizinkan `OWNER` dan `WAREHOUSE` (`KITCHEN` atau `ADMIN` akan mendapat 403). Gunakan input angka `<input type="number">` langsung untuk `output_item_id` dan `component_item_id`; panggil `GET /api/items` hanya jika `user.role === "OWNER"` untuk mengisi `<datalist>` bantuan opsional.

SPESIFIKASI ENDPOINT AKTUAL:
- `GET /api/recipes` -> array `[{ "id": 1, "output_item_id": 3, "output_item_name": "Paket Nasi Ayam", "recipe_name": "Resep Paket Nasi Ayam", "batch_yield": 1, "std_hpp": 10250 }]`
- `POST /api/recipes` -> body `{ "output_item_id": 3, "recipe_name": "Resep Paket Nasi Ayam", "batch_yield": 1 }` -> `201`
- `GET /api/recipes/{id}` -> detail resep + array `components`: `[{ "id": 1, "recipe_id": 1, "component_item_id": 1, "component_name": "Daging Ayam", "component_type": "RAW", "usage_unit": "gr", "qty_req": 200, "moving_avg_cost": 40 }]`
- `POST /api/recipes/{id}/components` -> body `{ "components": [{ "component_item_id": 1, "qty_req": 200 }] }` -> `201` `{ "message": "...", "recipe_id": 1, "components": [...] }` (otomatis memperbarui `std_hpp`).
- `GET /api/recipes/{id}/hpp` -> `{ "recipe_id": 1, "output_item_id": 3, "recipe_name": "...", "batch_yield": 1, "total_batch_cost": 10250, "std_hpp": 10250, "components": [{ "component_item_id": 1, "component_name": "...", "component_type": "RAW", "usage_unit": "gr", "qty_req": 200, "unit_cost": 40, "subtotal_cost": 8000 }] }`

FITUR UI YANG HARUS DIBUAT:
1. Alert container `<div id="recipe-alert"></div>`.
2. Form Buat Header Resep Baru dalam `.card-erp` (`output_item_id`, `recipe_name`, `batch_yield`).
3. Tabel Daftar Resep dalam `.card-erp` (`GET /api/recipes`): ID (`.num`), Nama Resep, Output Item, Batch Yield (`.num`), Std HPP (`formatRupiah` + `.num`), Status HPP (`.status-pill`), serta tombol "Detail & BOM" dan "Hitung HPP".
4. Panel / Modal Detail Resep (`GET /api/recipes/{id}`): tabel komponen BOM + form dinamis tambah banyak baris komponen sekaligus (`POST /api/recipes/{id}/components`), lalu refresh detail & daftar resep.
5. Panel / Modal Rincian Kalkulasi HPP (`GET /api/recipes/{id}/hpp`): tampilkan 3 `.stat-card` ringkas (Total Biaya Batch, Batch Yield, Std HPP per Output) dan tabel breakdown `unit_cost` serta `subtotal_cost` (`.num`).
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
* [ ] Tabel pesanan di `.card-erp` menampilkan `order_num`, `customer`, `event_date`, `cutoff_date`, `.status-pill` untuk status (`DRAFT` / `CONFIRMED` / `LOCKED` / `DONE`) dan kunci (`EDITABLE` / `TERKUNCI`), serta `.num` untuk `total_portions`, `total_value`, dan `locked_hpp_per_portion`.
* [ ] Tombol Edit & Hapus otomatis nonaktif/tersembunyi jika `!order.editable` atau `user.role !== "ADMIN"`.
* [ ] Modal/Form **Buat & Edit Pesanan** (`POST /api/orders` dan `PUT /api/orders/{id}`) mendukung banyak baris menu (`menu_item_id`, `portions`, `selling_price`), dibantu daftar menu dari `GET /api/recipes`.
* [ ] Panel **Rekap Harian** (`GET /api/orders/summary?event_date=...`) memakai `.stat-card` dan tabel `.card-erp`.
* [ ] Tombol **Picu Cutoff Manual (H-2)** (`POST /api/cron/cutoff`) untuk `ADMIN`/`OWNER` dengan konfirmasi dan menampilkan jumlah pesanan yang dikunci beserta snapshot HPP-nya.

### 3.3 Prompt Siap Tempel untuk AI Agent (Fiko)

````text
Buatkan file `web/templates/orders.html` untuk modul Order Management & Automasi Cutoff H-2 pada proyek Dapur Ibu ERP dengan desain minimalis bergaya Shopify Polaris / Stripe Dashboard / Refactoring UI.

ATURAN WAJIB:
1. Gunakan struktur `web/templates/_template_modul.html` (Bootstrap 5.3.3 CDN, Bootstrap Icons 1.11.3 CDN, `/static/css/style.css`, `/static/js/api.js`) dan letakkan seluruh UI di dalam `<div id="app-content">...</div>` tanpa wrapper berlebih dan tanpa inline `style="..."`.
2. Panggil `const user = requireAuth(["ADMIN", "OWNER"]);` dan `renderLayout("orders.html", "Pesanan & Cutoff");` (jalankan logika fetch hanya jika `user && !user._forbidden`).
3. Gunakan helper `apiFetch()`, `formatRupiah()`, `formatNumber()`, `statusPillHtml()`, `escapeHtml()`, dan `showAlert()` dari `/static/js/api.js`. Jangan menulis `fetch()` manual.
4. ATURAN DESAIN UI (WAJIB):
   - Dilarang memakai emoji di mana pun.
   - Ringkasan KPI wajib memakai class `.stat-card` (`.stat-label`, `.stat-value.num`, `.stat-sub`) tanpa kotak ikon warna-warni.
   - Gunakan `.card-erp` (hairline border `1px solid #E2E5E9`) untuk panel & tabel, `.num` pada nomor order/porsi/nominal/HPP, `.status-pill` via `statusPillHtml(...)` untuk status (`DRAFT` -> `neutral`, `CONFIRMED` -> `info`, `LOCKED` -> `warning`, `DONE` -> `success`) dan indikator kunci (`EDITABLE` -> `success`, `TERKUNCI H-2` -> `danger`), serta `.btn-primary` untuk CTA utama.
5. RBAC UI: Hanya role `ADMIN` yang boleh membuat, mengubah, atau menghapus pesanan (sembunyikan form/tombol Create/Edit/Delete jika `user.role === "OWNER"`). Tombol `POST /api/cron/cutoff` boleh untuk `ADMIN` dan `OWNER`.
6. PENTING: `GET /api/orders` mengembalikan objek `{ "total": 1, "data": [...] }`, BUKAN array langsung. Status pesanan di database adalah `DRAFT`, `CONFIRMED`, `LOCKED`, `DONE` (tidak ada `OPEN`), dan gunakan boolean `order.editable` untuk menandai pesanan yang bisa diedit vs terkunci. Untuk pilihan menu di form, panggil `GET /api/recipes` (memakai `output_item_id` & `output_item_name`) plus fallback input angka `menu_item_id` (jangan panggil `GET /api/items` karena `ADMIN` mendapat 403).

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
2. Toolbar atas dalam `.card-erp`: filter `status` (`ALL`, `DRAFT`, `CONFIRMED`, `LOCKED`, `DONE`), filter `event_date`, pencarian `q`, tombol **"Tambah Pesanan"** (`.btn-primary`, khusus `ADMIN`), dan tombol **"Picu Cutoff Manual (H-2)"** (`.btn-outline-danger`).
3. Tabel Daftar Pesanan dalam `.card-erp`: Nomor Order (`.num`), Customer, Tanggal Acara (`.num`), Batas Cutoff (`.num`), Status (`.status-pill`), Kunci H-2 (`.status-pill`), Total Porsi (`.num`), Total Nilai (`.num`), Snapshot HPP (`.num`), serta tombol Detail, Edit, dan Hapus (disabled jika `!order.editable`).
4. Modal Detail Pesanan (`GET /api/orders/{id}`) & Modal Tambah/Edit Pesanan dengan baris dinamis menu (`menu_item_id`, `portions`, `selling_price`).
5. Panel Rekap Harian (`GET /api/orders/summary?event_date=...`) dengan 3 `.stat-card` ringkas + tabel porsi per menu.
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
* [ ] Form **Jalankan Exploding BOM** (`POST /api/mrp/explode`) dengan `.stat-card` ringkasan `locked_order_count` & `skipped_stock_cukup`.
* [ ] Tabel **Riwayat Production Runs** (`GET /api/mrp/production-runs`) dalam `.card-erp` dengan `.status-pill` (`PLANNED` / `DONE`) dan tombol buka daftar belanja.
* [ ] Tabel **Daftar Belanja (Shopping List)** (`GET /api/mrp/shopping-lists?production_run_id={id}`) dengan `.num` untuk seluruh kolom angka dan tombol **"Buat Nota dari Daftar Ini"**.
* [ ] Form **Catat Nota Pembelian** (`POST /api/purchases`) dan tabel **Riwayat Pembelian** (`GET /api/purchases`) dengan `.num` untuk angka & Rupiah.
* [ ] **RBAC UI:** Jika `user.role === "KITCHEN"`, hanya tampilkan panel **Riwayat Production Runs**.

### 4.3 Prompt Siap Tempel untuk AI Agent (Leo)

````text
Buatkan file `web/templates/mrp.html` untuk modul MRP Engine, Daftar Belanja & Pembelian pada proyek Dapur Ibu ERP dengan desain minimalis bergaya Shopify Polaris / Stripe Dashboard / Refactoring UI.

ATURAN WAJIB:
1. Gunakan struktur `web/templates/_template_modul.html` (Bootstrap 5.3.3 CDN, Bootstrap Icons 1.11.3 CDN, `/static/css/style.css`, `/static/js/api.js`) dan letakkan seluruh UI di dalam `<div id="app-content">...</div>` tanpa wrapper berlebih dan tanpa inline `style="..."`.
2. Panggil `const user = requireAuth(["OWNER", "WAREHOUSE", "KITCHEN"]);` dan `renderLayout("mrp.html", "MRP & Pembelian");` (jalankan logika fetch hanya jika `user && !user._forbidden`).
3. Gunakan helper `apiFetch()`, `formatRupiah()`, `formatNumber()`, `statusPillHtml()`, `escapeHtml()`, dan `showAlert()` dari `/static/js/api.js`. Jangan menulis `fetch()` manual.
4. ATURAN DESAIN UI (WAJIB):
   - Dilarang memakai emoji di mana pun.
   - Ringkasan KPI hasil explode wajib memakai class `.stat-card` (`.stat-label`, `.stat-value.num`, `.stat-sub`) tanpa kotak ikon warna-warni.
   - Gunakan `.card-erp` (hairline border `1px solid #E2E5E9`) untuk panel & tabel, `.num` pada seluruh kolom angka/qty/total/moving_avg_cost (`text-end num`), `.status-pill` via `statusPillHtml(...)` untuk status `PLANNED` (`info`) dan `DONE` (`success`), serta `.btn-primary` untuk tombol CTA utama.
5. RBAC UI: Jika `user.role === "KITCHEN"`, hanya tampilkan tabel `GET /api/mrp/production-runs` (sembunyikan form Explode BOM, Shopping List, dan Pembelian karena endpoint tersebut hanya untuk `OWNER` & `WAREHOUSE`).
6. Tidak ada endpoint receive PO terpisah; `POST /api/purchases` langsung menambah stok & memperbarui moving average item. Untuk pilihan bahan `RAW`, ambil dari `GET /api/items` (filter `item_type === "RAW"`) ketika role `OWNER`/`WAREHOUSE`.

SPESIFIKASI ENDPOINT AKTUAL:
- `POST /api/mrp/explode` -> body `{ "production_date": "YYYY-MM-DD", "apply_buffer": false }` -> `200` `{ "production_run_id": 1, "production_date": "...", "locked_order_count": 1, "menu_demand": {"3": 50}, "buffer_applied": false, "skipped_stock_cukup": 0, "shopping_list": [...] }`
- `GET /api/mrp/production-runs` -> array `[{ "id": 1, "production_date": "2026-11-30", "status": "PLANNED" }]`
- `GET /api/mrp/shopping-lists?production_run_id=1` -> array `[{ "id": 1, "production_run_id": 1, "raw_item_id": 1, "raw_item_name": "Daging Ayam", "gross_req": 10000, "stock_on_hand": 2000, "net_req": 8000, "purchase_qty_rounded": 8, "purchase_unit": "kg" }]`
- `POST /api/purchases` -> body `{ "invoice_no": "INV-001", "supplier": "Pasar Induk", "purchase_date": "YYYY-MM-DD", "items": [{ "item_id": 1, "qty_purchase_unit": 8, "unit_price": 45000 }] }` -> `201` `{ "id": 1, "invoice_no": "...", "supplier": "...", "purchase_date": "...", "total_amount": 360000, "lines": [{ "item_id": 1, "qty_usage_unit": 8000, "cost_per_usage_unit": 45, "old_moving_avg_cost": 40, "new_moving_avg_cost": 44, "stock_after": 10000 }] }`
- `GET /api/purchases` -> array `[{ "id": 1, "invoice_no": "...", "supplier": "...", "purchase_date": "...", "total_amount": 360000 }]`

FITUR UI YANG HARUS DIBUAT:
1. Alert container `<div id="mrp-alert"></div>`.
2. Panel **Explode BOM** dalam `.card-erp`: input `production_date` (default hari ini), checkbox `apply_buffer` (+5%), tombol `.btn-primary` "Hitung Kebutuhan Bahan", serta `.stat-card` ringkas untuk `locked_order_count` dan `skipped_stock_cukup`.
3. Panel **Jadwal Produksi (`production_runs`) & Daftar Belanja (`shopping_lists`)** dalam `.card-erp`:
   - Tabel production runs (`id`, `production_date`, `.status-pill` status) dengan tombol "Buka Daftar Belanja".
   - Tabel shopping list (`raw_item_name`, `gross_req`, `stock_on_hand`, `net_req`, `purchase_qty_rounded` + `purchase_unit`, semua angka pakai `.num`), plus tombol "Salin ke Form Belanja" yang otomatis mengisi baris item di form Pembelian.
4. Panel **Catat Pembelian Pasar (`POST /api/purchases`) & Riwayat Pembelian (`GET /api/purchases`)** dalam `.card-erp`:
   - Form invoice (`invoice_no`, `supplier`, `purchase_date`) dengan baris item dinamis (`item_id` dropdown bahan `RAW`, `qty_purchase_unit`, `unit_price`), menampilkan estimasi total dan hasil perubahan moving average (`old_moving_avg_cost` -> `new_moving_avg_cost`) serta `stock_after`.
   - Tabel riwayat pembelian dari `GET /api/purchases`.
````
