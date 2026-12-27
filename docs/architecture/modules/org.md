# Spek Modul Bersama: `org` (Auth, User, Role, Company)

| | |
|---|---|
| **Modul** | `packages/go-core/modules/org` |
| **Kode ID** | `CORE-ORG` |
| **Dipakai oleh** | Sistem warehouse (`apps/warehouse-api`) dan sistem cafe (`apps/cafe-api`) |
| **Status** | Draft |
| **Versi** | 0.3 |
| **Pemilik** | Bersama (ADR-0011): inti dibangun developer sistem warehouse (ADR-0014); ekstensi khusus cafe oleh developer sistem cafe; setiap perubahan direview developer lainnya |
| **Terakhir diperbarui** | 2026-12-27 |
| **Dokumen terkait** | [ADR-0010](../adr/0010-separate-systems-per-management.md), [ADR-0011](../adr/0011-team-split-and-module-ownership.md), [ADR-0014](../adr/0014-org-module-built-by-warehouse-developer.md), [ADR-0013](../adr/0013-docs-per-system.md), rule `go-authentication.md`, rule `rbac-lookup.md`, [kontrak teknis `org-contract.md`](./org-contract.md), PRD Office [warehouse](../../prd/warehouse/office/prd.md) dan cafe (menyusul) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal, dari keputusan auth A1–A11 dengan owner |
| 0.2 | 2026-12-27 | Tech lead project | Company dan lokasi: BR-CORE-ORG-026 sampai 029, atribut company dan lokasi, permission `org.company_tax.manage` (dari PRD `WRH-OFC-CMP`), ditambahkan ke BR-CORE-ORG-024 |
| 0.3 | 2026-12-27 | Developer warehouse | Login dengan email atau username (BR-CORE-ORG-001, 004, 006, 007, 011, NFR-CORE-ORG-003, data user dan percobaan login); kontrak teknis di [`org-contract.md`](./org-contract.md) (issue #65); masa toleransi refresh (BR-008), proteksi akun Owner (BR-017), pengecualian Owner (BR-019), `owner_only_grant` (BR-024) |

---

## 1. Tujuan Dokumen

Spek ini berisi **perilaku modul `org` yang sama di kedua sistem**: login, sesi, user, role, permission, serta company dan lokasi. Kodenya satu, jadi aturannya ditulis sekali di sini (ADR-0013).

- PRD Office setiap sistem berisi kebutuhan pengguna sistem itu dan **merujuk** aturan di sini, tanpa menyalinnya.
- Kebutuhan yang hanya dipakai satu sistem (misalnya role per outlet atau PIN staff di sistem cafe) **tidak** ditulis di sini, melainkan di PRD sistem itu.
- Jika satu sistem butuh nilai berbeda, aturannya menjadi **opsi konfigurasi** di spek ini. Kode tidak boleh bercabang berdasarkan nama sistem atau company.
- Perubahan spek ini lewat PR yang direview pemilik kedua sistem.

Setiap sistem tetap punya **data sendiri**: user, role, dan sesi disimpan di database sistem masing-masing (ADR-0010).

## 2. Business Rules

### 2.1 Identitas dan login

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-ORG-001 | Login memakai **username atau email** di satu isian. Setiap user wajib punya username (3 sampai 50 karakter: huruf kecil, angka, titik, garis bawah, strip; diawali huruf atau angka); email opsional. Isian yang memuat `@` dicari sebagai email, selain itu sebagai username. Keduanya dibandingkan tanpa membedakan huruf besar-kecil dan tanpa spasi di awal atau akhir. | ` Budi@Yuli.id ` = `budi@yuli.id`; staf gudang tanpa email login dengan `andi.gudang` |
| BR-CORE-ORG-002 | Password minimal 8 karakter, maksimal 72 byte (batas bcrypt), mengandung minimal 1 huruf besar, 1 angka, dan 1 karakter spesial. Password baru tidak boleh sama dengan password saat ini. | `Gudang#2026` valid. `gudang2026` tidak valid. |
| BR-CORE-ORG-003 | Access token berlaku 15 menit. Sesi berakhir jika tidak dipakai 7 hari, atau 30 hari sejak login. Angka ini konfigurasi server dengan nilai bawaan tersebut. | Login lalu tidak dibuka 8 hari: harus login ulang. |
| BR-CORE-ORG-004 | Penguncian dihitung per user (username dan email milik user yang sama berbagi hitungan), atau per isian bila tidak dikenali: gagal ke-5 berturut-turut mengunci 15 menit. Login berhasil mereset hitungan. Selama terkunci, percobaan berikutnya tidak memperpanjang kunci dan password tidak dicek. Angka ini konfigurasi server. | Gagal 5 kali pukul 10.00: terkunci sampai 10.15. |
| BR-CORE-ORG-005 | Satu user boleh punya beberapa sesi aktif sekaligus. | Laptop dan tablet gudang |
| BR-CORE-ORG-006 | Menonaktifkan user, mereset password-nya oleh admin, atau mengubah username atau email-nya mencabut semua sesi user itu. Mengganti password sendiri mencabut semua sesi lain, kecuali sesi yang sedang dipakai. | |
| BR-CORE-ORG-007 | Pesan gagal login selalu sama ("Email/username atau password salah") untuk username atau email tidak terdaftar, password salah, dan user nonaktif. Pengecualian: akun terkunci menampilkan waktu buka kunci. | |
| BR-CORE-ORG-008 | Setiap refresh mengganti refresh token (rotasi). Refresh token lama yang dipakai lagi ditolak, dan seluruh sesi itu dicabut. Pengecualian: token yang baru saja dirotasi oleh request lain kurang dari 30 detik sebelumnya (dua tab browser me-refresh bersamaan) ditolak tanpa mencabut sesi, dan aplikasi mengulang refresh sekali. | Deteksi token dicuri |
| BR-CORE-ORG-009 | Identitas login disimpan terpisah dari user (`org.user_identities`), sehingga cara login lain (SSO) bisa ditambahkan tanpa mengubah user (rule `go-authentication.md` bagian 6). | |

### 2.2 User

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-ORG-010 | User dan sesinya milik satu sistem. Akun di satu sistem tidak berlaku di sistem lain. | Owner punya akun terpisah di setiap sistem. |
| BR-CORE-ORG-011 | Username dan email (bila diisi) masing-masing unik di dalam satu sistem, termasuk terhadap user nonaktif. | Username atau email staf yang keluar tidak bisa dipakai user baru; aktifkan kembali user lama jika orangnya sama. |
| BR-CORE-ORG-012 | User tidak pernah dihapus, hanya dinonaktifkan, supaya riwayat dokumen dan audit tetap merujuk user yang sama. | |
| BR-CORE-ORG-013 | Password sementara (saat user dibuat atau direset admin) dibuat acak oleh sistem, minimal 12 karakter, memenuhi BR-CORE-ORG-002, ditampilkan sekali, dan menandai user wajib ganti password. | |
| BR-CORE-ORG-014 | User yang wajib ganti password tidak bisa memakai fitur lain sebelum menggantinya. | |
| BR-CORE-ORG-015 | User tidak bisa menonaktifkan dirinya sendiri. | |
| BR-CORE-ORG-016 | Setiap sistem selalu punya minimal satu user aktif dengan role Owner. Owner terakhir tidak bisa dinonaktifkan dan role Owner-nya tidak bisa dilepas. | |
| BR-CORE-ORG-017 | Hanya Owner yang bisa memberi atau melepas role Owner, dan hanya Owner yang bisa mengubah, menonaktifkan, mengaktifkan kembali, atau mereset password user yang memegang role Owner. | Admin tidak bisa menaikkan dirinya menjadi Owner, dan tidak bisa mengubah username owner lain. |
| BR-CORE-ORG-018 | Akun owner pertama dibuat lewat perintah setup di server, yang hanya berjalan jika sistem belum punya user. Akun ini juga akses darurat lokal saat SSO kelak dipakai. | |

### 2.3 Role dan permission

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-ORG-019 | Akses selalu diperiksa berdasarkan **permission**, tidak pernah berdasarkan nama role, dan tidak ada role yang melewati pemeriksaan. Satu-satunya pengecualian adalah aturan khusus Owner di modul `org` (BR-CORE-ORG-017, 022, 024), yang memeriksa apakah pelaku memegang role bawaan Owner. | |
| BR-CORE-ORG-020 | Kode permission berbentuk `<modul>.<sumber>.<aksi>`, hanya dibuat oleh migration modul (tidak oleh admin), dengan label bahasa Indonesia dan kelompok untuk editor role. | `procurement.purchase_order.approve` |
| BR-CORE-ORG-021 | Role Owner selalu memegang semua permission, termasuk permission baru dari fitur yang ditambahkan kemudian. | |
| BR-CORE-ORG-022 | Role bawaan (ditetapkan di PRD Office tiap sistem) tidak bisa dihapus, diganti nama, atau dinonaktifkan. Permission role bawaan selain Owner dan Admin boleh diubah oleh Owner. | |
| BR-CORE-ORG-023 | Admin boleh membuat role sendiri dari daftar permission. Nama role unik di dalam satu sistem. Role yang masih dipegang user aktif tidak bisa dinonaktifkan. | |
| BR-CORE-ORG-024 | Hanya Owner yang bisa memberi permission pengelolaan user dan role (`org.user.manage`, `org.role.manage`) dan permission status pajak (`org.company_tax.manage`) ke role lain. Permission seperti ini ditandai `owner_only_grant` di katalog; yang diperiksa hanya kode yang ditambah atau dilepas, sehingga Admin tetap bisa mengubah bagian lain role yang sudah memegangnya. | Admin tidak bisa memasukkan `org.company_tax.manage` ke role buatannya |
| BR-CORE-ORG-025 | User boleh memegang lebih dari satu role. Permission efektif adalah gabungan semua role aktifnya. | |

### 2.4 Company dan lokasi

| ID | Aturan | Contoh |
|---|---|---|
| BR-CORE-ORG-026 | Setiap sistem punya tepat satu company, dibuat oleh perintah setup (BR-CORE-ORG-018). Company tidak bisa ditambah atau dihapus dari aplikasi. | |
| BR-CORE-ORG-027 | Lokasi tidak pernah dihapus, supaya stok dan dokumen tetap merujuk lokasi yang sama. Kode lokasi unik di dalam satu company. Berapa lokasi yang boleh ada dan apakah lokasi bisa ditambah atau dinonaktifkan ditetapkan di PRD Office tiap sistem. | Warehouse: tepat satu gudang. Cafe: satu lokasi per outlet |
| BR-CORE-ORG-028 | Company menyimpan **status PKP** dan **tanggal pengukuhan PKP**; inilah sumber konfigurasi PPN per sistem (`tax_enabled`, BR-CORE-PROCUREMENT-034). PPN berlaku untuk dokumen yang dibuat saat PKP aktif dan bertanggal sama dengan atau setelah tanggal pengukuhan. Dokumen yang membutuhkan status pajak menyimpan salinannya saat dibuat, sehingga perubahan status tidak mengubah dokumen lama. Status PKP diubah dengan permission `org.company_tax.manage`, terpisah dari `org.company.manage`. | PKP sejak 1 Maret 2027: invoice tanggal 28 Februari tanpa PPN |
| BR-CORE-ORG-029 | Modul lain membaca profil company, status pajak, dan lokasi lewat query interface modul `org` (rule `go-architecture.md`), tidak lewat tabel. Tabel modul lain boleh punya FK ke `org.locations` (ADR-0008). | |

## 3. Non-Functional Requirements

| ID | Kategori | Requirement |
|---|---|---|
| NFR-CORE-ORG-001 | Keamanan | Password dan password sementara disimpan dengan bcrypt (cost 10 atau lebih), tidak pernah dicatat di log, dikirim balik, atau disimpan dalam bentuk asli. |
| NFR-CORE-ORG-002 | Keamanan | Refresh token hanya di cookie `HttpOnly`, `Secure`, `SameSite=Strict` untuk aplikasi web, dan disimpan di database sebagai hash. Access token di memori aplikasi web saja. |
| NFR-CORE-ORG-003 | Keamanan | Waktu respons login gagal tidak membocorkan apakah username atau email terdaftar (verifikasi hash tetap dijalankan untuk isian yang tidak dikenali). |
| NFR-CORE-ORG-004 | Keamanan | Endpoint refresh dan logout memeriksa header `Origin` terhadap daftar origin aplikasi web sistem itu. Token tidak pernah dicatat di log. |
| NFR-CORE-ORG-005 | Audit | Login berhasil dan gagal, logout, ganti dan reset password, perubahan user (nilai sebelum dan sesudah), penugasan role, serta perubahan role dan permission tercatat dengan pelaku, waktu, IP, dan perangkat. |
| NFR-CORE-ORG-006 | Privasi | Lookup user hanya berisi ID dan nama (rule `rbac-lookup.md`). |
| NFR-CORE-ORG-007 | Performa | Login dan refresh < 1 detik di server. Pemeriksaan permission per request memakai cache yang dibersihkan saat role atau penugasan berubah. |
| NFR-CORE-ORG-008 | Ketersediaan | Login lokal tidak bergantung pada layanan pihak ketiga. |

## 4. Data

| Entitas | Atribut kunci | Keterangan |
|---|---|---|
| Company (`org.companies`) | `id`, `name` (nama tampilan), `legal_name`, `address`, `city`, `postal_code`, `phone`, `email`, `npwp` (angka saja), `is_pkp`, `pkp_since`, `created_at`, `updated_at`, `updated_by` | Satu company per sistem (BR-CORE-ORG-026). Logo menyusul setelah ADR penyimpanan file |
| Lokasi (`org.locations`) | `id`, `company_id`, `type` (`warehouse`, `outlet`), `code`, `name`, `address`, `city`, `postal_code`, `phone`, `status`, `updated_at`, `updated_by` | Di schema `org` supaya tabel stok modul lain boleh merujuknya (ADR-0008). Kode unik per company |
| User (`org.users`) | `id`, `company_id`, `name`, `username`, `email` (opsional), `status` (`active`, `inactive`), `must_change_password`, `last_login_at`, `created_by`, `updated_by` | Username dan email unik per company, tidak peka huruf besar-kecil |
| Identitas login (`org.user_identities`) | `user_id`, `provider` (`password`, kelak `oidc`), `subject`, `password_hash`, `password_changed_at` | Unik per (`provider`, `subject`) |
| Sesi (`org.sessions`) | `id`, `user_id`, `refresh_token_hash`, `user_agent`, `ip`, `created_at`, `last_used_at`, `expires_at`, `revoked_at`, `revoked_reason` | |
| Percobaan login (`org.login_attempts`) | `identifier` (username atau email yang dicoba), `user_id`, `succeeded`, `failure_reason`, `ip`, `user_agent`, `created_at` | Masa simpan: pertanyaan 2 |
| Role (`org.roles`) | `id`, `company_id`, `code` (role bawaan), `name`, `description`, `is_system`, `status` | |
| Permission (`org.permissions`) | `code`, `module`, `label`, `description`, `group` | Di-seed migration setiap modul |
| Role-permission (`org.role_permissions`) | `role_id`, `permission_code` | |
| User-role (`org.user_roles`) | `user_id`, `role_id`, `outlet_id` | `outlet_id` kosong di sistem tanpa outlet. Penugasan per outlet adalah kebutuhan sistem cafe |

## 5. Permission Modul `org`

| Kode | Label |
|---|---|
| `org.user.view` | Lihat user |
| `org.user.manage` | Kelola user (buat, ubah, nonaktifkan, aktifkan kembali) |
| `org.user.reset_password` | Reset password user lain |
| `org.role.view` | Lihat role dan permission |
| `org.role.manage` | Kelola role |
| `org.login_history.view` | Lihat riwayat login semua user |
| `org.company.manage` | Kelola pengaturan company dan lokasi |
| `org.company_tax.manage` | Ubah status pajak company (PKP, tanggal pengukuhan, NPWP saat PKP aktif) |

## 6. Event

| Event | Keterangan |
|---|---|
| `org.user_deactivated` | Modul yang menyimpan user sebagai approver atau penanggung jawab bisa bereaksi |

## 7. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Apakah angka sesi dan penguncian perlu bisa diubah per sistem lewat menu, atau cukup konfigurasi server? | Owner | Terbuka | Usulan: konfigurasi server |
| 2 | Berapa lama riwayat login disimpan? | Owner | Terbuka | Usulan: 1 tahun |
