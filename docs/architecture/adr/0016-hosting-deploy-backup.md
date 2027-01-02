# ADR-0016: Hosting di VPS dengan Docker Compose, deploy lewat GitHub Actions, dan backup ke Google Drive

| | |
|---|---|
| **Status** | Accepted, pemicu deploy staging dan cara memberi tag rilis digantikan oleh ADR-0017 |
| **Tanggal** | 2027-01-02 |
| **Pengambil keputusan** | Developer warehouse |
| **Dikonsultasikan ke** | Developer cafe (lewat review PR) |
| **Terkait** | ADR-0008, ADR-0010, ADR-0012, [kontrak fondasi web](../web-foundation.md) bagian 7.3, [kontrak platform](../platform.md) bagian 3 dan 9, issue #134, epic #130 |

---

## Konteks

Semua aplikasi sekarang hanya berjalan di mesin developer (WF-Q2). Sebelum sistem warehouse dipakai Yuli, harus ada tempat menjalankannya, cara mengirim versi baru, dan cara menyelamatkan data.

Batasan:

- Cookie refresh `SameSite=Strict`, jadi aplikasi web dan API harus berada di satu site.
- Setiap sistem punya database dan deployment sendiri (ADR-0010).
- Target pemulihan: RPO 15 menit dan RTO 4 jam.
- Sewa VPS, dengan Cloudflare untuk DNS dan proxy.
- Tim kecil dan budget terbatas. Budget production dan staging dipisah.
- Repository bersifat public, jadi tidak boleh ada rahasia atau alamat IP server di dalamnya.

ADR ini mengatur sistem warehouse dan ditulis sebagai pola untuk sistem cafe.

## Faktor Pertimbangan

1. Data bisa dipulihkan sesuai RPO dan RTO.
2. Biaya bulanan rendah.
3. Mudah dioperasikan satu orang.
4. Versi yang diuji di staging sama persis dengan yang dijalankan di production.
5. Pola bisa diulang untuk sistem cafe.

## Opsi yang Dipertimbangkan

### Opsi 1: Satu VPS per environment dengan Docker Compose

Reverse proxy, API, worker, dan PostgreSQL berjalan sebagai container di satu VPS.

- **Kelebihan:** murah, sederhana, sama dengan cara menjalankan PostgreSQL di development (ADR-0008), image bisa dipindah ke server lain.
- **Kekurangan:** satu titik gagal. Backup, update OS, dan keamanan server diurus sendiri.

### Opsi 2: Platform terkelola (PaaS) dengan PostgreSQL terkelola

- **Kelebihan:** backup, TLS, dan update server diurus penyedia.
- **Kekurangan:** biaya bulanan lebih tinggi, pilihan region dan konfigurasi PostgreSQL terbatas, ada ketergantungan pada penyedia.

### Opsi 3: VPS dengan binary dan systemd tanpa Docker

- **Kelebihan:** pemakaian RAM paling kecil.
- **Kekurangan:** instalasi dan versi dependency diurus manual di server, staging dan production mudah berbeda, sistem cafe menambah banyak langkah pasang (termasuk PowerSync).

## Keputusan

Kami memilih **Opsi 1**, karena memenuhi target pemulihan dengan biaya terendah di antara opsi yang mudah diulang. Rinciannya sebagai berikut.

### 1. Server

| Environment | VPS | Spesifikasi | Perkiraan per bulan |
|---|---|---|---|
| Production | Biznet Gio NEO Lite MS 4.2 | 2 vCPU, 4 GB RAM, 60 GB SSD | Rp209.000 |
| Staging | Biznet Gio NEO Lite SS 2.2 | 2 vCPU, 2 GB RAM, 60 GB SSD | Rp109.000 |

Harga daftar dari situs penyedia pada 2027-01-02, belum termasuk pajak.

- Biznet Gio dipilih karena data center di Indonesia dan biayanya sesuai budget. NEO Lite Pro (NVMe) belum diperlukan untuk beban satu distributor.
- Staging sekaligus menjadi server development bersama. Tidak ada environment development terpisah di server.
- OS: Ubuntu LTS. Swap 2 GB.

### 2. Yang berjalan di VPS

| Container | Isi |
|---|---|
| `nginx` | Reverse proxy dan file SPA warehouse |
| `warehouse-api` | API Go |
| `warehouse-worker` | Relay outbox dan consumer event |
| `postgres` | PostgreSQL 17 dengan pgBackRest, volume persisten |

- `migrate` dan `setup` adalah container sekali jalan dari image API.
- Nginx dipilih, bukan Caddy, karena sudah dikuasai developer.
- Hanya port 80 dan 443 milik `nginx` yang dipublikasikan. PostgreSQL dan API tidak dipublikasikan ke host.
- Ukuran log Docker dibatasi (rotasi), dan image lama dihapus setelah deploy dengan menyisakan beberapa versi untuk rollback.

### 3. Domain dan origin

| Alamat | Isi | `/api` diteruskan ke |
|---|---|---|
| `warehouse.seduhanjodi.com` | Aplikasi warehouse production | `warehouse-api` production |
| `warehouse-staging.seduhanjodi.com` | Aplikasi warehouse staging | `warehouse-api` staging |

- Nama domain ini rencana, dan domain dibeli saat implementasi.
- Satu origin per aplikasi web: SPA di `/`, API di `/api`. `VITE_API_BASE_URL=/api/v1`, sehingga satu image web berlaku di semua environment dan tidak perlu preflight CORS.
- `HTTP_ALLOWED_ORIGINS` tetap diisi origin aplikasi, karena API memeriksa `Origin` pada refresh dan logout.
- Subdomain staging memakai satu tingkat (`warehouse-staging`), supaya tercakup sertifikat universal Cloudflare.
- Pola untuk cafe: satu subdomain per aplikasi web (misalnya `cafe.seduhanjodi.com`). Pemisahan aplikasi HRIS dari `apps/cafe` diputuskan di ADR tersendiri.
- Landing page di luar cakupan ADR ini.

### 4. TLS dan header

- Proxy Cloudflare aktif dengan mode **Full (strict)**. Nginx memakai sertifikat **Cloudflare Origin CA**, sehingga tidak perlu certbot.
- Firewall hanya menerima port 80 dan 443 dari rentang IP Cloudflare. Port yang dipublikasikan Docker melewati aturan UFW, jadi aturan dipasang di chain `DOCKER-USER` atau firewall penyedia.
- Nginx memakai modul `real_ip` dengan header `CF-Connecting-IP`, lalu **menimpa** `X-Forwarded-For` (tidak menambahkan). `HTTP_TRUSTED_PROXIES` berisi alamat jaringan Docker milik Nginx, supaya batas gagal login per IP memakai IP asli.
- HSTS dan header SPA diatur di Nginx, karena konfigurasinya ikut di repo dan bisa direview. HSTS tanpa `includeSubDomains` dan tanpa `preload` dulu.
- Header untuk file SPA: `Referrer-Policy: strict-origin-when-cross-origin`, `X-Content-Type-Options: nosniff`, dan CSP `frame-ancestors 'none'; object-src 'none'; base-uri 'self'`. Header API sudah dipasang `platform` dan tidak diduplikasi di Nginx.
- Bagian CSP yang mengatur script (`default-src 'self'`, `script-src` dengan hash, `style-src`, `img-src`, `connect-src`) dibuat SvelteKit (`csp` mode hash) sebagai meta tag, ditambah hash script inline di `app.html`. Header Nginx sengaja tidak memuat `default-src` atau `script-src`, karena dua kebijakan berlaku bersamaan dan script inline akan terblokir.
- Fitur Cloudflare yang menyisipkan script (misalnya Rocket Loader) dimatikan.
- Aset `_app/immutable` di-cache lama, `index.html` tidak di-cache.

### 5. Build, deploy, dan migration

- GitHub Actions membangun dua image, `warehouse-api` dan `warehouse-web`, **satu kali** per commit, diberi tag SHA, lalu didorong ke GHCR. Tidak ada build di VPS. Image bersifat public seperti repository-nya.
- **Staging:** otomatis setiap merge ke `main` setelah CI lulus. Urutan: pull image, `migrate up`, `docker compose up -d`, cek `/readyz`.
- **Production:** tag rilis `warehouse-vX.Y.Z` pada commit yang sudah berjalan di staging, lalu persetujuan manual lewat GitHub Environment. Urutan: backup, pull, `migrate up`, `up -d`, cek `/readyz`. Image diberi tag tambahan, tidak dibangun ulang.
- Deploy mengecek `/readyz` dari dalam VPS. Nginx meneruskan hanya `/readyz` ke publik untuk pemantau uptime, karena di bawah `/api/v1` tidak ada route `GET` tanpa login. `/healthz` tidak diteruskan.
- **Rollback:** jalankan image versi sebelumnya **tanpa** langkah migrate (image lama tidak mengenal versi schema yang lebih baru), dan tanpa `migrate down`. Karena itu migration harus tetap cocok dengan kode versi sebelumnya: tambah dulu, hapus di rilis berikutnya.
- Downtime beberapa detik saat restart diterima.
- Koneksi deploy memakai SSH dengan user khusus, hanya kunci (tanpa password dan tanpa login root), dan kunci dibatasi ke script deploy. Tidak memakai self-hosted runner, karena repository public.
- Rahasia (`.env`, `jwt.pem`, kunci Origin CA) hanya ada di VPS dengan izin `600` dan salinannya di password manager. Staging dan production memakai nilai berbeda.

### 6. Backup production

- **pgBackRest** di container `postgres`: full backup harian, WAL diarsipkan terus dengan `archive_timeout=300s`, repository lokal terenkripsi (AES-256), retensi 30 hari.
- **rclone** menyinkronkan repository ke Google Drive setiap 5 menit lewat systemd timer di host. Kehilangan data terburuk sekitar 10 menit, di bawah RPO 15 menit.
- Google Drive: akun khusus backup, `client_id` OAuth sendiri, aplikasi OAuth berstatus published (status Testing membuat izin hangus tiap 7 hari), scope `drive.file`.
- Pengaman sync: file yang terhapus masuk Trash Drive, dan rclone dibatasi `--max-delete`. Di server baru, timer sync **tidak** diaktifkan sebelum repository selesai diunduh, karena sync dari folder kosong akan menghapus backup di Drive.
- Kunci enkripsi repository, konfigurasi rclone, dan rahasia aplikasi disimpan di luar VPS.
- Backup dan sync mengirim sinyal sukses ke Healthchecks.io. Sinyal yang tidak datang memicu email.
- **Tes restore setiap bulan** di server sementara atau staging, sambil mencatat lama pemulihan terhadap RTO 4 jam. Data production di staging dihapus setelah tes.
- Snapshot VPS boleh dipakai untuk mempercepat pemulihan server, tetapi bukan pengganti backup di luar penyedia.
- Staging cukup `pg_dump` harian di server.
- Cloudflare R2 tetap menjadi kandidat pengganti Google Drive. pgBackRest bisa menulis langsung ke sana tanpa rclone.

### 7. Observability dan operasi outbox

- Uptime dipantau layanan luar yang memeriksa halaman aplikasi dan `/readyz`, sehingga API atau database yang mati terdeteksi. Log berupa JSON di Docker dengan rotasi. Disk terpakai di atas 80% memicu email.
- Server Prometheus dan Grafana **belum** dipasang di VPS. Metrics aplikasi, bila ditambahkan, hanya bisa diakses dari jaringan internal.
- PLT1: baris outbox dan delivery berstatus `done` dihapus setelah 30 hari oleh job harian di worker. Baris `dead` tidak dihapus otomatis.
- PLT2: delivery `dead` dilihat dan dijadwalkan ulang lewat command CLI di image API, bukan endpoint HTTP.

### 8. Storybook

Storybook dipublikasikan ke Cloudflare Pages dari `main` lewat GitHub Actions, tanpa pembatasan akses karena kodenya sudah public. VPS tidak terbebani.

## Konsekuensi

### Positif

- Biaya server sekitar Rp318.000 per bulan untuk staging dan production.
- Image production sama persis dengan yang diuji di staging.
- Pola yang sama dipakai untuk sistem cafe, dengan VPS production sendiri.

### Negatif / Trade-off

- Satu VPS production adalah satu titik gagal. Gangguan server berarti downtime sampai dipulihkan.
- Keamanan dan update server diurus sendiri.
- Google Drive tidak didukung langsung oleh pgBackRest, sehingga butuh rclone dan OAuth.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Sync berhenti tanpa diketahui (token dicabut, kuota penuh) | Sinyal Healthchecks.io, tes restore bulanan |
| VPS dibobol, token rclone dipakai menghapus backup | Akun khusus, scope `drive.file`, unduhan salinan berkala ke tempat lain; ditinjau saat pindah ke R2 |
| Kuota Drive gratis (15 GB, termasuk Trash) penuh | Pantau ukuran repository, kosongkan Trash berkala |
| Kunci SSH deploy bocor | User khusus, kunci dibatasi ke script deploy, kunci dirotasi |
| Pemulihan melebihi RTO | Diukur di tes restore; bila gagal, pakai snapshot VPS atau ganti target backup |
| RAM staging tidak cukup setelah sistem cafe masuk | Naik ke paket 4 GB |

## Tindak Lanjut

- [ ] Task CD: Dockerfile, Compose, konfigurasi Nginx, CSP, workflow deploy, publish Storybook.
- [ ] Task backup: image PostgreSQL dengan pgBackRest, rclone, alarm, runbook restore, tes restore.
- [ ] Task observability: uptime, alarm disk, rotasi log.
- [ ] Task operasi outbox: PLT1 dan PLT2.
- [ ] Beli domain dan siapkan akun Cloudflare serta akun Google khusus backup.
- [ ] Konfirmasi ke manajemen Yuli bahwa aplikasinya boleh memakai domain Seduhan Jodi.

## Kapan Ditinjau Ulang

- Downtime beberapa jam tidak lagi bisa diterima.
- Pemakaian RAM atau disk production rutin di atas 80%.
- Repository backup mendekati kuota Drive, atau tes restore gagal memenuhi RTO.
- Repository menjadi private (image dan pengaturan GitHub Environment perlu disesuaikan).
- Sistem cafe mulai di-deploy.

## Referensi

- [Biznet Gio NEO Lite](https://www.biznetgio.com/product/neo-lite)
- [rclone Google Drive](https://rclone.org/drive/)
- [Harga Cloudflare R2](https://developers.cloudflare.com/r2/pricing/)
