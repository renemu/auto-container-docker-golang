# WAAPI Manager Container

Service HTTP untuk mendaftarkan nomor WhatsApp dan membuat Docker container baru untuk setiap registrasi. Setiap container dibuat berdasarkan `name_subdomain` yang unik, sehingga nomor telepon yang sama bisa memiliki multiple container dengan subdomain berbeda.

## 🚀 Fitur

- ✅ REST API untuk registrasi WA
- ✅ Membuat Docker container baru untuk setiap registrasi
- ✅ Update phone dan name_subdomain pada container yang sudah ada
- ✅ List semua container WAAPI yang terdaftar
- ✅ Hapus container berdasarkan name_subdomain
- ✅ Mendukung multiple container untuk nomor telepon yang sama (berdasarkan subdomain)
- ✅ Auto-generate port untuk setiap container
- ✅ Volume mounting otomatis untuk data persistence
- ✅ Response JSON yang informatif

## 📋 Prerequisites

- Go 1.21 atau lebih tinggi
- Docker Engine (untuk menjalankan aplikasi dan membuat container)
- Docker API access (aplikasi perlu akses ke Docker daemon)

## 🔧 Instalasi

### 1. Clone atau download repository ini

```bash
git clone <repository-url>
cd waapi_manager_container
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Build aplikasi

```bash
go build -o waapi_manager container_manager.go
```

### 4. Jalankan aplikasi

```bash
./waapi_manager
```

Server akan berjalan di port `8080`.

## 🐳 Docker Installation

### Build Docker Image

```bash
docker build -t waapi-manager:latest .
```

### Run dengan Docker

```bash
docker run -d \
  --name waapi-manager \
  -p 8080:8080 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v $(pwd)/data:/data \
  waapi-manager:latest
```

### Run dengan Docker Compose

```bash
docker-compose up -d
```

Untuk melihat logs:

```bash
docker-compose logs -f
```

## 📡 API Endpoints

### POST /register

Mendaftarkan nomor WhatsApp dan membuat container baru.

#### Request

**Method:** `POST`  
**Content-Type:** `application/json`

```json
{
  "phone": "62812345678",
  "name_subdomain": "naila-cs1"
}
```

#### Response Success (200 OK)

```json
{
  "success": true,
  "message": "Container berhasil dibuat",
  "container_id": "abc123def456...",
  "port": 12345,
  "name_subdomain": "naila-cs1"
}
```

#### Response Error (400 Bad Request)

```json
{
  "success": false,
  "message": "Field 'phone' wajib diisi"
}
```

#### Response Error (500 Internal Server Error)

```json
{
  "success": false,
  "message": "Gagal membuat container: [error message]"
}
```

### PUT /update

Mengupdate phone dan/atau name_subdomain pada container yang sudah ada.

#### Request

**Method:** `PUT`  
**Content-Type:** `application/json`

```json
{
  "name_subdomain": "naila-cs1",
  "phone": "62887654321",
  "new_subdomain": "naila-cs2"
}
```

**Field:**
- `name_subdomain` (required): Container yang akan diupdate
- `phone` (optional): Nomor telepon baru
- `new_subdomain` (optional): Subdomain baru (untuk rename container)

#### Response Success (200 OK)

```json
{
  "success": true,
  "message": "Container berhasil diupdate",
  "container_id": "xyz789...",
  "port": 12345,
  "name_subdomain": "naila-cs2",
  "phone": "62887654321"
}
```

#### Response Error (400 Bad Request)

```json
{
  "success": false,
  "message": "Field 'name_subdomain' wajib diisi"
}
```

#### Response Error (500 Internal Server Error)

```json
{
  "success": false,
  "message": "Gagal update container: container dengan name_subdomain 'naila-cs1' tidak ditemukan"
}
```

### GET /list

Mendapatkan daftar semua container WAAPI yang terdaftar.

#### Request

**Method:** `GET`  
**Tidak memerlukan request body**

#### Response Success (200 OK)

```json
{
  "success": true,
  "message": "Berhasil mendapatkan list container",
  "containers": [
    {
      "container_id": "abc123...",
      "name_subdomain": "naila-cs1",
      "phone": "62812345678",
      "port": 12345,
      "status": "Up 2 minutes"
    },
    {
      "container_id": "def456...",
      "name_subdomain": "naila-cs2",
      "phone": "62887654321",
      "port": 12346,
      "status": "Up 5 minutes"
    }
  ],
  "count": 2
}
```

### DELETE /delete

Menghapus container berdasarkan name_subdomain.

#### Request

**Method:** `DELETE`  
**Content-Type:** `application/json`

```json
{
  "name_subdomain": "naila-cs1"
}
```

#### Response Success (200 OK)

```json
{
  "success": true,
  "message": "Container 'naila-cs1' berhasil dihapus"
}
```

#### Response Error (400 Bad Request)

```json
{
  "success": false,
  "message": "Field 'name_subdomain' wajib diisi"
}
```

#### Response Error (500 Internal Server Error)

```json
{
  "success": false,
  "message": "Gagal menghapus container: container dengan name_subdomain 'naila-cs1' tidak ditemukan"
}
```

## 📝 Contoh Penggunaan

### Menggunakan cURL

```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{
    "phone": "62812345678",
    "name_subdomain": "naila-cs1"
  }'
```

### Menggunakan HTTPie

```bash
http POST localhost:8080/register \
  phone=62812345678 \
  name_subdomain=naila-cs1
```

### Menggunakan JavaScript (Fetch API)

```javascript
fetch("http://localhost:8080/register", {
  method: "POST",
  headers: {
    "Content-Type": "application/json",
  },
  body: JSON.stringify({
    phone: "62812345678",
    name_subdomain: "naila-cs1",
  }),
})
  .then((response) => response.json())
  .then((data) => console.log(data));
```

### Menggunakan Python (requests)

```python
import requests

# Register container
url = "http://localhost:8080/register"
payload = {
    "phone": "62812345678",
    "name_subdomain": "naila-cs1"
}

response = requests.post(url, json=payload)
print(response.json())

# List semua container
list_response = requests.get("http://localhost:8080/list")
print(list_response.json())

# Update container
update_payload = {
    "name_subdomain": "naila-cs1",
    "phone": "62887654321"
}
update_response = requests.put("http://localhost:8080/update", json=update_payload)
print(update_response.json())

# Delete container
delete_payload = {
    "name_subdomain": "naila-cs1"
}
delete_response = requests.delete("http://localhost:8080/delete", json=delete_payload)
print(delete_response.json())
```

## 🏗️ Arsitektur

Aplikasi ini bekerja dengan cara:

1. **Menerima request** dari client dengan format JSON
2. **Validasi input** untuk memastikan `phone` dan `name_subdomain` terisi
3. **Membuat Docker container** dengan konfigurasi:
   - Container name: `waapi-{name_subdomain}`
   - Image: `waapi:latest`
   - Environment variables: `WA_PHONE`, `PORT`, `DB_PATH`, `SUBDOMAIN`
   - Port binding: random port (8000-17999) → 8080
   - Volume: `/data/{name_subdomain}:/data/{name_subdomain}`
4. **Start container** secara otomatis
5. **Return response** dengan informasi container yang dibuat

## ⚙️ Konfigurasi

### Environment Variables

Aplikasi menggunakan environment variable berikut:

- **DATA_DIR** (optional): Path untuk menyimpan data container. Default: `./data`
  ```bash
  export DATA_DIR=/path/to/data/directory
  ```
- Server port: `8080` (dapat diubah di kode)

### Docker Container Configuration

Setiap container WAAPI yang dibuat akan memiliki:

- **Image:** `waapi:latest` (pastikan image ini tersedia)
- **Port mapping:** Random port (8000-17999) pada host → 8080 pada container
- **Volume:** `/data/{name_subdomain}` untuk data persistence
- **Environment:**
  - `WA_PHONE`: Nomor telepon yang didaftarkan
  - `PORT`: Port internal (8080)
  - `DB_PATH`: Path database (`/data/{name_subdomain}`)
  - `SUBDOMAIN`: Nama subdomain

## 📂 Struktur Proyek

```
waapi_manager_container/
├── container_manager.go    # Source code utama
├── Dockerfile              # Docker build file
├── docker-compose.yml      # Docker Compose configuration
├── go.mod                  # Go module dependencies
├── go.sum                  # Go checksum
├── .dockerignore           # Docker ignore file
├── .gitignore              # Git ignore file
├── README.md               # Dokumentasi
└── data/                   # Directory untuk volume mounting (akan dibuat otomatis)
```

## 🔒 Keamanan

⚠️ **Penting:**

- Pastikan Docker socket (`/var/run/docker.sock`) memiliki permission yang sesuai
- Jangan expose Docker socket ke public network tanpa autentikasi
- Gunakan reverse proxy dengan authentication untuk production
- Implementasi rate limiting untuk mencegah abuse

## 🐛 Troubleshooting

### Error: "Cannot connect to the Docker daemon"

**Solusi:**

- Pastikan Docker daemon berjalan: `sudo systemctl status docker` (Linux) atau `docker info`
- Jika menggunakan Docker, pastikan Docker socket di-mount dengan benar
- Check permission untuk Docker socket

### Error: "image waapi:latest not found"

**Solusi:**

- Pastikan image `waapi:latest` sudah di-build atau di-pull
- Build image terlebih dahulu atau sesuaikan nama image di kode

### Error: "mounts denied: The path /data/... is not shared from the host" (macOS)

**Penyebab:**
Docker Desktop di macOS memerlukan directory yang akan di-mount harus di-share melalui File Sharing settings.

**Solusi:**

**Opsi 1: Share directory melalui Docker Desktop (Recommended)**

1. Buka Docker Desktop
2. Pergi ke **Settings** → **Resources** → **File Sharing**
3. Tambahkan directory yang akan digunakan:
   - Jika menggunakan default (`./data`), tambahkan directory project Anda
   - Atau tambahkan directory custom jika menggunakan `DATA_DIR` environment variable
4. Klik **Apply & Restart**

**Opsi 2: Gunakan directory yang sudah di-share**
Directory berikut biasanya sudah di-share secara default:

- `/Users` (home directory)
- `/tmp`
- `/private`

Gunakan environment variable untuk menentukan path:

```bash
export DATA_DIR=/Users/$(whoami)/waapi-data
mkdir -p $DATA_DIR
./waapi_manager
```

Atau jika menggunakan Docker Compose, tambahkan di `docker-compose.yml`:

```yaml
environment:
  - DATA_DIR=/Users/yourusername/waapi-data
volumes:
  - /Users/yourusername/waapi-data:/data
```

**Opsi 3: Jalankan tanpa Docker (untuk testing)**
Jika menjalankan aplikasi langsung (tidak dalam container), path relatif `./data` akan bekerja:

```bash
# Pastikan di dalam project directory
cd /path/to/waapi_manager_container
mkdir -p data
go run container_manager.go
```

### Error: "port already in use"

**Solusi:**

- Port random yang di-generate mungkin sudah digunakan
- Perbesar range port di kode jika sering terjadi collision

### Container tidak bisa start

**Solusi:**

- Check logs container: `docker logs waapi-{name_subdomain}`
- Pastikan volume directory `/data/{name_subdomain}` memiliki permission yang sesuai
- Pastikan image `waapi:latest` compatible dengan environment

## 🔄 Development

### Menjalankan di Development Mode

```bash
go run container_manager.go
```

### Build untuk Production

```bash
# Build binary
go build -o waapi_manager container_manager.go

# Build Docker image
docker build -t waapi-manager:latest .
```

### Testing

Test dengan membuat beberapa request:

```bash
# 1. Register container 1
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"phone": "62812345678", "name_subdomain": "naila-cs1"}'

# 2. Register container 2 (nomor sama, subdomain berbeda)
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"phone": "62812345678", "name_subdomain": "naila-cs2"}'

# 3. Register container 3 (nomor berbeda)
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"phone": "62887654321", "name_subdomain": "test-user1"}'

# 4. List semua container
curl -X GET http://localhost:8080/list

# 5. Update phone container naila-cs1
curl -X PUT http://localhost:8080/update \
  -H "Content-Type: application/json" \
  -d '{"name_subdomain": "naila-cs1", "phone": "62899999999"}'

# 6. Update dan rename container naila-cs2 menjadi naila-cs3
curl -X PUT http://localhost:8080/update \
  -H "Content-Type: application/json" \
  -d '{"name_subdomain": "naila-cs2", "new_subdomain": "naila-cs3"}'

# 7. Delete container test-user1
curl -X DELETE http://localhost:8080/delete \
  -H "Content-Type: application/json" \
  -d '{"name_subdomain": "test-user1"}'

# 8. List lagi untuk melihat perubahan
curl -X GET http://localhost:8080/list
```

## 📄 License

[Tambahkan license sesuai kebutuhan]

## 🤝 Contributing

[Tambahkan guidelines untuk contributing jika diperlukan]

## 📞 Support

[Tambahkan informasi kontak atau issue tracker]

---

**Made with ❤️ for WAAPI Management**
