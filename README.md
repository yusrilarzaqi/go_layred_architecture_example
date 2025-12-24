# Simple Layred Go App (net/http)

Seubah contoh kecil aplikasi Go yang menerapkan layred architecture
(handler -> service -> repository -> db) menggunakan hanya standard
library (`net/http`).

Tujuan proyek ini adalah menunjukan pemisahan tanggung jawab yang
jelas sehingga mudah dikembangkan, diuji, dan diganti implementasi
infrastruktur (mis. ganti *in-memory* repo -> database nyata).

---

## Fitur

- Struktur lapisan: handler (HTTP) -> service (business/use-case) -> repository (data access) -> db (in-memory)
- Endpoint:
  - `POST /users` - create user
  - `GET /users/{id}` - get user by id
- Tidak menggunakan framework ekstrenal, hanya standard library.

---

## Struktur proyek

- `main.go` : wiring (dependency injection) dan route setup
- `handler.go` : HTTP handlers (handler / controller)
- `service.go` : business logic / use-cases
- `repository.go` : interface `UserRepository` + *in-memory implementation*
- `model.go` : entitas/domain model (`User`)
- `dto.go` : request/response DTO

---

## Requirement

- Go 1.20+ recomended (Go 1.18+ good to go)
- (Optional) `curl` for trying endpoint

---

## How to run

1. Inisialisasi module:

```bash
go mod init example.com/simple-layred
```

1. Run app

```bash
go run .
```

Aplikasi akan jalan pada port `:8080` secara default.

Atau build lalu jalankan :

```bash
go build -o app
./app
```

## API

1) POST /users

- Deskripsi: Buat user baru
- Request body (JSON):

```json
{
  "name": "Budi",
  "email": "budi@example.com"
}
```

- Response (201 Created):

```json
{
  "id": 1,
  "name": "Budi",
  "email": "budi@example.com"
}
```

- Error response:
  - 400 Bad Request — input tidak valid (mis. nama/email kosong, format email salah)
  - 409 Conflict — email sudah terdaftar
  - 500 Internal Server Error — error internal

Contoh curl:

```bash
curl -i -X POST -H "Content-Type: application/json" \
  -d '{"name":"Budi","email":"budi@example.com"}' \
  http://localhost:8080/users
```

1) GET /users/{id}

- Deskripsi: Ambil user berdasarkan ID (integer)
- Response (200 OK):

```json
{
  "id": 1,
  "name": "Budi",
  "email": "budi@example.com"
}
```

- Error response:
  - 400 Bad Request — id tidak valid
  - 404 Not Found — user tidak ditemukan
  - 500 Internal Server Error — error internal

Contoh curl:

```bash
curl -i http://localhost:8080/users/1
```

---

## Desain & Aturan dependensi

- Handler bertugas adaptasi HTTP ↔ DTO, validasi format dasar, mapping status code.
- Service bertanggung jawab atas aturan bisnis (validasi domain, orkestrasi, transaksi).
- Repository adalah kontrak (interface) untuk akses data. Implementasi saat ini adalah in-memory.
- Arah dependensi: handler -> service -> repository -> infra.
- Gunakan interface + dependency injection supaya service tidak bergantung pada detail implementasi repo.
