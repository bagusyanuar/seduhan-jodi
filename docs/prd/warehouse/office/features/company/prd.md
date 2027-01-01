# PRD Fitur: Company dan Lokasi

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Office |
| **Kode ID** | `WRH-OFC-CMP` |
| **PRD global area** | [../../prd.md](../../prd.md) |
| **Status** | Draft |
| **Versi** | 0.2 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Approver (client)** | Owner |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2027-01-01 |
| **Fase rilis** | Fase 0–1 |
| **Dokumen terkait** | [User stories](./user-stories.md), [spek modul `org`](../../../../../architecture/modules/org.md), [Login dan sesi](../auth/prd.md) (perintah setup, FR-WRH-OFC-AUT-016), [Purchase order](../../../inventory/features/purchase-order/prd.md), [PRD Distribution](../../../distribution/prd.md), [PRD Finance](../../../finance/prd.md), [platform](../../../../../architecture/platform.md) bagian 3 (`APP_TIMEZONE`) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-27 | Tech lead project | Draft awal: profil company, status pajak, satu lokasi gudang. Keputusan: zona waktu tetap di konfigurasi server, status PKP disimpan di sini, company dan lokasi dibuat perintah setup, logo menyusul |
| 0.2 | 2027-01-01 | Developer warehouse | Tautan ke user stories |

---

## 1. Latar Belakang dan Masalah

Dokumen yang keluar dari sistem warehouse (PO ke supplier, surat jalan, dan invoice ke customer) harus memuat identitas usaha Yuli: nama badan usaha, alamat, kontak, dan NPWP. PO juga butuh alamat gudang sebagai tujuan kirim. Tanpa satu tempat untuk data ini, setiap fitur akan menyimpan salinannya sendiri dan isinya bisa berbeda.

Status PKP Yuli juga belum diketahui (G10). Tagihan supplier, invoice, dan jurnal menyiapkan PPN sebagai konfigurasi yang belum aktif (BR-CORE-PROCUREMENT-034, BR-WRH-DST-013, BR-WRH-FIN-008). Fitur ini menjadi tempat menyimpan status itu, supaya saat G10 terjawab cukup diubah di satu layar.

Sistem warehouse hanya punya satu company dan satu gudang (ADR-0010, `docs/prd/overview.md`).

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| Identitas usaha konsisten di semua dokumen | Fitur yang menyimpan salinan identitas usaha sendiri | 0 (semua membaca dari fitur ini) |
| Siap pakai sejak instalasi | Company dan lokasi gudang ada setelah perintah setup | Ya |
| Status pajak di satu tempat | Tempat yang menentukan apakah PPN aktif | 1 |

## 3. Di Luar Scope (Non-Goals)

- **Lebih dari satu company atau gudang.** Sistem warehouse punya tepat satu company dan satu lokasi gudang di fase 1. Menambah gudang butuh perubahan PRD Inventory.
- **Logo** di aplikasi dan dokumen: menyusul setelah ada keputusan penyimpanan file (ADR tersendiri). PDF di fase 1 memakai identitas teks.
- **Mengubah zona waktu dari layar.** Zona waktu bisnis adalah konfigurasi server `APP_TIMEZONE` (platform bagian 3), dipakai untuk periode nomor dokumen. Layar pengaturan hanya menampilkannya.
- **Mata uang.** Selalu IDR (rule `money-precision.md`).
- **Tarif dan pembulatan PPN, nomor seri faktur pajak.** Ditulis di fitur Finance `TAX` setelah G10 terjawab. Fitur ini hanya menyimpan status PKP.
- **Wizard pengaturan awal di web.** Company dan lokasi dibuat perintah setup; detailnya dilengkapi lewat layar pengaturan.

## 4. Pengguna dan Persona

| Persona | Kebutuhan utama di fitur ini |
|---|---|
| Owner (`OWN`) | Melengkapi identitas usaha setelah instalasi, mengubah status PKP |
| Admin sistem (`ADM`) | Memperbarui alamat, kontak, dan data gudang |
| Semua pengguna | Melihat nama usaha dan gudang di aplikasi dan dokumen |

## 5. Ringkasan Fitur

| Fitur | Deskripsi singkat | Prioritas | Fase |
|---|---|---|---|
| Profil company | Nama tampilan, nama badan usaha, alamat, telepon, email, NPWP | Must | 1 |
| Status pajak | Status PKP dan tanggal pengukuhan PKP | Must | 1 |
| Lokasi gudang | Nama, kode, alamat, telepon gudang | Must | 1 |
| Info sistem (baca saja) | Zona waktu bisnis dan mata uang | Should | 1 |
| Logo | Logo di aplikasi dan dokumen | Could | Menyusul |

## 6. Alur Pengguna (User Flow)

### 6.1 Instalasi sampai identitas lengkap

```mermaid
flowchart LR
    S[Perintah setup: company + lokasi gudang + owner] --> L[Owner login, ganti password]
    L --> P[Buka Pengaturan > Company]
    P --> I[Lengkapi nama badan usaha, alamat, kontak, NPWP]
    I --> G[Lengkapi data gudang]
    G --> D[Dokumen PO, surat jalan, invoice memakai identitas ini]
```

### 6.2 Mengubah status PKP

```mermaid
flowchart LR
    A[Owner buka Pengaturan > Pajak] --> B{Fitur TAX sudah tersedia?}
    B -- Tidak --> C[Saklar PKP tidak bisa diaktifkan, ada penjelasan]
    B -- Ya --> D{NPWP terisi?}
    D -- Tidak --> E[Ditolak: isi NPWP dulu]
    D -- Ya --> F[Isi tanggal pengukuhan PKP, konfirmasi]
    F --> G[Tersimpan + audit; dokumen baru mengikuti status baru]
```

## 7. Functional Requirements

| ID | Requirement | Prioritas | Catatan |
|---|---|---|---|
| FR-WRH-OFC-CMP-001 | Perintah setup harus membuat satu company (nama tampilan) dan satu lokasi bertipe `warehouse` bersama akun owner pertama. | Must | FR-WRH-OFC-AUT-016, BR-CORE-ORG-026 |
| FR-WRH-OFC-CMP-002 | User dengan `org.company.manage` harus bisa melihat dan mengubah profil company: nama tampilan, nama badan usaha, alamat, kota, kode pos, telepon, dan email. | Must | |
| FR-WRH-OFC-CMP-003 | User dengan `org.company.manage` harus bisa mengisi dan mengubah NPWP selama company belum PKP. Setelah PKP aktif, NPWP hanya bisa diubah dengan `org.company_tax.manage`. | Must | BR-WRH-OFC-CMP-002 |
| FR-WRH-OFC-CMP-004 | User dengan `org.company_tax.manage` harus bisa mengubah status PKP dan tanggal pengukuhan PKP, dengan dialog konfirmasi yang menjelaskan dampaknya ke dokumen baru. | Must | BR-WRH-OFC-CMP-003, BR-CORE-ORG-028 |
| FR-WRH-OFC-CMP-005 | User dengan `org.company.manage` harus bisa mengubah data lokasi gudang: nama, kode, alamat, kota, kode pos, dan telepon. | Must | BR-WRH-OFC-CMP-001 |
| FR-WRH-OFC-CMP-006 | Layar pengaturan harus menampilkan zona waktu bisnis (dari `APP_TIMEZONE`) dan mata uang (IDR) sebagai informasi baca saja. | Should | |
| FR-WRH-OFC-CMP-007 | Modul lain harus bisa membaca profil company, status pajak, dan data lokasi lewat query interface modul `org`, tanpa membaca tabelnya langsung. | Must | BR-CORE-ORG-029, rule `go-architecture.md` |
| FR-WRH-OFC-CMP-008 | Penyimpanan harus ditolak jika data sudah diubah orang lain sejak layar dibuka, dengan pesan untuk memuat ulang. | Must | Mencegah perubahan saling timpa |
| FR-WRH-OFC-CMP-009 | Semua user yang login harus bisa melihat nama tampilan company dan nama gudang (misalnya di header aplikasi), tanpa permission khusus. | Must | Bukan data rahasia |

## 8. Business Rules

Aturan company dan lokasi yang sama di kedua sistem ada di [spek modul `org`](../../../../../architecture/modules/org.md) (BR-CORE-ORG-026 sampai 029). Tambahan untuk sistem warehouse:

| ID | Aturan | Contoh |
|---|---|---|
| BR-WRH-OFC-CMP-001 | Sistem warehouse punya **tepat satu** lokasi bertipe `warehouse`. Lokasi itu tidak bisa ditambah, dinonaktifkan, atau dihapus dari layar. Kode lokasi unik, 2 sampai 10 huruf besar atau angka. | Kode `GDG` |
| BR-WRH-OFC-CMP-002 | NPWP disimpan hanya berisi angka, tanpa titik dan strip. Panjang yang diterima mengikuti jawaban pertanyaan terbuka 1. | Input `01.234.567.8-901.000` disimpan `012345678901000` |
| BR-WRH-OFC-CMP-003 | Status PKP hanya bisa diaktifkan jika NPWP terisi, tanggal pengukuhan PKP terisi, dan fitur Finance `TAX` (tarif dan pembulatan PPN) sudah tersedia. Sebelum `TAX` tersedia, saklar PKP terkunci dan PPN tetap tidak aktif di semua dokumen. | Saat G10 dijawab "PKP sejak 1 Maret 2027" tetapi `TAX` belum dirilis: status belum bisa diaktifkan |
| BR-WRH-OFC-CMP-004 | Status PKP yang berlaku adalah status saat dokumen **dibuat**, dan dokumen menyimpan salinannya (BR-CORE-ORG-028). Mengubah status PKP tidak mengubah dokumen yang sudah ada. | Tagihan supplier dibuat saat belum PKP tetap tanpa PPN walau PKP diaktifkan besoknya |

## 9. Non-Functional Requirements

NFR area berlaku (NFR-WRH-OFC-001 dan 002). Tambahan:

| ID | Kategori | Requirement |
|---|---|---|
| NFR-WRH-OFC-CMP-001 | Audit | Setiap perubahan profil company, status pajak, dan lokasi tercatat dengan pelaku, waktu, nilai sebelum dan sesudah (NFR-CORE-ORG-005). |
| NFR-WRH-OFC-CMP-002 | Performa | Pembacaan profil company dan status pajak oleh modul lain < 50 ms di server; boleh di-cache asal cache dibersihkan saat data berubah. |
| NFR-WRH-OFC-CMP-003 | Offline | Tidak berlaku: aplikasi web. |

## 10. Role dan Permission

| Aksi | Permission | Admin | Owner |
|---|---|---|---|
| Lihat nama company dan gudang | (semua user login) | ✅ | ✅ |
| Lihat dan ubah profil company dan lokasi gudang | `org.company.manage` | ✅ | ✅ |
| Ubah status PKP, tanggal PKP, dan NPWP saat PKP aktif | `org.company_tax.manage` | ❌ | ✅ |

Role bawaan lain (staf gudang, purchasing, admin penjualan, finance) tidak memegang kedua permission. Hanya Owner yang boleh memberikan `org.company_tax.manage` ke role lain, misalnya Finance (BR-CORE-ORG-024); Admin tidak bisa memasukkannya ke role buatannya.

## 11. Data dan Integrasi

### 11.1 Entitas Data Utama

| Entitas | Atribut kunci | Keterangan |
|---|---|---|
| Company (`org.companies`) | Lihat spek modul `org` bagian 4 | Satu baris per sistem |
| Lokasi (`org.locations`) | Lihat spek modul `org` bagian 4 | Satu baris bertipe `warehouse` di sistem ini |

### 11.2 Event yang Diterbitkan dan Dikonsumsi

Tidak ada. Modul lain membaca data saat dokumen dibuat (FR-WRH-OFC-CMP-007) dan menyimpan salinan yang dibutuhkan (BR-WRH-OFC-CMP-004).

Pemakai data fitur ini:

| Modul | Data yang dibaca | Untuk |
|---|---|---|
| `procurement` | Identitas usaha, alamat gudang, status pajak | PDF PO (tujuan kirim), PPN di tagihan supplier |
| `distribution` | Identitas usaha, alamat gudang, status pajak | Surat jalan, invoice, PPN di invoice |
| `finance` | Status pajak | Jurnal PPN masukan dan keluaran |
| `inventory` | ID lokasi gudang | Saldo dan mutasi stok (`location_id`) |

### 11.3 Integrasi Eksternal

Tidak ada.

## 12. Laporan

Tidak berlaku. Riwayat perubahan dilihat dari audit.

## 13. Edge Case dan Penanganan Error

| Situasi | Perilaku yang diharapkan |
|---|---|
| NPWP berisi huruf atau panjangnya tidak valid | Ditolak dengan pesan format yang benar |
| Mengaktifkan PKP tanpa NPWP atau tanggal pengukuhan | Ditolak dengan pesan field yang belum diisi |
| Mengaktifkan PKP sebelum fitur `TAX` tersedia | Saklar terkunci, dengan penjelasan |
| Tanggal pengukuhan PKP di masa depan | Diterima; dokumen tetap tanpa PPN sampai tanggal itu (BR-CORE-ORG-028) |
| Mematikan PKP | Diizinkan dengan `org.company_tax.manage` dan konfirmasi; dokumen lama tidak berubah |
| Dua admin mengubah pengaturan bersamaan | Yang menyimpan kedua ditolak dan diminta memuat ulang (FR-WRH-OFC-CMP-008) |
| Kode lokasi bentrok atau formatnya salah | Ditolak dengan pesan format |
| Profil company belum lengkap saat dokumen dicetak | PDF tetap tercetak dengan field yang ada; layar pengaturan menandai field yang kosong |

## 14. Acceptance Criteria

- [ ] Setelah perintah setup, company dan satu lokasi `warehouse` ada, dan owner bisa melengkapinya dari layar.
- [ ] Admin bisa mengubah profil company dan lokasi gudang, tetapi tidak bisa mengubah status PKP.
- [ ] Status PKP tidak bisa diaktifkan tanpa NPWP, tanggal pengukuhan, dan fitur `TAX`.
- [ ] Dokumen yang dibuat sebelum perubahan status PKP tidak berubah.
- [ ] Zona waktu dan mata uang tampil sebagai baca saja.
- [ ] Setiap perubahan tercatat di audit dengan nilai sebelum dan sesudah.
- [ ] Lokasi gudang tidak bisa ditambah, dinonaktifkan, atau dihapus.

## 15. Dependensi dan Risiko

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | Perintah setup (FR-WRH-OFC-AUT-016) | Tinggi: company dan lokasi tidak ada tanpanya | Dibangun bersama modul `org` di fase 0 |
| Dependensi | Fitur Finance `TAX` untuk mengaktifkan PKP | Sedang: PPN belum bisa dipakai | Saklar terkunci sampai `TAX` tersedia (BR-WRH-OFC-CMP-003) |
| Dependensi | ADR penyimpanan file untuk logo | Rendah | PDF fase 1 tanpa logo |
| Risiko | Status PKP diubah tanpa sengaja | Tinggi: PPN salah di dokumen baru | Permission terpisah, hanya Owner secara bawaan, dialog konfirmasi, audit |
| Risiko | Identitas usaha belum dilengkapi saat go-live | Dokumen keluar tanpa NPWP atau alamat | Checklist go-live: lengkapi pengaturan company sebelum opname awal |

## 16. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Format NPWP yang dipakai Yuli: 15 digit (format lama), 16 digit (format baru), atau keduanya diterima? | Owner, finance | Terbuka | Usulan: terima 15 dan 16 digit |
| 2 | Apakah Yuli PKP, dan sejak kapan? (G10) | Owner | Terbuka | Menentukan kapan saklar PKP diaktifkan |
| 3 | Saat dokumen lama dicetak ulang, identitas usaha yang dipakai: identitas saat dokumen dibuat, atau identitas terbaru? | Owner | Terbuka | Usulan: identitas terbaru; hanya status pajak yang disalin ke dokumen |
| 4 | Apakah alamat gudang sama dengan alamat kantor Yuli? | Manajemen Yuli | Terbuka | Jika sama, layar menyediakan tombol "salin dari alamat company" |

## 17. Lampiran

Keputusan desain 2026-12-27 (tech lead): zona waktu tetap di `APP_TIMEZONE`; status PKP, tanggal pengukuhan, dan NPWP disimpan di company dan menjadi sumber `tax_enabled` (BR-CORE-PROCUREMENT-034); company dan lokasi dibuat perintah setup tanpa wizard; logo menyusul setelah ADR penyimpanan file.
