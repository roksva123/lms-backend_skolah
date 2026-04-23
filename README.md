# 🎓 LMS Backend — Golang + Gin + PostgreSQL + GORM

Backend sistem **Learning Management System (LMS)** untuk sekolah, dibangun dengan:

- **Golang** — bahasa utama
- **Gin** — HTTP framework
- **PostgreSQL** — database
- **GORM** — ORM
- **JWT** — autentikasi

---

## 📁 Struktur Folder

```
lms-backend/
├── cmd/
│   └── server/
│       └── main.go            # Entry point
├── config/
│   └── config.go              # Config & koneksi DB
├── internal/
│   ├── model/
│   │   └── model.go           # Semua model GORM
│   ├── repository/
│   │   ├── user_repository.go
│   │   └── repositories.go    # Semua repository lain
│   ├── service/
│   │   ├── auth_service.go
│   │   └── services.go        # Semua service
│   ├── handler/
│   │   └── handlers.go        # Semua handler + routes
│   ├── middleware/
│   │   └── auth.go            # JWT middleware
│   └── utils/
│       └── response.go        # Helper response
├── .air.toml                  # Hot reload config
├── .env.example               # Template environment
├── .gitignore
├── go.mod
├── Makefile
└── README.md
```

---

## 🚀 Cara Menjalankan

### 1. Clone & Setup

```bash
cd lms-backend
cp .env.example .env
# Edit .env sesuai konfigurasi kamu
```

### 2. Jalankan PostgreSQL

```bash
# Pakai Docker (paling mudah)
make docker-up

# Atau pakai PostgreSQL yang sudah terinstall
# Pastikan buat database: lms_db
```

### 3. Install dependencies

```bash
make tidy
```

### 4. Jalankan Server

```bash
# Mode biasa
make run

# Mode hot reload (development)
make dev
```

Server akan berjalan di `http://localhost:8080`

---

## 🔑 Default Admin

Saat pertama dijalankan, admin otomatis dibuat:

| Field    | Value            |
|----------|------------------|
| Email    | admin@school.com |
| Password | Admin@123        |
| Role     | admin            |

---

## 📡 API Endpoints

### Auth
| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| POST | `/api/v1/auth/register` | Daftar akun |
| POST | `/api/v1/auth/login` | Login |
| POST | `/api/v1/auth/logout` | Logout |
| POST | `/api/v1/auth/refresh-token` | Refresh token |
| POST | `/api/v1/auth/forgot-password` | Lupa password |
| POST | `/api/v1/auth/reset-password` | Reset password |
| POST | `/api/v1/auth/change-password` | Ganti password |
| GET  | `/api/v1/auth/me` | Profil sendiri |

### Users, Kelas, Mata Pelajaran, Kursus, Modul, Tugas, Kuis, Nilai, Jadwal, Absensi, Forum, Notifikasi, Pengumuman, Analitik, Pengaturan — lihat `internal/handler/handlers.go` untuk daftar lengkap.

---

## 🔒 Role & Akses

| Role | Akses |
|------|-------|
| `admin` | Semua fitur |
| `teacher` | Kelola kursus, tugas, kuis, absensi, nilai |
| `student` | Lihat kursus, kerjakan tugas & kuis |

---

## 🛠️ Commands

```bash
make build       # Build binary
make run         # Build & jalankan
make dev         # Hot reload (pakai air)
make tidy        # Download dependencies
make fmt         # Format kode
make test        # Jalankan test
make docker-up   # Start PostgreSQL
make docker-down # Stop PostgreSQL
make clean       # Hapus build artifacts
make help        # Lihat semua command
```

---

## 🔧 Environment Variables

Salin `.env.example` ke `.env` dan isi:

```env
APP_ENV=development
APP_PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=yourpassword
DB_NAME=lms_db
JWT_SECRET=your_super_secret_key
```

---

## 📝 Contoh Request

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@school.com","password":"Admin@123"}'
```

### Buat Kursus (butuh token)
```bash
curl -X POST http://localhost:8080/api/v1/courses \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"title":"Matematika Kelas X","description":"Kursus matematika"}'
```

---

## 📦 Tech Stack

| Package | Versi | Fungsi |
|---------|-------|--------|
| gin-gonic/gin | v1.9.1 | HTTP Router |
| gorm.io/gorm | v1.25.5 | ORM |
| gorm.io/driver/postgres | v1.5.4 | PostgreSQL driver |
| golang-jwt/jwt | v5.2.0 | JWT Auth |
| google/uuid | v1.5.0 | UUID generator |
| joho/godotenv | v1.5.1 | .env loader |
| gin-contrib/cors | v1.5.0 | CORS middleware |
| golang.org/x/crypto | v0.17.0 | Password hashing |
