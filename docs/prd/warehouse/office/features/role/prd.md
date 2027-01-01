# PRD Fitur: Role dan Permission

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Office |
| **Kode ID** | `WRH-OFC-ROL` |
| **PRD global area** | [../../prd.md](../../prd.md) |
| **Status** | Draft |
| **Versi** | 0.3 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Approver (client)** | Owner |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2027-01-01 |
| **Fase rilis** | Fase 0–1 |
| **Dokumen terkait** | [User stories](./user-stories.md), [spek modul `org`](../../../../../architecture/modules/org.md), [User](../user/prd.md), rule `rbac-lookup.md` |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal. Aturan bersama dipindah ke spek modul `org` (ADR-0013) |
| 0.2 | 2026-12-27 | Developer warehouse | Role bawaan dibuat perintah setup dari katalog yang di-seed migration (kontrak `org-contract.md` bagian 5.7 dan 10) |
| 0.3 | 2027-01-01 | Developer warehouse | Tautan ke user stories |

---

## 1. Latar Belakang dan Masalah

Setiap fitur memeriksa **permission** (misalnya "membuat PO"), bukan nama jabatan (BR-CORE-ORG-019). Permission dikelompokkan dalam **role** yang diberikan ke user. Sistem menyediakan role bawaan sebagai titik awal, dan admin boleh membuat role sendiri jika struktur jabatan di Yuli berbeda.

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| Siap pakai sejak instalasi | Role bawaan tersedia tanpa konfigurasi | Ya |
| Fleksibel | Admin bisa membuat role baru tanpa developer | Ya |

## 3. Di Luar Scope (Non-Goals)

- Permission per baris data (misalnya hanya PO yang dibuat sendiri). Pembatasan data mengikuti scope company, outlet, dan lokasi (rule `multi-outlet.md`) dan aturan di PRD fitur masing-masing.
- Approval bertingkat berbasis nilai: ditulis di PRD fitur yang membutuhkannya (misalnya PO).
- Role dari IdP saat SSO: role selalu lokal (rule `go-authentication.md` bagian 6).

## 4. Pengguna dan Persona

| Persona | Kebutuhan utama di fitur ini |
|---|---|
| Admin sistem | Memakai role bawaan, membuat role khusus |
| Owner | Memastikan akses sesuai tanggung jawab |

## 5. Ringkasan Fitur

| Fitur | Deskripsi singkat | Prioritas | Fase |
|---|---|---|---|
| Role bawaan | Role yang disediakan sistem, tidak bisa dihapus | Must | 1 |
| Role buatan admin | Buat, ubah, nonaktifkan role dari daftar permission | Must | 1 |
| Daftar permission | Permission dikelompokkan per area dan fitur, dengan nama yang mudah dipahami | Must | 1 |
| Lihat user per role | Siapa saja yang memegang role tertentu | Should | 1 |

## 6. Alur Pengguna (User Flow)

```mermaid
flowchart LR
    A[Admin: Role] --> B{Role bawaan cukup?}
    B -- Ya --> C[Pakai role bawaan saat membuat user]
    B -- Tidak --> D[Buat role baru atau salin role bawaan]
    D --> E[Centang permission per area dan fitur]
    E --> F[Simpan] --> C
```

## 7. Functional Requirements

| ID | Requirement | Prioritas | Catatan |
|---|---|---|---|
| FR-WRH-OFC-ROL-001 | Sistem harus menyediakan role bawaan saat instalasi (BR-WRH-OFC-ROL-001). | Must | Katalog di-seed migration; role dibuat perintah setup |
| FR-WRH-OFC-ROL-002 | Admin harus bisa melihat daftar role beserta jumlah user dan permission-nya. | Must | |
| FR-WRH-OFC-ROL-003 | Admin harus bisa membuat role baru dengan nama, deskripsi, dan permission yang dipilih dari daftar. | Must | |
| FR-WRH-OFC-ROL-004 | Admin harus bisa membuat role baru dengan menyalin role yang ada sebagai titik awal. | Should | |
| FR-WRH-OFC-ROL-005 | Admin harus bisa mengubah nama, deskripsi, dan permission role buatan admin. | Must | |
| FR-WRH-OFC-ROL-006 | Admin harus bisa menonaktifkan role buatan admin yang tidak dipegang user aktif. | Must | |
| FR-WRH-OFC-ROL-007 | Daftar permission harus dikelompokkan per area dan fitur, dengan label bahasa Indonesia dan penjelasan singkat. | Must | |
| FR-WRH-OFC-ROL-008 | Perubahan permission pada role harus berlaku untuk semua pemegang role itu tanpa mengubah user satu per satu. | Must | |
| FR-WRH-OFC-ROL-009 | Sistem harus menyediakan lookup role aktif untuk form user. | Must | |

## 8. Business Rules

Aturan role dan permission yang sama di kedua sistem ada di [spek modul `org`](../../../../../architecture/modules/org.md) bagian 2.3 (BR-CORE-ORG-019 sampai 025). Aturan khusus sistem warehouse:

| ID | Aturan | Contoh |
|---|---|---|
| BR-WRH-OFC-ROL-001 | Role bawaan sistem warehouse: **Owner** (semua permission), **Admin** (Office dan semua master data), **Staf gudang**, **Purchasing**, **Admin penjualan**, **Finance**. Permission tiap role bawaan ditetapkan di bagian "Role dan Permission" PRD fitur masing-masing. | Staf gudang mendapat permission penerimaan barang dan stock opname (PRD Inventory). |

## 9. Non-Functional Requirements

Mengikuti [spek modul `org`](../../../../../architecture/modules/org.md) bagian 3 (audit perubahan role, cache permission).

## 10. Role dan Permission

| Aksi | Permission | Admin | Owner |
|---|---|---|---|
| Lihat role dan permission | `org.role.view` | ✅ | ✅ |
| Buat, ubah, nonaktifkan role buatan admin | `org.role.manage` | ✅ | ✅ |
| Ubah permission role bawaan (selain Owner dan Admin) | (khusus Owner) | ❌ | ✅ |
| Beri `org.role.manage` atau `org.user.manage` ke role lain | (khusus Owner) | ❌ | ✅ |

## 11. Data dan Integrasi

### 11.1 Entitas Data Utama

Role, permission, dan role-permission: [spek modul `org`](../../../../../architecture/modules/org.md) bagian 4. Permission modul `org`: spek bagian 5.

### 11.2 Event yang Diterbitkan dan Dikonsumsi

Tidak ada.

### 11.3 Integrasi Eksternal

Tidak ada.

## 12. Laporan

| Laporan | Isi | Filter | Pengguna |
|---|---|---|---|
| Matriks role dan permission | Role × permission | Area | Admin, owner |

## 13. Edge Case dan Penanganan Error

| Situasi | Perilaku yang diharapkan |
|---|---|
| Menonaktifkan role yang masih dipegang user aktif | Ditolak, dengan daftar user pemegangnya |
| Fitur baru menambah permission | Owner otomatis memilikinya (BR-CORE-ORG-021). Role lain tidak, sampai diberikan admin atau owner |
| Permission dihapus oleh modul (fitur dihentikan) | Permission ditandai tidak berlaku dan tidak lagi tampil, tanpa mengubah riwayat audit |

## 14. Acceptance Criteria

- [ ] Role bawaan sistem Yuli tersedia setelah instalasi.
- [ ] Admin bisa membuat role dari daftar permission yang dikelompokkan per area.
- [ ] Role bawaan tidak bisa dihapus atau diganti nama.
- [ ] Owner selalu punya semua permission, termasuk permission baru.
- [ ] Admin tidak bisa memberi permission pengelolaan user dan role ke role lain.
- [ ] Perubahan role tercatat di audit.

## 15. Dependensi dan Risiko

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | Setiap PRD fitur menetapkan permission dan role bawaannya | Tinggi | Bagian "Role dan Permission" wajib di setiap PRD fitur |
| Risiko | Terlalu banyak permission membingungkan admin | Sedang | Pengelompokan per area dan fitur, label yang jelas, role bawaan sebagai titik awal |

## 16. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Apakah role bawaan sistem Yuli sudah sesuai jabatan di Yuli? | Manajemen Yuli | Terbuka | Sama dengan OFC1 |

## 17. Lampiran

Tidak ada.
