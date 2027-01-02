# ADR-0017: Rilis staging dan production lewat command yang memasang git tag

| | |
|---|---|
| **Status** | Accepted |
| **Tanggal** | 2027-01-02 |
| **Pengambil keputusan** | Developer warehouse |
| **Dikonsultasikan ke** | Developer cafe (lewat review PR) |
| **Menggantikan** | ADR-0016, bagian 5: pemicu build dan deploy staging, serta cara memberi tag rilis production |
| **Terkait** | ADR-0012, ADR-0016 |

---

## Konteks

ADR-0016 men-deploy staging otomatis setiap merge ke `main`, dan production lewat tag rilis yang dipasang manual pada commit yang sudah berjalan di staging. Dalam praktik yang direncanakan, ada dua masalah:

- Staging berganti setiap ada merge, termasuk saat versi sebelumnya sedang diuji.
- Tag production harus diketik beserta SHA commit. Langkah ini merepotkan, dan tanpa SHA tag menempel ke commit yang salah.

ADR-0016 juga belum mengatur aturan nomor versi dan hotfix. Keputusan lain di ADR-0016 (server, container, domain, TLS, backup, observability, image dibangun sekali di GitHub Actions, persetujuan manual production) tetap berlaku.

## Faktor Pertimbangan

1. Yang dirilis ke production sama persis dengan yang diuji di staging.
2. Sedikit yang harus diketik dan diingat.
3. Developer yang menentukan kapan staging berubah.
4. Tidak menambah tool atau branch yang harus dipelihara.

## Opsi yang Dipertimbangkan

### Opsi 1: Staging otomatis per merge, tag production manual (ADR-0016)

- **Kelebihan:** tidak ada langkah manual untuk staging.
- **Kekurangan:** staging berganti saat sedang diuji, dan SHA harus diketik saat rilis.

### Opsi 2: Command lokal yang menghitung versi dan memasang git tag

- **Kelebihan:** tanpa SHA, nomor versi naik sendiri, staging hanya berubah saat diminta.
- **Kekurangan:** satu langkah manual untuk staging, dan script rilis harus dipelihara.

### Opsi 3: Tombol `workflow_dispatch` di GitHub Actions

- **Kelebihan:** tanpa script lokal, logika versi ada di satu tempat.
- **Kekurangan:** harus membuka GitHub atau mengetik command `gh` yang panjang.

## Keputusan

Kami memilih **Opsi 2**, karena memenuhi faktor 1 sampai 3 dengan satu command pendek. Tidak ada branch `development`: `main` adalah satu-satunya branch permanen.

### 1. Command

```bash
make release-dev APP=warehouse BUMP=minor   # build pertama di siklus baru
make release-dev APP=warehouse              # build berikutnya di siklus yang sama
make release-prod APP=warehouse             # promosikan build staging terakhir
```

`pnpm release:dev warehouse` dan `pnpm release:prod warehouse` memanggil script yang sama (`scripts/release.sh`). Command hanya memasang git tag lalu push. Build dan deploy tetap berjalan di GitHub Actions. Command dijalankan developer; AI agent hanya menjalankannya bila diminta.

### 2. Tag dan versi

| Git tag | Arti | Dijalankan di |
|---|---|---|
| `warehouse-vX.Y.Z-dev.N` | Build uji ke-N untuk versi X.Y.Z | Staging |
| `warehouse-vX.Y.Z` | Rilis | Production |

- Versi mengikuti SemVer dan terpisah per sistem (`warehouse-v...`, nanti `cafe-v...`). Satu versi berlaku untuk API dan web.
- `BUMP` dipilih dari isi perubahan sejak rilis terakhir: `patch` bila hanya `fix`, `minor` bila ada `feat`, `major` bila cara kerja pengguna berubah. Sebelum dipakai Yuli versinya `0.x`, dan go-live pertama `v1.0.0`.
- **Siklus terbuka** adalah versi `-dev` yang lebih tinggi dari rilis terakhir dan belum dirilis. Tanpa siklus terbuka, `BUMP` wajib diisi. Bila `BUMP` menghasilkan versi lebih tinggi daripada siklus terbuka (misalnya `feat` masuk ke siklus `patch`), siklus baru dimulai dari `dev.1`.
- Nomor versi tidak pernah dipakai ulang, dan tag tidak pernah dipindah atau dihapus (dijaga ruleset GitHub).

### 3. Pemeriksaan script

- `release-dev` memasang tag di `origin/main` terbaru, bukan di branch lokal.
- Menolak bila check CI commit itu gagal atau masih berjalan, atau commit itu sudah punya tag `-dev`.
- `release-prod` memasang tag pada commit `-dev` terakhir di siklus terbuka. Tanpa `HOTFIX=1`, hanya tag `-dev` yang commit-nya ada di `main` yang dilihat.
- Script menampilkan versi, commit, dan daftar perubahan, lalu meminta konfirmasi.

### 4. Image dan deploy

- Image dibangun saat tag `-dev` di-push, bukan setiap merge. Setiap commit dibangun satu kali, diberi tag `sha-<commit>` dan `vX.Y.Z-dev.N`.
- Tag rilis tidak membangun ulang. Workflow memastikan commit itu sudah berhasil di-deploy ke staging, lalu menambahkan tag `vX.Y.Z` pada image yang sama (digest sama). Bila image tidak ada, deploy gagal.
- Persetujuan manual lewat GitHub Environment tetap berlaku untuk production, sebelum backup dan migrate.
- Aplikasi menampilkan SHA yang ditanam saat build, dan nomor versi yang diberikan saat deploy, karena image dibangun sebelum tag rilis ada.
- Rollback memakai tombol workflow manual dengan input versi, mengikuti aturan ADR-0016 (tanpa migrate).

### 5. Hotfix

**Jalur utama:** perbaiki di `main` lewat PR, lalu `release-dev` dan `release-prod` seperti biasa.

**Jalur cadangan**, hanya bila `main` sedang tidak layak rilis:

1. Buat PR perbaikan ke `main` dan review seperti biasa.
2. Buat branch `hotfix/warehouse/<topik>` dari tag production, lalu cherry-pick perbaikan yang sudah direview.
3. Jalankan `release-dev` dengan mode hotfix pada branch itu, uji di staging, lalu `release-prod`.
4. Hapus branch setelah rilis.

Aturan jalur cadangan:

- Versinya patch berikutnya di atas rilis production yang belum dipakai tag apa pun.
- **Tidak boleh memuat migration.** Migration hotfix yang lebih baru akan membuat migration lama di `main` yang belum dirilis tidak pernah dijalankan di production. Bila butuh migration, pakai jalur utama.
- Deploy staging untuk hotfix melewati langkah migrate, karena schema staging sudah lebih baru.
- CI juga berjalan pada push ke branch `hotfix/**`.
- `make release-prod APP=warehouse HOTFIX=1` mengambil tag `-dev` terakhir dari branch hotfix yang sedang aktif, bukan dari `main`.

## Konsekuensi

### Positif

- Staging tidak berganti saat sedang diuji.
- Rilis tanpa mengetik SHA atau nomor versi.
- Nomor build (`dev.N`) mudah disebut saat melaporkan bug.
- Lebih sedikit image yang dibangun.

### Negatif / Trade-off

- Merge ke `main` tidak langsung terlihat di staging.
- Perubahan yang gagal saat build image baru ketahuan saat `release-dev`.
- Script rilis dan aturan versinya harus dipelihara dan diuji.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Script salah menghitung versi | Test untuk perhitungan versi, konfirmasi sebelum push, tag tidak bisa dipindah |
| `release-prod` mengambil build yang belum diuji | Script menampilkan nomor build dan perubahan, persetujuan manual di GitHub |
| Perbaikan hotfix tidak masuk `main` | Urutan jalur cadangan: PR ke `main` lebih dulu |

## Tindak Lanjut

- [ ] Task CD (dari ADR-0016) memakai alur ini: `scripts/release.sh`, target `make` dan script `pnpm`, workflow per tag, ruleset tag, tampilan versi, tombol rollback.
- [ ] Catat alur rilis di `.agents/team-workflow.md` saat script tersedia.

## Kapan Ditinjau Ulang

- Staging sering tertinggal jauh dari `main` karena `release-dev` jarang dijalankan.
- Lebih dari satu orang merilis sistem yang sama.
- Perlu memelihara lebih dari satu versi production sekaligus.

## Referensi

- [ADR-0016](./0016-hosting-deploy-backup.md)
- [Semantic Versioning](https://semver.org/)
