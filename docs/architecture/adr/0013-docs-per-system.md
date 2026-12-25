# ADR-0013: Dokumentasi produk per sistem, dengan spek modul bersama terpisah

| | |
|---|---|
| **Status** | Accepted |
| **Tanggal** | 2026-12-25 |
| **Pengambil keputusan** | Tech lead project |
| **Dikonsultasikan ke** | Tim developer |
| **Menggantikan** | - |
| **Terkait** | ADR-0010, ADR-0011, ADR-0012 |

---

## Konteks

Sampai ADR ini, PRD disusun **per area produk** (`prd/<area>/`), dan satu PRD area mencakup kedua sistem. Kode area juga dipakai di ID requirement (`FR-WH-ITM-001`).

ADR-0010 dan ADR-0011 kemudian memisahkan sistem warehouse (Yuli) dan sistem cafe (Seduhan Jodi), masing-masing dengan aplikasi dan developer sendiri yang bekerja paralel. Dengan PRD per area:

1. Kedua developer mengedit file yang sama (PRD area, PRD fitur bersama, tabel index), sehingga rawan conflict.
2. Kebutuhan yang hanya ada di satu sistem (misalnya PIN staff di cafe) bercampur dengan kebutuhan sistem lain.
3. Nomor requirement bisa bentrok saat dua orang menambah requirement di PRD yang sama.

Di sisi lain, modul backend (`org`, `inventory`, `procurement`, nanti `finance`) dipakai kedua sistem (ADR-0012), sehingga perilakunya harus punya **satu** sumber kebenaran.

Nama "warehouse" juga dipakai untuk dua hal: aplikasi atau sistem Yuli, dan area produk stok dan pembelian.

## Faktor Pertimbangan

1. Kedua developer bisa menulis dokumen paralel tanpa conflict
2. Perilaku modul bersama ditulis sekali
3. Kepemilikan dokumen sama dengan kepemilikan aplikasi
4. ID requirement tidak pernah bentrok
5. Nama tidak ambigu

## Opsi yang Dipertimbangkan

### Opsi 1: Tetap per area, kebutuhan khusus sistem menjadi fitur sendiri

- **Kelebihan:** tidak perlu memindah dokumen, modul bersama otomatis satu PRD.
- **Kekurangan:** PRD area, PRD fitur bersama, dan index tetap dipegang berdua. Kepemilikan tidak terlihat dari struktur folder.

### Opsi 2: Murni per sistem

- **Kelebihan:** kepemilikan paling jelas, hampir tidak ada conflict.
- **Kekurangan:** perilaku modul bersama (aturan password, mutasi stok) ditulis dua kali dan bisa saling bertentangan.

### Opsi 3: PRD per sistem, ditambah spek modul bersama dan dokumen lintas sistem

- **Kelebihan:** kepemilikan jelas per folder, perilaku modul bersama tetap satu, ID tidak bentrok.
- **Kekurangan:** dokumen yang sudah ada perlu dipindah, dan pembaca perlu membuka PRD sistem dan spek modul untuk gambaran lengkap.

## Keputusan

Kami memilih **Opsi 3**.

### Struktur

```text
docs/
├── prd/
│   ├── README.md          # index tingkat atas: dokumen lintas sistem + dua sistem
│   ├── overview.md        # ┐
│   ├── glossary.md        # │ lintas sistem, milik bersama
│   ├── personas.md        # │
│   ├── integrations.md    # ┘
│   ├── warehouse/         # sistem warehouse (Yuli): milik developer sistem warehouse
│   │   ├── README.md      #   index area dan fitur sistem ini
│   │   └── <area>/        #   office, inventory, distribution, finance
│   │       ├── prd.md
│   │       └── features/<fitur>/prd.md, user-stories.md
│   └── cafe/              # sistem cafe (Seduhan Jodi): milik developer sistem cafe
│       ├── README.md
│       └── <area>/        #   office, pos, inventory, finance, hris
└── architecture/
    ├── adr/               # milik bersama
    └── modules/           # spek modul bersama (go-core), milik bersama
        └── <modul>.md     #   org, inventory, procurement, finance, ...
```

### Aturan

- **PRD sistem** berisi kebutuhan pengguna sistem itu, ditulis dan dimiliki developer sistem itu.
- **Spek modul bersama** (`docs/architecture/modules/<modul>.md`) berisi perilaku modul `go-core` yang sama di kedua sistem: business rule, NFR, data, permission, event. PRD sistem merujuknya, tidak menyalinnya. Kebutuhan yang berbeda per sistem menjadi opsi konfigurasi di spek, tidak menjadi percabangan kode per sistem.
- **Kebutuhan khusus satu sistem** hanya ditulis di PRD sistem itu. Contoh: PIN staff hanya ada di PRD sistem cafe.
- **Index per sistem.** Setiap sistem punya `README.md` sendiri. Index tingkat atas hanya berisi dokumen lintas sistem dan link ke dua sistem, sehingga jarang berubah.
- **Area Warehouse diganti nama menjadi Inventory** (kode `INV`), supaya "warehouse" hanya berarti sistem dan aplikasi Yuli.
- **ID requirement memakai prefiks sistem:**

| Dokumen | Format | Contoh |
|---|---|---|
| PRD sistem warehouse | `<JENIS>-WRH-<AREA>-<FITUR>-NNN` | `FR-WRH-INV-ITM-001` |
| PRD sistem cafe | `<JENIS>-CAF-<AREA>-<FITUR>-NNN` | `FR-CAF-POS-PIN-003` |
| Aturan tingkat area | `<JENIS>-<SISTEM>-<AREA>-NNN` | `BR-WRH-INV-002` |
| Spek modul bersama | `<JENIS>-CORE-<MODUL>-NNN` | `BR-CORE-ORG-004` |
| Lintas sistem | `<JENIS>-SYS-NNN` | `BR-SYS-007` |

  Kode area: `OFC` (Office), `INV` (Inventory), `DST` (Distribution), `POS`, `FIN` (Finance), `HR` (HRIS).

- **Kepemilikan** ditegakkan dengan `CODEOWNERS`: `docs/prd/warehouse/` milik developer sistem warehouse, `docs/prd/cafe/` milik developer sistem cafe, dan `docs/prd/*.md` serta `docs/architecture/` milik bersama.

## Konsekuensi

### Positif

- Kedua developer menulis di folder masing-masing tanpa conflict.
- Perilaku modul bersama punya satu sumber kebenaran.
- ID requirement tidak bisa bentrok antar sistem.
- Struktur dokumen sama dengan struktur aplikasi dan tim, sehingga pemisahan repo kelak juga mudah untuk dokumen.

### Negatif / Trade-off

- Gambaran lengkap satu fitur bersama butuh dua dokumen: PRD sistem dan spek modul.
- Dokumen yang sudah ada (PRD Warehouse, PRD Office) dipindah dan ID-nya diganti.
- Template, konvensi ID, skill `new-prd` dan `new-user-story`, serta rule `docs.md` berubah.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Aturan modul bersama tetap ditulis di PRD sistem | Review PR. Rule `docs.md` mewajibkan merujuk spek modul |
| Spek modul bersama menjadi bottleneck | Spek hanya berisi perilaku yang benar-benar sama; perbedaan dijadikan konfigurasi |
| Kebutuhan sistem cafe terlambat masuk spek bersama | Developer sistem cafe ikut mereview setiap perubahan spek |

## Tindak Lanjut

- [x] Pindahkan PRD Warehouse ke `prd/warehouse/inventory/` dan PRD Office ke `prd/warehouse/office/`
- [x] Buat spek modul bersama `org`
- [ ] Buat spek modul `inventory` dan `procurement` saat PRD fitur pertamanya ditulis
- [ ] Buat `CODEOWNERS` setelah username GitHub tim dipastikan

## Kapan Ditinjau Ulang

- Jika jumlah sistem bertambah.
- Jika modul bersama dipecah menjadi modul per sistem.

## Referensi

- [ADR-0010](./0010-separate-systems-per-management.md), [ADR-0011](./0011-team-split-and-module-ownership.md), [ADR-0012](./0012-backend-apps-per-system-and-go-core.md)
