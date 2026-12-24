# PRD: [Nama Modul / Fitur]

| | |
|---|---|
| **Kode modul** | `POS` / `CAT` / `INV` / `PRC` / `FIN` / `HR` / `ORG` / `SYS` |
| **Status** | Draft / Review / Approved / Deprecated |
| **Versi** | 0.1 |
| **Pemilik dokumen** | [Nama] |
| **Approver (client)** | [Nama, jabatan] |
| **Approver (internal)** | [Nama, jabatan] |
| **Terakhir diperbarui** | YYYY-MM-DD |
| **Fase rilis** | Fase 1 / 2 / 3 |
| **Dokumen terkait** | [User stories](./user-stories.md), ADR-XXXX, [desain UI](link) |

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | YYYY-MM-DD | [Nama] | Draft awal |

---

## 1. Latar Belakang dan Masalah

> Kondisi saat ini di sisi client. Masalah apa yang terjadi, siapa yang terdampak, dan seberapa sering atau seberapa besar dampaknya. Tulis dari sudut pandang bisnis, bukan teknis.

## 2. Tujuan dan Ukuran Keberhasilan

> Apa yang ingin dicapai, dan bagaimana mengukurnya.

| Tujuan | Metrik | Target |
|---|---|---|
| Contoh: mempercepat transaksi kasir | Waktu rata-rata dari order sampai bayar | < 60 detik |

## 3. Di Luar Scope (Non-Goals)

> Hal yang sengaja **tidak** dikerjakan di PRD ini. Bagian ini penting untuk mencegah scope creep.

- ...

## 4. Pengguna dan Persona

> Rujuk ke `product/personas.md`. Sebutkan persona yang relevan dan kebutuhan utamanya di modul ini.

| Persona | Kebutuhan utama di modul ini |
|---|---|
| Kasir | ... |

## 5. Ringkasan Fitur

> Daftar fitur tingkat tinggi beserta prioritas MoSCoW: **M**ust / **S**hould / **C**ould / **W**on't (untuk fase ini).

| Fitur | Deskripsi singkat | Prioritas | Fase |
|---|---|---|---|
| ... | ... | Must | 1 |

## 6. Alur Pengguna (User Flow)

> Alur utama dalam bentuk diagram Mermaid. Satu diagram per alur penting.

```mermaid
flowchart LR
    A[Mulai] --> B[Langkah 1]
    B --> C{Kondisi?}
    C -- Ya --> D[Langkah 2]
    C -- Tidak --> E[Langkah alternatif]
```

## 7. Functional Requirements

> Satu baris untuk satu kebutuhan yang bisa diuji. Gunakan kata "harus" untuk yang wajib dan "sebaiknya" untuk yang opsional.

| ID | Requirement | Prioritas | Catatan |
|---|---|---|---|
| FR-XXX-001 | Sistem harus ... | Must | |
| FR-XXX-002 | | | |

## 8. Business Rules

> Aturan bisnis yang mengikat: perhitungan, validasi, batasan, kebijakan. Sertakan rumus dan contoh angka bila ada perhitungan.

| ID | Aturan | Contoh |
|---|---|---|
| BR-XXX-001 | ... | ... |

## 9. Non-Functional Requirements

> Hapus kategori yang tidak relevan, atau tulis "Tidak berlaku".

| ID | Kategori | Requirement |
|---|---|---|
| NFR-XXX-001 | Performa | Contoh: menambah item ke order < 200 ms di tablet target |
| NFR-XXX-002 | Offline | Contoh: tetap bisa bertransaksi tanpa internet selama minimal 24 jam |
| NFR-XXX-003 | Keamanan | Contoh: void dan refund wajib PIN supervisor |
| NFR-XXX-004 | Audit | Contoh: semua perubahan harga tercatat (siapa, kapan, nilai lama dan baru) |
| NFR-XXX-005 | Ketersediaan | |
| NFR-XXX-006 | Skalabilitas | Contoh: mendukung hingga N outlet dan N transaksi per hari |

## 10. Role dan Permission

> Siapa boleh melakukan apa. ✅ = boleh, ❌ = tidak, 🔐 = perlu approval.

| Aksi | Kasir | Waiter | Supervisor | Admin |
|---|---|---|---|---|
| ... | ✅ | ❌ | ✅ | ✅ |

## 11. Data dan Integrasi

### 11.1 Entitas Data Utama

> Entitas yang dimiliki modul ini beserta atribut kuncinya. Detail ERD ada di `architecture/data-model/`.

| Entitas | Atribut kunci | Keterangan |
|---|---|---|
| ... | ... | ... |

### 11.2 Event yang Diterbitkan dan Dikonsumsi

> Interaksi dengan modul lain lewat event. Rujuk ke `architecture/modules-and-events.md`.

| Event | Arah | Modul lawan | Keterangan |
|---|---|---|---|
| Contoh: `OrderPaid` | Terbit | INV, FIN | Memicu pengurangan stok dan jurnal penjualan |

### 11.3 Integrasi Eksternal

| Sistem | Tujuan | Catatan |
|---|---|---|
| Contoh: payment gateway | Pembayaran QRIS | |

## 12. Laporan

> Laporan yang dihasilkan modul ini: nama, isi, filter, dan siapa yang membutuhkannya. Tulis "Tidak berlaku" jika tidak ada.

| Laporan | Isi | Filter | Pengguna |
|---|---|---|---|
| ... | ... | ... | ... |

## 13. Edge Case dan Penanganan Error

> Situasi tidak normal dan perilaku sistem yang diharapkan.

| Situasi | Perilaku yang diharapkan |
|---|---|
| Contoh: internet putus saat pembayaran QRIS | ... |

## 14. Acceptance Criteria

> Ringkasan kriteria penerimaan tingkat modul. Detail per skenario ada di [user stories](./user-stories.md).

- [ ] ...

## 15. Dependensi dan Risiko

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| Dependensi | Contoh: modul CAT harus siap lebih dulu | Tinggi | |
| Risiko | | | |

## 16. Pertanyaan Terbuka

> Hal yang belum diputuskan. Pindahkan ke bagian terkait setelah terjawab, lalu tandai di sini.

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | ... | Client | Terbuka | |

## 17. Lampiran

> Wireframe, contoh dokumen fisik client (struk, faktur, form), referensi regulasi, catatan meeting.
