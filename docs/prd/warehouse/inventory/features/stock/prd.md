# PRD Fitur: Stok dan Kartu Stok

| | |
|---|---|
| **Sistem** | Warehouse (Yuli) |
| **Area** | Inventory |
| **Kode ID** | `WRH-INV-STK` |
| **PRD global area** | [../../prd.md](../../prd.md) |
| **Status** | Draft |
| **Versi** | 0.2 |
| **Pemilik dokumen** | Developer sistem warehouse |
| **Approver (client)** | Owner, manajemen Yuli |
| **Approver (internal)** | Tech lead project |
| **Terakhir diperbarui** | 2026-12-25 |
| **Fase rilis** | Fase 1 |
| **Dokumen terkait** | [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 2.7–2.11, [Barang dan satuan](../item/prd.md), [Integrasi](../../../../integrations.md) alur 5.1, 5.3, 6.1, user stories (menyusul) |

> PRD ini mewarisi aturan lintas fitur dari [PRD Inventory](../../prd.md) dan perilaku modul dari [spek modul `inventory`](../../../../../architecture/modules/inventory.md). Di sini hanya yang spesifik untuk sistem warehouse.

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-25 | Tech lead project | Draft awal, dari jawaban G9 (rata-rata bergerak), INV7 (stok tidak boleh minus), reservasi stok, dan FEFO sebagai usulan |
| 0.2 | 2026-12-25 | Tech lead project | Pertanyaan 1 terjawab di PRD Distribution |

---

## 1. Latar Belakang dan Masalah

Yuli perlu tahu kapan saja berapa stok setiap barang di gudang, berapa yang sudah dijanjikan ke customer, dan berapa yang masih bisa dijual. Tanpa angka stok tersedia, admin penjualan bisa mengonfirmasi pesanan yang tidak bisa dipenuhi. Tanpa kartu stok, selisih saat opname sulit ditelusuri asalnya.

Barang seperti susu dan sirup punya tanggal kadaluarsa. Barang yang kadaluarsa di gudang menjadi kerugian, jadi stok per batch dan urutan keluar kadaluarsa terdekat lebih dulu (FEFO) perlu didukung.

Nilai stok dibutuhkan owner dan finance untuk melihat modal yang tertahan di gudang dan untuk HPP penjualan.

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| Pesanan tidak melebihi stok | Pesanan dikonfirmasi yang gagal dikirim karena stok kurang | 0 per bulan |
| Selisih stok bisa ditelusuri | Selisih opname yang asal mutasinya bisa dijelaskan dari kartu stok | Ditetapkan owner |
| Kerugian kadaluarsa turun | Nilai barang kadaluarsa yang dibuang per bulan | Ditetapkan owner |
| Stok minimum terpantau | Barang di bawah minimum tanpa PO berjalan | Ditetapkan owner |

## 3. Di Luar Scope (Non-Goals)

- **Dokumen yang mengubah stok** dibahas di fiturnya masing-masing: penerimaan (`RCV`), retur pembelian (`RTN`), opname dan saldo awal (`OPN`), penyesuaian dan waste (`ADJ`), pesanan dan pengiriman customer (area Distribution). Fitur ini menyediakan saldo, mutasi, reservasi, dan valuasinya.
- **Jurnal persediaan dan HPP**: area Finance, dari event `inventory.stock_moved`.
- **Pembuatan PO otomatis** dari stok minimum: belum di fase 1. Fitur ini hanya menampilkan peringatan.
- **Posisi rak atau bin**: menunggu INV8.
- **Notifikasi** lewat email atau WhatsApp: peringatan tampil di aplikasi saja di fase 1.
- **Penutupan periode stok**: dibahas bersama area Finance.

## 4. Pengguna dan Persona

| Persona | Kebutuhan utama di fitur ini |
|---|---|
| Staf gudang (`GDG`) | Melihat stok fisik dan batch, kartu stok untuk menelusuri selisih |
| Purchasing (`PUR`) | Daftar barang di bawah minimum untuk membuat PO |
| Admin penjualan | Stok tersedia sebelum mengonfirmasi pesanan customer |
| Finance (`FNC`) | Nilai stok dan kartu stok bernilai |
| Owner (`OWN`) | Ringkasan nilai stok, barang di bawah minimum, barang hampir kadaluarsa |

## 5. Ringkasan Fitur

| Fitur | Deskripsi singkat | Prioritas | Fase |
|---|---|---|---|
| Posisi stok | Stok fisik, direservasi, tersedia, minimum per barang, dalam satuan dasar dan satuan campuran | Must | 1 |
| Kartu stok | Mutasi satu barang dalam satu periode dengan saldo berjalan | Must | 1 |
| Stok per batch | Rincian batch dan tanggal kadaluarsa | Must | 1 |
| Reservasi | Stok dicadangkan oleh pesanan customer yang dikonfirmasi | Must | 1 |
| Valuasi rata-rata bergerak | Nilai stok dan harga rata-rata per barang | Must | 1 |
| Peringatan stok minimum | Daftar dan penanda barang di bawah minimum | Must | 1 |
| Peringatan hampir kadaluarsa | Daftar batch yang mendekati atau lewat kadaluarsa | Must | 1 |
| Laporan stok | Posisi stok, nilai stok, mutasi, batch | Must | 1 |
| Ekspor | Semua laporan stok ke Excel | Should | 1 |

## 6. Alur Pengguna (User Flow)

### 6.1 Siklus stok di gudang Yuli

```mermaid
flowchart LR
    RCV[Penerimaan barang] -- event: stok + --> BAL[(Saldo stok gudang)]
    SO[Pesanan customer dikonfirmasi] -- event: reservasi --> BAL
    SHP[Pengiriman ke customer] -- event: stok −, lepas reservasi --> BAL
    OPN[Stock opname] -- selisih --> BAL
    ADJ[Penyesuaian / waste] --> BAL
    RTN[Retur ke supplier] -- event: stok − --> BAL
    BAL -- event: stok bergerak --> FIN[Finance: persediaan dan HPP]
    BAL -- di bawah minimum --> PUR[Purchasing: buat PO]
```

### 6.2 Cek stok sebelum konfirmasi pesanan

```mermaid
flowchart TD
    A[Admin penjualan: konfirmasi pesanan] --> B[Distribution membaca stok tersedia]
    B --> C{Cukup untuk semua baris?}
    C -- Ya --> D[Pesanan dikonfirmasi]
    D --> E[Event: reservasi dibuat, stok tersedia berkurang]
    C -- Tidak --> F[Ditolak, tampil stok tersedia per baris]
```

Penanganan stok kurang (tolak, kirim sebagian, atau backorder) ditetapkan di PRD Distribution (pertanyaan 1).

### 6.3 Pengiriman barang yang dilacak kadaluarsa

```mermaid
flowchart TD
    A[Staf gudang: siapkan pengiriman] --> B[Sistem mengusulkan batch FEFO]
    B --> C{Ambil batch usulan?}
    C -- Ya --> E[Simpan]
    C -- Tidak --> D[Pilih batch lain] --> E
    E --> F[Event: stok batch berkurang, penyimpangan FEFO dicatat]
```

## 7. Functional Requirements

| ID | Requirement | Prioritas | Catatan |
|---|---|---|---|
| FR-WRH-INV-STK-001 | Pengguna harus bisa melihat posisi stok semua barang di gudang: kode, nama, kategori, stok fisik, direservasi, tersedia, stok minimum, dan status (normal, di bawah minimum, minus). | Must | BR-CORE-INVENTORY-030 |
| FR-WRH-INV-STK-002 | Posisi stok harus bisa dicari (kode, nama, barcode), difilter (kategori, status stok, lacak kadaluarsa, barang aktif atau nonaktif), di-sort, dan dipaginasi dari server. | Must | NFR-WRH-INV-006 |
| FR-WRH-INV-STK-003 | Jumlah stok harus ditampilkan dalam satuan dasar dan dalam satuan campuran (misalnya "2 ktn 6 pcs"). | Must | BR-CORE-INVENTORY-042 |
| FR-WRH-INV-STK-004 | Pengguna dengan permission nilai stok harus melihat harga rata-rata dan nilai stok per barang, serta total nilai stok gudang. | Must | NFR-CORE-INVENTORY-008 |
| FR-WRH-INV-STK-005 | Pengguna harus bisa membuka kartu stok satu barang untuk satu periode: saldo awal, setiap mutasi (waktu, jenis, nomor dokumen sumber, batch, masuk, keluar, saldo berjalan), dan saldo akhir. | Must | |
| FR-WRH-INV-STK-006 | Kartu stok harus menampilkan kolom nilai (nilai mutasi, nilai saldo berjalan) hanya untuk pengguna dengan permission nilai stok. | Must | |
| FR-WRH-INV-STK-007 | Nomor dokumen di kartu stok harus bisa diklik untuk membuka dokumen sumbernya. | Should | |
| FR-WRH-INV-STK-008 | Detail stok barang yang dilacak kadaluarsa harus menampilkan rincian per batch: nomor batch, tanggal kadaluarsa, jumlah, dan sisa hari sampai kadaluarsa, diurutkan dari kadaluarsa terdekat. | Must | BR-CORE-INVENTORY-022 |
| FR-WRH-INV-STK-009 | Detail stok harus menampilkan daftar reservasi aktif: dokumen sumber, customer, jumlah, dan tanggal. | Must | BR-CORE-INVENTORY-029 |
| FR-WRH-INV-STK-010 | Sistem harus mencatat mutasi dari event dokumen sumber (penerimaan, pengiriman, retur pembelian) tepat sekali dan memperbarui saldo, nilai, dan batch. | Must | BR-CORE-INVENTORY-025, 033 |
| FR-WRH-INV-STK-011 | Sistem harus membuat dan melepas reservasi dari event pesanan customer (dikonfirmasi, dibatalkan) dan pengiriman. | Must | |
| FR-WRH-INV-STK-012 | Sistem harus menyediakan interface baca untuk modul lain: stok tersedia per barang, batch dengan usulan FEFO untuk jumlah tertentu, dan harga rata-rata. | Must | BR-CORE-INVENTORY-038 |
| FR-WRH-INV-STK-013 | Sistem harus menandai barang yang stok tersedianya di bawah minimum, dan menampilkan jumlahnya di dashboard gudang dan purchasing. | Must | BR-CORE-INVENTORY-041 |
| FR-WRH-INV-STK-014 | Daftar barang di bawah minimum harus menampilkan kekurangan terhadap minimum dan jumlah di PO yang masih berjalan (jika fitur `PRC` sudah tersedia). | Should | |
| FR-WRH-INV-STK-015 | Sistem harus menampilkan daftar batch yang hampir kadaluarsa dan yang sudah kadaluarsa, dengan batas hari dari pengaturan sistem. | Must | BR-CORE-INVENTORY-040, BR-WRH-INV-STK-004 |
| FR-WRH-INV-STK-016 | Barang dengan saldo minus harus muncul di daftar tindak lanjut, dengan mutasi yang membuatnya minus. | Must | BR-CORE-INVENTORY-028 |
| FR-WRH-INV-STK-017 | Layar stok harus menampilkan penanda bila ada mutasi dari dokumen lain yang masih diproses. | Should | NFR-CORE-INVENTORY-007 |
| FR-WRH-INV-STK-018 | Pengguna sebaiknya bisa mengekspor posisi stok, kartu stok, dan daftar batch ke Excel, dengan kolom nilai mengikuti permission. | Should | |
| FR-WRH-INV-STK-019 | Pengguna sebaiknya bisa melihat posisi stok pada tanggal tertentu di masa lalu (dihitung dari mutasi). | Should | Untuk tutup bulan |

## 8. Business Rules

Aturan saldo, mutasi, stok minus, reservasi, valuasi, batch, dan tampilan mengikuti [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 2.7–2.11 (BR-CORE-INVENTORY-022 sampai 042), dan aturan area BR-WRH-INV-001 sampai 004 dan 011. Konfigurasi dan aturan khusus sistem warehouse:

| ID | Aturan | Contoh |
|---|---|---|
| BR-WRH-INV-STK-001 | Sistem warehouse **tidak mengizinkan stok minus** (konfigurasi BR-CORE-INVENTORY-027, INV7). Penyesuaian, waste, retur pembelian, dan pengiriman yang melebihi stok ditolak saat dibuat. | Stok 10 `pcs`, pengiriman 12 `pcs` ditolak dengan pesan "Stok tidak cukup: tersedia 10 pcs". |
| BR-WRH-INV-STK-002 | Sistem warehouse memakai **rata-rata bergerak** (konfigurasi BR-CORE-INVENTORY-031, G9). | Lihat contoh BR-CORE-INVENTORY-033. |
| BR-WRH-INV-STK-003 | Pesanan customer yang dikonfirmasi **mereservasi stok**; pengiriman mengurangi stok fisik dan melepas reservasi sejumlah yang dikirim. Pesanan yang dibatalkan melepas sisa reservasinya. | Stok fisik 120, pesanan A 50 dikonfirmasi: tersedia 70. Pengiriman A 50: fisik 70, direservasi 0, tersedia 70. |
| BR-WRH-INV-STK-004 | Usulan: batas hampir kadaluarsa **30 hari** (konfigurasi BR-CORE-INVENTORY-040), dan batch yang sudah kadaluarsa **tidak boleh dikirim ke customer**, hanya dicatat sebagai waste atau diretur ke supplier (konfigurasi BR-CORE-INVENTORY-039). Menunggu konfirmasi (pertanyaan 2 dan 3). | |
| BR-WRH-INV-STK-005 | Usulan FEFO boleh diganti staf gudang (BR-CORE-INVENTORY-038). Laporan penyimpangan FEFO tersedia untuk owner. | Usulan batch `A12` (kadaluarsa Maret), staf mengambil `B07` (April) karena `A12` di tumpukan belakang: tercatat sebagai penyimpangan. |

## 9. Non-Functional Requirements

Mengikuti NFR area (NFR-WRH-INV-001 sampai 007) dan [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 3.

| ID | Kategori | Requirement |
|---|---|---|
| NFR-WRH-INV-STK-001 | Performa | Posisi stok dan kartu stok satu barang untuk periode satu bulan tampil dalam < 2 detik pada volume yang ditetapkan setelah INV1. |
| NFR-WRH-INV-STK-002 | Konsistensi | Mutasi dari event muncul di stok dalam < 10 detik dalam kondisi normal (BR-SYS-002). |
| NFR-WRH-INV-STK-003 | Integritas | Tersedia pemeriksaan berkala (job) bahwa saldo stok sama dengan jumlah mutasinya, dengan peringatan ke tim teknis bila berbeda. |

## 10. Role dan Permission

Permission modul `inventory`: [spek modul](../../../../../architecture/modules/inventory.md) bagian 5. Permission role bawaan sistem warehouse (BR-WRH-OFC-ROL-001) untuk fitur ini:

| Aksi | Permission | Staf gudang | Purchasing | Admin penjualan | Finance | Admin | Owner |
|---|---|---|---|---|---|---|---|
| Lihat posisi stok, kartu stok, batch, reservasi | `inventory.stock.view` | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| Lihat nilai stok dan harga rata-rata | `inventory.stock_value.view` | ❌ | ✅ | ❌ | ✅ | ❌ | ✅ |
| Atur stok minimum | `inventory.min_stock.manage` | ❌ | ✅ | ❌ | ❌ | ✅ | ✅ |
| Atur batas hampir kadaluarsa | `org.company.manage` | ❌ | ❌ | ❌ | ❌ | ✅ | ✅ |

Akses nilai stok untuk purchasing dan admin masih usulan (pertanyaan 4).

## 11. Data dan Integrasi

### 11.1 Entitas Data Utama

Saldo stok, saldo batch, mutasi, dan reservasi: [spek modul `inventory`](../../../../../architecture/modules/inventory.md) bagian 4. Semua berscope company + lokasi. Sistem warehouse punya satu lokasi (gudang).

### 11.2 Event yang Diterbitkan dan Dikonsumsi

Nama event masih usulan.

| Event | Arah | Modul lawan | Keterangan |
|---|---|---|---|
| `procurement.goods_received` | Konsumsi | `procurement` | Stok + dan nilai beli, per batch untuk barang yang dilacak |
| `procurement.purchase_return_dispatched` | Konsumsi | `procurement` | Stok − |
| `distribution.sales_order_confirmed` | Konsumsi | `distribution` | Reservasi dibuat |
| `distribution.sales_order_cancelled` | Konsumsi | `distribution` | Sisa reservasi dilepas |
| `distribution.shipment_dispatched` | Konsumsi | `distribution` | Stok − per batch, reservasi dilepas |
| `inventory.stock_moved` | Terbit | `finance` | Nilai mutasi untuk jurnal persediaan dan HPP |
| `inventory.stock_below_minimum` | Terbit | Notifikasi (menyusul) | |

Mutasi dari opname, penyesuaian, dan waste dibuat langsung di modul `inventory` (fitur `OPN`, `ADJ`).

### 11.3 Integrasi Eksternal

Tidak ada di fase 1.

## 12. Laporan

| Laporan | Isi | Filter | Pengguna |
|---|---|---|---|
| Posisi stok | Per barang: fisik, direservasi, tersedia, minimum, status, satuan campuran | Kategori, status stok, tanggal (FR-019) | Semua yang punya `inventory.stock.view` |
| Nilai stok | Per barang: jumlah, harga rata-rata, nilai; total per kategori dan gudang | Kategori, tanggal | Finance, owner |
| Kartu stok | Mutasi satu barang dengan saldo berjalan, bernilai sesuai permission | Barang, periode | Gudang, finance, owner |
| Mutasi stok | Semua mutasi dalam periode | Periode, jenis mutasi, barang, kategori | Gudang, finance, owner |
| Stok per batch dan kadaluarsa | Batch, kadaluarsa, sisa hari, jumlah | Barang, status (hampir kadaluarsa, kadaluarsa) | Gudang, owner |
| Barang di bawah minimum | Tersedia, minimum, kekurangan, PO berjalan | Kategori | Purchasing, owner |
| Penyimpangan FEFO | Pengeluaran yang tidak mengikuti usulan batch | Periode, pengguna | Owner |

## 13. Edge Case dan Penanganan Error

| Situasi | Perilaku yang diharapkan |
|---|---|
| Dua pengiriman untuk barang yang sama diproses hampir bersamaan dan totalnya melebihi stok | Keduanya tercatat (BR-CORE-INVENTORY-028), saldo minus muncul di daftar tindak lanjut (FR-016) |
| Event penerimaan terkirim dua kali | Mutasi hanya dibuat sekali (BR-CORE-INVENTORY-025) |
| Pengiriman dibuat untuk pesanan yang reservasinya belum tercatat (event masih diproses) | Pengiriman tetap diperiksa terhadap stok fisik; reservasi dilepas saat event pesanan diproses |
| Penerimaan barang dengan harga Rp0 (bonus supplier) | Stok bertambah, nilai tidak bertambah, harga rata-rata turun sesuai rumus |
| Barang dilacak kadaluarsa diterima tanpa batch | Ditolak di fitur `RCV` (BR-CORE-INVENTORY-019) |
| Semua batch sudah kadaluarsa saat pengiriman | Tidak ada usulan FEFO; pengiriman ditolak sesuai BR-WRH-INV-STK-004 |
| Stok minimum belum diisi | Barang tidak pernah masuk peringatan stok minimum |
| Stok fisik habis tapi reservasi masih ada | Tersedia negatif, barang masuk daftar tindak lanjut |
| Kartu stok untuk periode tanpa mutasi | Tampil saldo awal = saldo akhir, dengan keterangan tidak ada mutasi |
| Barang nonaktif | Tidak tampil di posisi stok kecuali filter nonaktif dipilih (barang nonaktif selalu bersaldo 0, BR-CORE-INVENTORY-005) |

## 14. Acceptance Criteria

- [ ] Posisi stok menampilkan stok fisik, direservasi, tersedia, dan satuan campuran yang benar.
- [ ] Penerimaan menambah stok dan menghitung ulang harga rata-rata sesuai contoh BR-CORE-INVENTORY-033.
- [ ] Pengeluaran yang menghabiskan stok membuat nilai stok tepat Rp0.
- [ ] Penyesuaian dan pengiriman yang melebihi stok ditolak.
- [ ] Pesanan dikonfirmasi mengurangi stok tersedia, pengiriman dan pembatalan melepas reservasi.
- [ ] Event yang terkirim ulang tidak menggandakan mutasi.
- [ ] FEFO mengusulkan batch kadaluarsa terdekat, pengguna bisa menggantinya, dan penyimpangan tercatat.
- [ ] Kartu stok menampilkan saldo berjalan yang cocok dengan saldo stok.
- [ ] Kolom nilai tersembunyi untuk pengguna tanpa permission nilai stok, termasuk di ekspor.
- [ ] Barang di bawah minimum dan batch hampir kadaluarsa tampil di daftarnya.

## 15. Dependensi dan Risiko

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | Fitur `ITM` (barang, satuan, stok minimum, lacak kadaluarsa) | Tinggi | Sudah Draft |
| Dependensi | Saldo awal dari opname awal (`OPN`) | Tinggi | `OPN` ditulis setelah `STK` |
| Dependensi | Event dari `RCV`, `RTN`, dan Distribution | Tinggi | Nama dan isi event disepakati di `modules-and-events.md` sebelum implementasi |
| Risiko | Harga beli di penerimaan berbeda dengan tagihan supplier | Nilai stok tidak sesuai tagihan | Ditangani di PRD `SIN` (penyesuaian nilai), pertanyaan 5 |
| Risiko | Stok tersedia terlambat beberapa detik karena event | Pesanan bersamaan bisa melebihi stok | Pemeriksaan di Distribution saat konfirmasi dan pengiriman, saldo minus ditandai (BR-CORE-INVENTORY-028) |
| Risiko | Penerimaan dicatat terlambat setelah barang dikirim ke customer | Pengiriman tertolak karena stok tidak boleh minus | Prosedur: penerimaan dicatat saat barang datang; dilatih saat go-live |

## 16. Pertanyaan Terbuka

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | Jika stok tersedia kurang saat pesanan dikonfirmasi: tolak, konfirmasi sebagian, atau backorder? | Manajemen Yuli | Terjawab | Tolak, tanpa backorder di fase 1 (BR-WRH-DST-005) |
| 2 | Berapa hari sebelum kadaluarsa barang dianggap hampir kadaluarsa? Apakah berbeda per barang? | Manajemen Yuli | Terbuka | Usulan: 30 hari untuk semua barang |
| 3 | Apakah batch yang sudah kadaluarsa boleh dikirim ke customer (misalnya dengan harga diskon)? | Owner, manajemen Yuli | Terbuka | Usulan: tidak boleh |
| 4 | Siapa yang boleh melihat nilai stok dan harga rata-rata? | Owner | Terbuka | Usulan: owner, finance, purchasing |
| 5 | Jika harga di tagihan supplier berbeda dengan harga di penerimaan, apakah nilai stok ikut dikoreksi? | Finance Yuli | Terbuka | Dibahas di PRD `SIN` |
| 6 | Apakah ada barang titipan (milik supplier atau customer) yang disimpan di gudang Yuli dan tidak boleh dihitung sebagai stok Yuli? | Manajemen Yuli | Terbuka | |

## 17. Lampiran

### Contoh posisi stok

| Kode | Nama | Fisik | Direservasi | Tersedia | Minimum | Satuan campuran (tersedia) | Status |
|---|---|---|---|---|---|---|---|
| SUS-001 | Susu UHT Full Cream 1 L | 150 `pcs` | 40 `pcs` | 110 `pcs` | 120 `pcs` | 9 ktn 2 pcs | Di bawah minimum |
| GUL-001 | Gula pasir | 425,5 `kg` | 100 `kg` | 325,5 `kg` | 200 `kg` | 6 sak 25,5 kg | Normal |

### Contoh kartu stok (SUS-001, Januari 2027)

| Waktu | Jenis | Dokumen | Batch | Masuk | Keluar | Saldo | Nilai mutasi | Nilai saldo |
|---|---|---|---|---|---|---|---|---|
| | Saldo awal | | | | | 0 | | Rp0 |
| 03-01 09.12 | Penerimaan | GR-2701-0001 | A12 | 12 | | 12 | Rp216.000 | Rp216.000 |
| 05-01 14.30 | Penerimaan | GR-2701-0004 | B07 | 24 | | 36 | Rp444.000 | Rp660.000 |
| 07-01 10.05 | Pengiriman | SHP-2701-0010 | A12 | | 10 | 26 | −Rp183.333 | Rp476.667 |
| | Saldo akhir | | | | | 26 | | Rp476.667 |

Nomor dokumen ilustrasi; formatnya ditetapkan di PRD fitur masing-masing. Contoh data bukan data client.
