# Go REST API TDD Starter

Repositori ini adalah sebuah skeleton / starter project untuk membangun REST API menggunakan bahasa Go dengan menerapkan prinsip **Test-Driven Development (TDD)** dan **Clean Architecture**. Proyek ini diadaptasi dari struktur best practice untuk membangun aplikasi backend yang scalable, maintainable, dan produksi-ready (seperti yang dijelaskan dalam `TDD.MD`).

## 🏗️ Struktur Arsitektur (Clean Architecture)

Proyek ini dipisahkan berdasarkan layer-layer arsitektur:

- **`cmd/api/`**: Entry point untuk menjalankan aplikasi. Disinilah server HTTP diinisialisasi.
- **`internal/domain/`**: Layer paling inti. Berisi *struct* (model) utama, interface, serta custom errors yang tidak bergantung pada framework apapun.
- **`internal/repository/`**: Layer akses data (database). Implementasi untuk Postgres, dan Mock (untuk testing) disimpan di sini.
- **`internal/service/`**: Tempat dimana semua *business logic* (aturan bisnis) diimplementasikan dan diuji secara ketat.
- **`internal/handler/`**: Layer HTTP controller. Tugasnya menerima request HTTP, memvalidasi input, memanggil service layer, dan mengembalikan response JSON ke klien.
- **`pkg/`**: Paket-paket utilitas yang bersifat umum dan bisa di-_reuse_ (seperti `response` format, `validator`, `pagination`, dan `password` hashing).

## 🚀 Fitur Utama

- **Routing:** Menggunakan `go-chi/chi/v5` yang ringan dan idiomatik.
- **Database:** Menggunakan native SQL API melalui `jackc/pgx/v5` (Driver PostgreSQL paling efisien di Go).
- **Validation:** Terintegrasi dengan `go-playground/validator/v10` beserta error formatter untuk pesan error HTTP yang lebih rapi.
- **Testing (TDD):** Tes telah dibuat untuk setiap komponen kritis (Service, Handler, serta layer package). Mocks dibuat menggunakan `testify/mock`.
- **Standar Response:** Response diseragamkan dengan format JSON baku.

---

## 🛠️ Prasyarat (Prerequisites)

Untuk menjalankan proyek ini, pastikan Anda telah menginstal:
- [Go](https://go.dev/) (Versi >= 1.20 disarankan)
- [PostgreSQL](https://www.postgresql.org/) (harus sudah berjalan)

---

## 🚀 Cara Menjalankan Aplikasi

### 1. Konfigurasi Environment variables
Ubah nama file `.env.example` ke `.env` dan konfigurasikan koneksi database sesuai environment Anda.

```bash
cp .env.example .env
```

### 2. Setup Database
Pastikan layanan PostgreSQL sudah berjalan dan buatlah database kosong (misalnya `myapp_db`) sesuai dengan pengaturan yang ada di file `.env` Anda.

*Catatan: Jalankan query pada `migrations/` yang ada di panduan TDD.MD untuk menyusun tabel struktur database Anda.*

### 3. Install Dependensi
Perbarui dependency Go module:
```bash
go mod tidy
```

### 4. Jalankan Aplikasi
Jalankan file utama di direktori `cmd`:
```bash
go run cmd/api/main.go
```
Aplikasi secara default akan berjalan pada http://localhost:8080 (Berdasarkan nilai `APP_PORT`).

---

## ✅ Cara Menjalankan Test (TDD)

Sesuai dengan praktik Test-Driven Development, kami telah menyediakan unit test untuk memastikan kode di setiap layer berjalan sempurna (terutama untuk service, handler HTTP mock, dan utility package).

Untuk menjalankan semua test pada proyek Anda, Anda cukup menjalankan perintah ini di terminal:

```bash
go test -v ./...
```

Perintah ini akan menyapu keseluruhan direktori project Anda dan membuktikan bahwa business rules (User service), payload parser (Handler), utility formating (Responses, Validations) telah sepenuhnya ditest.
