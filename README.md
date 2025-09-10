# Go Bidding System API 🚀

Ini adalah REST API untuk sistem lelang (bidding system) yang dibangun menggunakan **Go** dan **MongoDB**. Proyek ini dirancang sebagai contoh komprehensif yang mendemonstrasikan praktik terbaik, termasuk penggunaan **ACID Transactions**, **Aggregation Pipeline**, dan penanganan data finansial yang presisi.

## \#\# Fitur Utama ✨

* **Framework Cepat**: Dibangun di atas [GoFiber](https://gofiber.io/), framework web yang terinspirasi dari Express.js.
* **Manajemen User**: Alur registrasi dan login menggunakan otentikasi **JWT (JSON Web Token)**.
* **Transaksi ACID**: Proses bidding (penawaran) dijamin atomik menggunakan fitur **Transactions** dari MongoDB untuk memastikan integritas data.
* **Agregasi Kompleks**: Riwayat penawaran diambil menggunakan **Aggregation Pipeline** untuk menggabungkan data dari beberapa *collection* secara efisien.
* **Keamanan Finansial**: Semua nilai moneter (saldo, harga) menggunakan tipe `decimal` untuk kalkulasi yang presisi dan aman, menghindari error *floating-point*.
* **Setup Mudah**: Seluruh aplikasi dan database diorkestrasi menggunakan **Docker** dan **Docker Compose** untuk setup satu perintah.

-----

## \#\# Tumpukan Teknologi 🔧

* **Bahasa**: Go (v1.21+)
* **Framework**: GoFiber (v2)
* **Database**: MongoDB
* **Driver DB**: `mongo-go-driver`
* **Containerization**: Docker & Docker Compose

-----

## \#\# Panduan Memulai

Ikuti langkah-langkah ini untuk menjalankan aplikasi secara lokal.

### \#\#\# Prasyarat

* [Docker](https://www.docker.com/get-started)
* [Docker Compose](https://docs.docker.com/compose/install/)
* [Git](https://git-scm.com/)

### \#\#\# 1. Clone Repository

```bash
git clone https://github.com/yourusername/go-bidding-app.git
cd go-bidding-app
```

### \#\#\# 2. Konfigurasi Lingkungan

Salin file `.env.example` menjadi `.env`. Tidak ada perubahan yang diperlukan jika Anda mengikuti setup Docker standar.

```bash
cp .env.example .env
```

### \#\#\# 3. Inisialisasi MongoDB Replica Set (Penting\!)

Transaksi MongoDB memerlukan *Replica Set*. Kita perlu menginisialisasinya secara manual.

**a. Jalankan service MongoDB saja:**

```bash
docker-compose up -d mongo
```

**b. Masuk ke dalam container MongoDB dan mulai `mongosh`:**

```bash
docker-compose exec mongo mongosh -u root -p password
```

**c. Di dalam `mongosh`, jalankan perintah berikut untuk menginisialisasi Replica Set:**

```javascript
rs.initiate({
  _id: "rs0",
  members: [{ _id: 0, host: "mongo:27017" }]
})
```

*Anda akan melihat output `{ "ok": 1 }`. Prompt shell Anda akan berubah menjadi `rs0 [primary] >`.*

**d. Keluar dari `mongosh` dengan mengetik `exit` lalu tekan Enter.**

### \#\#\# 4. Jalankan Seluruh Aplikasi

Sekarang setelah database siap, jalankan seluruh aplikasi.

```bash
docker-compose up --build
```

Server akan berjalan di `http://localhost:3000`.

-----

## \#\# Endpoint API Endpoints

Anda bisa menggunakan file `playground.http` yang tersedia untuk menguji endpoint ini dengan ekstensi **REST Client** di VS Code atau dukungan `.http` bawaan di JetBrains IDEs.

| Method | Endpoint                      | Deskripsi                            | Otentikasi? |
| :----- | :---------------------------- | :----------------------------------- | :---------- |
| `POST` | `/api/auth/register`          | Mendaftarkan pengguna baru.          | Tidak       |
| `POST` | `/api/auth/login`             | Login dan mendapatkan token JWT.     | Tidak       |
| `POST` | `/api/items`                  | Membuat item lelang baru.            | Ya          |
| `GET`  | `/api/items`                  | Melihat semua item lelang aktif.     | Tidak       |
| `GET`  | `/api/items/:id`              | Melihat detail satu item.            | Tidak       |
| `POST` | `/api/items/:id/bid`          | Menempatkan tawaran pada item.       | Ya          |
| `GET`  | `/api/items/:id/bids`         | Melihat riwayat tawaran pada item.   | Tidak       |

-----

## \#\# Struktur Proyek

```
/go-bidding-app
|-- Dockerfile
|-- docker-compose.yml
|-- .env
|-- main.go
|-- playground.http        # File untuk testing API
|-- config/                # Manajemen konfigurasi
|-- db/                    # Koneksi & setup database
|-- handlers/              # Logika HTTP request/response
|-- middleware/            # Middleware (e.g., otentikasi JWT)
|-- models/                # Struct data (User, Item, Bid)
|-- repositories/          # Logika interaksi database (query, transaksi)
|-- routes/                # Definisi endpoint API
`-- utils/                 # Fungsi pembantu (password, token)
```