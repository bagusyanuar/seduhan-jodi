# User Stories: [Nama Fitur]

| | |
|---|---|
| **Kode ID** | `<SISTEM>-<AREA>-<FITUR>`, contoh `CAF-POS-PAY` |
| **PRD fitur** | [prd.md](./prd.md) |
| **Status** | Draft / Review / Approved |
| **Terakhir diperbarui** | YYYY-MM-DD |

> File ini berisi kumpulan user story satu fitur, disimpan di `prd/<sistem>/<area>/features/<fitur>/user-stories.md`. Kelompokkan story per epic (sub-bagian fitur) bila fiturnya cukup besar. Salin blok "US-<SISTEM>-<AREA>-<FITUR>-NNN" untuk setiap story baru.

## Daftar Story

| ID | Judul | Epic | Prioritas | Fase | Status |
|---|---|---|---|---|---|
| US-<SISTEM>-<AREA>-<FITUR>-001 | ... | ... | Must | 1 | Draft |

---

## Epic: [Nama Epic]

> Deskripsi singkat sub-bagian fitur ini. Contoh untuk fitur Pembayaran: "Pembayaran Tunai", "Split Bill", "QRIS".

### US-<SISTEM>-<AREA>-<FITUR>-001: [Judul Singkat]

| | |
|---|---|
| **Prioritas** | Must / Should / Could |
| **Fase** | 1 |
| **Estimasi** | [story point / hari] |
| **Status** | Draft / Ready / In Progress / Done |
| **Requirement terkait** | FR-<SISTEM>-<AREA>-<FITUR>-001, BR-<SISTEM>-<AREA>-<FITUR>-002 |

**Sebagai** [persona],
**saya ingin** [kemampuan / aksi],
**agar** [manfaat / tujuan bisnis].

#### Konteks

> Informasi tambahan yang dibutuhkan developer dan tester: kondisi di lapangan, alasan story ini ada, contoh kasus nyata dari client.

#### Acceptance Criteria

> Format Given / When / Then (Diberikan / Ketika / Maka). Satu skenario untuk satu perilaku yang bisa diuji. Sertakan skenario normal dan skenario gagal.

**Skenario 1: [Kondisi normal]**

- **Diberikan** [kondisi awal]
- **Dan** [kondisi tambahan, opsional]
- **Ketika** [aksi pengguna]
- **Maka** [hasil yang diharapkan]
- **Dan** [hasil tambahan, opsional]

**Skenario 2: [Kondisi gagal / edge case]**

- **Diberikan** ...
- **Ketika** ...
- **Maka** ...

#### Catatan UI/UX

> Link desain, aturan tampilan, pesan error, perilaku di tablet dan offline. Tulis "Tidak berlaku" jika tidak ada UI.

#### Di Luar Scope Story Ini

- ...

#### Dependensi

> Story atau komponen lain yang harus selesai lebih dulu.

- ...

---

<!-- Salin blok di atas mulai dari "### US-<SISTEM>-<AREA>-<FITUR>-NNN" untuk story berikutnya. -->

## Definition of Done

Berlaku untuk semua story di file ini. Sebuah story dianggap selesai jika:

- [ ] Semua acceptance criteria terpenuhi dan sudah diverifikasi
- [ ] Kode sudah direview dan di-merge ke branch utama
- [ ] Unit test dan integration test untuk logika bisnis sudah ditulis dan lolos
- [ ] Berjalan di tablet target (Android dan iOS) untuk fitur POS, KDS, dan ESS
- [ ] Perilaku offline sudah diuji untuk fitur yang berjalan di outlet
- [ ] Permission sesuai matriks role di PRD
- [ ] Aksi sensitif tercatat di audit log
- [ ] Spec OpenAPI diperbarui jika ada perubahan API
- [ ] Dokumentasi terkait (PRD, guides, operations) diperbarui jika perlu
