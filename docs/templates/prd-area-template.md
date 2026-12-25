# PRD Global: [Nama Area]

| | |
|---|---|
| **Sistem** | Warehouse / Cafe |
| **Area** | Office / Inventory / Distribution / POS / Finance / HRIS |
| **Kode ID** | `<SISTEM>-<AREA>`, contoh `WRH-INV`, `CAF-POS` |
| **Permukaan (app)** | Contoh: `pos` (tablet), `kds`, layar laporan di `backoffice` |
| **Modul backend** | Contoh: `sales`, `catalog` |
| **Status** | Draft / Review / Approved / Deprecated |
| **Versi** | 0.1 |
| **Pemilik area** | [Nama] |
| **Approver (client)** | [Nama, jabatan] |
| **Approver (internal)** | [Nama, jabatan] |
| **Terakhir diperbarui** | YYYY-MM-DD |
| **Dokumen terkait** | [Index sistem](../README.md), [Overview produk](../../overview.md), [Integrasi](../../integrations.md), spek modul bersama yang dipakai (`architecture/modules/<modul>.md`), ADR-XXXX |

> PRD global berisi gambaran area di **satu sistem** dan aturan yang berlaku di **semua fitur** area ini. Perilaku modul yang sama di kedua sistem ditulis di spek modul bersama, bukan di sini. Detail per fitur ditulis di `features/<fitur>/prd.md` memakai `prd-feature-template.md`. Jangan menyalin isi PRD global ke PRD fitur; cukup rujuk.

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | YYYY-MM-DD | [Nama] | Draft awal |

---

## 1. Latar Belakang dan Masalah

> Kondisi client saat ini untuk area ini, masalah utamanya, dan siapa yang terdampak. Sudut pandang bisnis.

## 2. Tujuan dan Ukuran Keberhasilan

| Tujuan | Metrik | Target |
|---|---|---|
| ... | ... | ... |

## 3. Scope dan Non-Goals

**Dalam scope:**
- ...

**Di luar scope (non-goals):**
- ...

## 4. Persona

> Rujuk ke `prd/personas.md`. Persona yang memakai area ini dan peran utamanya.

| Persona | Peran di area ini | Permukaan yang dipakai |
|---|---|---|
| Kasir | ... | `pos` |

## 5. Peta Fitur

> Daftar semua fitur area ini. **Kode fitur** (3 huruf) dipakai di ID requirement fitur: `FR-<SISTEM>-<AREA>-<FITUR>-NNN`. Kode fitur tidak boleh diganti atau dipakai ulang.

| Kode fitur | Fitur | Deskripsi singkat | Prioritas | Fase | PRD fitur | Pemilik | Status |
|---|---|---|---|---|---|---|---|
| `ORD` | Contoh: Pemesanan | Input order, modifier, catatan | Must | 1 | [features/ordering](./features/ordering/prd.md) | [Nama] | Draft |

## 6. Alur Utama Area

> Gambaran alur besar yang melintasi beberapa fitur (Mermaid). Alur detail per fitur ada di PRD fitur.

```mermaid
flowchart LR
    A[Mulai] --> B[Fitur 1] --> C[Fitur 2] --> D[Selesai]
```

## 7. Aturan Lintas Fitur

### 7.1 Business Rules Area

> Aturan yang berlaku di lebih dari satu fitur. Aturan khusus satu fitur ditulis di PRD fiturnya.

| ID | Aturan | Contoh |
|---|---|---|
| BR-<SISTEM>-<AREA>-001 | ... | ... |

### 7.2 Non-Functional Requirements Area

| ID | Kategori | Requirement |
|---|---|---|
| NFR-<SISTEM>-<AREA>-001 | Performa | ... |
| NFR-<SISTEM>-<AREA>-002 | Offline | ... |
| NFR-<SISTEM>-<AREA>-003 | Keamanan | ... |
| NFR-<SISTEM>-<AREA>-004 | Audit | ... |
| NFR-<SISTEM>-<AREA>-005 | Multi-outlet | ... |

### 7.3 Matriks Role (Ringkas)

> Ringkasan hak akses per fitur. Detail per aksi ada di PRD fitur. ✅ boleh, ❌ tidak, 🔐 perlu approval.

| Fitur | Kasir | Waiter | Supervisor | Outlet Manager | Admin |
|---|---|---|---|---|---|
| ... | ✅ | ❌ | ✅ | ✅ | ✅ |

## 8. Data dan Integrasi

### 8.1 Entitas Utama Area

| Entitas | Pemilik (fitur/modul) | Scope (company/outlet) | Keterangan |
|---|---|---|---|
| ... | ... | ... | ... |

### 8.2 Integrasi dengan Area Lain

> Event yang diterbitkan dan dikonsumsi area ini. Rujuk ke `prd/integrations.md` dan `architecture/modules-and-events.md`.

| Event | Arah | Area lawan | Keterangan |
|---|---|---|---|
| ... | Terbit / Konsumsi | ... | ... |

### 8.3 Integrasi Eksternal

| Sistem | Tujuan | Fitur terkait |
|---|---|---|
| ... | ... | ... |

## 9. Fase Rilis

| Fase | Fitur | Target | Catatan |
|---|---|---|---|
| 1 | ... | ... | ... |

## 10. Dependensi dan Risiko Area

| Jenis | Deskripsi | Dampak | Mitigasi |
|---|---|---|---|
| ... | ... | ... | ... |

## 11. Pertanyaan Terbuka Tingkat Area

| # | Pertanyaan | Ditanyakan ke | Status | Jawaban |
|---|---|---|---|---|
| 1 | ... | Client | Terbuka | |
