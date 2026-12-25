# filesync

Alat sinkronisasi satu arah antar folder lokal berbasis **hash SHA-256**, mode **dry-run**, dan pola pengecualian (Go standar tanpa dependensi eksternal).

## Fitur
- Membandingkan isi file menggunakan **SHA-256** (`COPY`, `UPDATE`, `SKIP`).
- Mode `-dry-run` untuk simulasi sebelum menyalin.
- Pola pengecualian (`-exclude "*.tmp,.git"`).

## Cara Instal
Pastikan Go 1.21+ sudah terpasang.

```bash
cd 23-filesync
go build -o filesync .
```

## Contoh Pakai
```bash
./filesync -src ./sumber -dst ./cadangan -exclude "*.tmp,.git" -dry-run
./filesync -src ./sumber -dst ./cadangan -exclude "*.tmp,.git"
```

Menjalankan unit test:
```bash
go test -v ./...
```
