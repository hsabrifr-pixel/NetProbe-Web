# NetProbe Web — IPv4 Network Tools

Aplikasi web sederhana untuk menjalankan ping IPv4 melalui backend Go. Frontend dibuka dari browser; pengujian ping dijalankan pada komputer yang menjalankan server.

## Fitur
- Mendukung Windows dan Linux.
- Validasi alamat IPv4.
- Ping 1–10 paket (default 4).
- Tampilan hasil ping, platform, dan durasi.
- Frontend HTML/CSS/JavaScript tanpa framework.

## Persyaratan
- Go 1.22 atau lebih baru.
- Perintah sistem `ping` tersedia pada PATH.
- Windows atau Linux.

## Menjalankan aplikasi (tanpa file .exe)
1. Ekstrak ZIP.
2. Buka terminal di folder `netprobe-web`.
3. Jalankan:

   ```bash
   go run .
   ```

4. Buka browser ke `http://127.0.0.1:8080`.

Tekan `Ctrl+C` di terminal untuk menghentikan server.

## Catatan penting
Browser tidak diizinkan mengirim ICMP ping secara langsung. Karena itu, aplikasi ini memakai backend Go lokal. Jika dijalankan di komputer A, ping berasal dari komputer A, bukan dari perangkat pengunjung browser.

## Build binary lintas platform (opsional)
Perintah berikut menghasilkan binary server, bukan aplikasi desktop GUI.

Linux:
```bash
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o netprobe-linux .
```

Windows:
```powershell
$env:GOOS="windows"; $env:GOARCH="amd64"; go build -trimpath -ldflags="-s -w" -o netprobe-windows.exe .
```

## Batasan versi 1.0
- Hanya IPv4.
- Hanya ping; fitur traceroute dan DNS lookup belum tersedia.
- Output mengikuti format perintah ping bawaan OS.
- Hasil ping dapat dipengaruhi firewall, jaringan, dan kebijakan ICMP.

## Pengujian manual yang disarankan
| No. | Skenario | Hasil yang diharapkan |
|---|---|---|
| 1 | `127.0.0.1` | IPv4 valid; ping loopback |
| 2 | `1.1.1.1` | Menampilkan hasil sesuai koneksi |
| 3 | `192.168.1.1` | Menampilkan hasil sesuai jaringan lokal |
| 4 | `999.1.1.1` | Ditolak sebagai IPv4 tidak valid |
| 5 | `example.com` | Ditolak karena bukan alamat IPv4 |
| 6 | Jumlah paket 1 dan 10 | Menjalankan sesuai jumlah pilihan |

Isi laporan pengujian dengan tanggal, OS, hasil aktual, dan bukti screenshot sebelum dikirim.
