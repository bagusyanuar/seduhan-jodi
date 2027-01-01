# Kontrak Komponen Input Form: `@seduhan/ui` dan `IsoDate` di `@seduhan/web-core`

| | |
|---|---|
| **Paket** | `packages/ui`, `packages/web-core` |
| **Kode ID** | `UI-FORMS` |
| **Dipakai oleh** | `apps/warehouse` (form Fase 1: ITM, PRC, RCV, SOR, OPN), nanti `apps/cafe` |
| **Status** | Draft |
| **Versi** | 0.7 |
| **Pemilik** | Bersama (ADR-0011): ditulis developer sistem warehouse, direview developer sistem cafe |
| **Terakhir diperbarui** | 2027-01-01 |
| **Dokumen terkait** | [`web-foundation.md`](./web-foundation.md) bagian 2, 3, 4, 6, 7.1, 7.8; [spek `procurement`](./modules/procurement.md) BR-CORE-PROCUREMENT-012; rule `design-system.md`, `svelte-tailwind.md`, `money-precision.md`; skill `superforms`, `feature-architecture`, `interaction-states`, `ui-slicing`; epic #105 |

## Daftar Isi

Baca per bagian: `grep -n '^##' <file>` untuk nomor baris, lalu baca rentang baris bagian yang dibutuhkan saja.

- [1. Tujuan Dokumen](#1-tujuan-dokumen)
- [2. Keputusan Ringkas](#2-keputusan-ringkas)
- [3. Lokasi Kode dan Batas Package](#3-lokasi-kode-dan-batas-package)
- [4. Field Dasar (#107)](#4-field-dasar-107): 4.1 Label; 4.2 HelperText; 4.3 FormField; 4.4 Textarea; 4.5 Switch; 4.6 RadioGroup; 4.7 Alert; 4.8 SearchField
- [5. Field Angka (#108)](#5-field-angka-108): 5.1 Aturan bersama; 5.2 MoneyField; 5.3 QuantityField; 5.4 Fixture
- [6. Tanggal (#109, #110)](#6-tanggal-109-110): 6.1 `IsoDate` di `web-core`; 6.2 `lineAmount` dan schema jumlah; 6.3 DatePicker; 6.4 DateRangePicker
- [7. Tampilan (#111)](#7-tampilan-111): 7.1 Tabs; 7.2 DescriptionList; 7.3 Sheet; 7.4 Collapsible
- [8. Resep Tabel Baris](#8-resep-tabel-baris)
- [9. Test dan Storybook](#9-test-dan-storybook)
- [10. Pemetaan ke Task](#10-pemetaan-ke-task)
- [11. Pertanyaan Terbuka](#11-pertanyaan-terbuka)

## Riwayat Perubahan

| Versi | Tanggal | Penulis | Perubahan |
|---|---|---|---|
| 0.1 | 2026-12-30 | Developer warehouse | Draft awal (issue #106): Label, HelperText, FormField dengan `labelId`, Textarea, Switch, RadioGroup, Alert, SearchField, MoneyField, QuantityField, `IsoDate`, `lineAmount`, DatePicker, DateRangePicker, Tabs, DescriptionList, Sheet, Collapsible, resep tabel baris, lokasi parser angka, versi `@internationalized/date` |
| 0.2 | 2027-01-01 | Developer warehouse | Aturan tempel dan pecahan field angka (issue #179): tempel mengganti seluruh isi field; awalan `Rp.` di `MoneyField`; tempel ambigu `1250.125` ditolak `invalid` dan `formatQuantityInput(value)` tidak membulatkan nilai tersimpan di layar |
| 0.3 | 2027-01-01 | Developer warehouse | `QuantityField`: Backspace tepat setelah `,` dan Delete tepat sebelum `,` hanya memindahkan caret selama masih ada digit pecahan, dan hapus kata atau baris ke kiri mempertahankan `,`, supaya pecahan tidak menyatu dengan bagian bulat |
| 0.4 | 2027-01-01 | Developer warehouse | Fokus `Textarea` memakai `CONTROL_FIELD_FOCUS_RING` dan `CONTROL_FIELD_INVALID` (issue #181, bagian 4.4) |
| 0.5 | 2027-01-01 | Developer warehouse | `DatePicker` dan `DateRangePicker`: `preventDeselect={isRequired}`, catatan `onValueChange` per digit tahun harus di-debounce oleh filter halaman (review #192) |
| 0.6 | 2027-01-01 | Developer warehouse | Tombol hapus `SearchField` 32px, issue #161 |
| 0.7 | 2027-01-01 | Developer warehouse | `Tabs`: daftar tab bisa digeser horizontal (`overflow-x-auto`, `shrink-0`), fokus pakai `INSET_FOCUS_RING` + `focus-visible:ring-inset`, garis bawah `after:bottom-0`, dan `scrollLeft` otomatis ke tab aktif (issue #200, bagian 7.1) |

---

## 1. Tujuan Dokumen

Dokumen ini adalah **kontrak teknis** komponen input form dan tampilan yang belum ada di set fase 0 (`web-foundation.md` bagian 6.2 sampai 6.4). Task wave 2 epic #105 (#107 sampai #111) dibangun dari dokumen ini tanpa keputusan desain baru. Konvensi `web-foundation.md` bagian 6.1 berlaku untuk semua komponen di sini (satu folder per komponen, `class` hanya untuk layout luar, `...rest`, token, `FOCUS_RING` dan kawan-kawan, teks bawaan lewat `labels`) dan tidak diulang. Hal yang tidak tercakup ditanyakan ke tech lead, bukan diputuskan saat coding.

## 2. Keputusan Ringkas

| # | Keputusan |
|---|---|
| UF-K1 | Parser dan formatter **input** angka (`MoneyField`, `QuantityField`) tinggal di `@seduhan/ui`, sebagai file `.ts` murni di folder komponennya, dengan table test dari file fixture JSON di folder yang sama (bagian 5.4). Tidak ada package baru. Format **tampilan** baca saja tetap di `web-core` (`formatIdr`, `formatQuantity`, `web-foundation.md` bagian 7.8). Alasan: `ui` tidak boleh import `web-core` (`web-foundation.md` bagian 3), parser input terikat ke perilaku caret dan keyboard milik komponen, dan package baru untuk sekitar 150 baris menambah config, CODEOWNERS, dan langkah build tanpa konsumen ketiga. Bila konsumen ketiga muncul, parser dipindah ke package sendiri lewat PR terpisah |
| UF-K2 | Tanggal tanpa jam (tanggal PO, jatuh tempo) bertipe `IsoDate`, alias `string` berformat `YYYY-MM-DD`, didefinisikan di `@seduhan/web-core` (`format/`). Timestamp tetap `Date`. Bukan branded type: `ui` tidak bisa import tipe dari `web-core`, dan default superforms untuk field kosong adalah `''`, yang akan merusak brand. Keamanan tipenya datang dari aturan entity (skill `feature-architecture`) dan `isoDateSchema` di DTO dan form |
| UF-K3 | `@internationalized/date` dikunci di **3.12.4**, versi yang sudah ada di `packages/ui/package.json` dan yang dipakai `bits-ui` 2.24.4 sendiri (peer `^3.8.1`). Hanya `ui` yang memakainya; `web-core` dan aplikasi tidak pernah meng-import-nya. Konversi `string` ke `CalendarDate` ada di dalam komponen tanggal |
| UF-K4 | `MoneyField` memformat saat mengetik dengan pemisah ribuan id-ID dan menjaga posisi caret; nilainya rupiah bulat `number` (`pkg/money`), `null` saat kosong (keputusan C, epic #105) |
| UF-K5 | `QuantityField` bernilai decimal string kanonik (`"2.5"`, `"1250"`), `''` saat kosong, maksimal 4 digit pecahan dan 10 digit bulat (`NUMERIC(14,4)`), tanpa `parseFloat` di jalur mana pun |
| UF-K6 | Tabel baris yang bisa diedit (PO, penerimaan, SO, stock opname) adalah **resep** (bagian 8 dan skill `superforms`), bukan komponen `@seduhan/ui`, sampai dua fitur memakainya (keputusan D) |
| UF-K7 | Nilai baris tampilan (`jumlah × harga`, dibulatkan half up ke rupiah, BR-CORE-PROCUREMENT-012) dihitung `lineAmount` di `web-core` dengan `BigInt`, diuji dengan fixture bersama `fixtures/pricing/line-amount.json` di root repo yang nanti juga dibaca test Go `procurement` (`money-precision.md` bagian 3). Server tetap menghitung ulang |
| UF-K8 | `FormField` mendapat `labelId` di context-nya. Kontrol yang root-nya bukan elemen yang bisa diberi label (`RadioGroup`, `DatePicker`, `DateRangePicker`) memakai `aria-labelledby` ke id itu. Props publik `FormField` tidak berubah |

## 3. Lokasi Kode dan Batas Package

```
packages/ui/src/
  components/
    label/  helper-text/  textarea/  switch/  radio-group/  alert/  search-field/     # #107
    form-field/                                     # #107: refactor, context + labelId
    money-field/      money-input.ts, money-input.fixtures.json                       # #108
    quantity-field/   quantity-input.ts, quantity-input.fixtures.json                 # #108
    date-picker/  date-range-picker/  date-value.ts                                   # #110
    tabs/  description-list/  sheet/  collapsible/                                    # #111
  utils/number-input.ts                             # #108: caret dan hitung digit, dipakai kedua field angka
packages/web-core/src/
  format/iso-date.ts                                # #109: IsoDate, schema, parse, format
  format/decimal.ts                                 # #109: positiveDecimalStringSchema
  money/line-amount.ts                              # #109: lineAmount, sumLineAmounts
fixtures/pricing/line-amount.json                   # #109: fixture bersama TS dan Go
```

- Batas import `web-foundation.md` bagian 3 tetap: `ui` tidak import `web-core` dan sebaliknya. Komponen tanggal di `ui` menerima dan mengeluarkan `string` (`YYYY-MM-DD`); aplikasi mengikatnya ke field bertipe `IsoDate`.
- Semua komponen baru diekspor dari entry `@seduhan/ui`, beserta tipe props-nya. `joinIds` (`form-field.context.ts`) ikut diekspor publik untuk pemakaian `Label` dan `HelperText` langsung (bagian 4.2).
- Fungsi baru `web-core` diekspor dari entry `@seduhan/web-core`.
- Ikon dari Lucide (`~icons/lucide/<nama>`), seperti komponen fase 0.

## 4. Field Dasar (#107)

### 4.1 `Label`

| Props | Catatan |
|---|---|
| `for?: string`, `id?: string`, `required?: boolean`, `as?: 'label' \| 'legend' \| 'span'` (default `label`), `children` | `text-ink text-sm font-medium`. `required` menambah `*` `text-danger-text` dengan `aria-hidden="true"`; status wajib untuk pembaca layar datang dari `aria-required` di kontrol. `as="legend"` untuk grup di dalam `<fieldset>`; `as="span"` dengan `id` untuk kontrol yang memakai `aria-labelledby` |

### 4.2 `HelperText`

| Props | Catatan |
|---|---|
| `id: string` (wajib), `tone?: 'muted' \| 'danger'` (default `muted`), `live?: boolean` (default `true`), `messages?: string \| string[]`, `children?` | `muted`: `text-ink-muted text-sm`, isi dari `children`. `danger`: `text-danger-text text-sm`, `role="alert"` hanya saat `live` bernilai `true` (set `live={false}` untuk error per sel di tabel baris agar submit gagal tidak memicu banyak pengumuman sekaligus), satu `<p>` per pesan tidak kosong dari `messages`; tidak merender apa pun bila tidak ada pesan |

Pemakaian langsung (tanpa `FormField`), hanya untuk:
1. Grup checkbox di bawah satu judul: `<fieldset aria-describedby>` dengan `<Label as="legend">`.
2. Dua input di bawah satu label (rentang min/max): `Label` dengan `id` dan `as="span"`, setiap input `aria-labelledby="<label-id> <id teks min/max>"`.
3. Label dengan ikon tooltip: `Label` lalu `Tooltip` di sebelahnya, dalam satu baris `flex gap-tight`.

Pemanggil memasang `aria-describedby` di kontrol (atau di `fieldset`) dengan `joinIds(hint ? hintId : undefined, errors?.length ? errorId : undefined)` dan `invalid` saat ada error. Id mengikuti pola `FormField`: `<id>-hint`, `<id>-error`.

### 4.3 `FormField` (refactor)

- Props publik tetap: `label`, `for`, `required`, `hint`, `error`, `children`, `class`, `...rest`.
- Di dalamnya `FormField` merender `<Label for={for} id="<for>-label" required>`, `<HelperText id="<for>-hint">` untuk `hint`, dan `<HelperText id="<for>-error" tone="danger" messages={error}>`. DOM, kelas, dan atribut yang sudah diuji di #85 tidak berubah; semua test `FormField` yang ada lulus tanpa diubah, selain tambahan id label.
- `FormFieldContext` mendapat `readonly labelId: string` (`<for>-label`). Kontrol yang root-nya `<input>`, `<textarea>`, atau `<button>` tetap memakai `for` dan id; `RadioGroup`, `DatePicker`, dan `DateRangePicker` memakai `aria-labelledby={field.labelId}` (UF-K8).

### 4.4 `Textarea`

| Props | Catatan |
|---|---|
| `value` (bindable, `string`), `rows?: number` (default 3), `maxlength?: number`, `showCount?: boolean`, `invalid?`, `id`, `name`, `placeholder`, `disabled`, `readonly`, `required` | Tampilan border, radius, padding, hover, invalid, dan disabled sama dengan `TextField`; focus ring `CONTROL_FIELD_FOCUS_RING` dan invalid `CONTROL_FIELD_INVALID` di `<textarea>` sendiri (tidak ada wrapper). `resize-y`, tinggi minimum dari `rows`. Membaca id, `aria-describedby`, `aria-invalid`, `aria-required` dari `FormField` seperti `TextField`. `showCount` bersama `maxlength` menampilkan "12/200" rata kanan di bawah field (`text-ink-muted text-sm tabular-nums`, `aria-hidden="true"`); batasnya ditegakkan `maxlength` native, jadi penghitung tidak diumumkan setiap ketikan |

### 4.5 `Switch`

| Props | Catatan |
|---|---|
| `checked` (bindable, `boolean`), `id`, `name`, `disabled`, `required?`, `onCheckedChange?`, `children?` (label di kanan), prop lain `bits-ui` `Switch.Root` diteruskan | Membungkus `bits-ui` Switch (`role="switch"`, `aria-checked`). Track `h-5 w-9 rounded-full`; mati `bg-surface-muted border border-line-strong` dengan thumb `bg-ink-muted`, hidup `bg-brand-solid` dengan thumb `bg-brand-fg`; thumb `size-4`, geser 150ms (tanpa animasi saat `prefers-reduced-motion`). Dengan `children`, seluruh baris (switch dan teks) adalah target klik minimal 24px tinggi. Di dalam `FormField`, memakai `for` sebagai id seperti `Checkbox`. Switch tanpa label wajib `aria-label` |

Kapan dipakai: `Switch` untuk satu atribut hidup/mati sebuah entity (Aktif, PKP) di form dan halaman pengaturan. `Checkbox` untuk persetujuan, pilihan banyak dari daftar, dan pilihan baris tabel. Kontras non-teks track dan thumb terhadap `surface` minimal 3:1 di kedua mode, diperiksa manual di story; bila gagal, laporkan di PR, jangan mengganti token di task ini.

### 4.6 `RadioGroup`

| Props | Catatan |
|---|---|
| `value` (bindable, `string`), `items: { value: string; label: string; description?: string; disabled?: boolean }[]`, `orientation?: 'vertical' \| 'horizontal'` (default `vertical`), `name`, `required?`, `disabled?`, `invalid?`, `onValueChange?` | Membungkus `bits-ui` RadioGroup (`role="radiogroup"`, panah untuk pindah, satu tab stop). Di dalam `FormField`: root `aria-labelledby={field.labelId}`, `aria-describedby`, `aria-invalid`, `aria-required` dari context; di luar `FormField` wajib `aria-label` atau `aria-labelledby`. Lingkaran `size-4` border `line-strong`, terpilih isi `bg-brand-solid`, invalid border `danger-line`. `description` di bawah label (`text-ink-muted text-sm`) dan terhubung ke itemnya lewat `aria-describedby`. Jarak antar item `gap-cozy` |

Kapan dipakai: 2 sampai 5 pilihan eksklusif yang perlu terlihat sekaligus (Hick, skill `ui-slicing`). Lebih dari 5, atau pilihan yang tidak perlu dibandingkan: `Select`.

### 4.7 `Alert`

| Props | Catatan |
|---|---|
| `tone?: 'info' \| 'success' \| 'warning' \| 'danger'` (default `info`), `title?: string`, `children` (isi), `action?: Snippet`, `live?: boolean` (default `false`), `onDismiss?: () => void`, `labels?: { dismiss }` (default "Tutup") | Blok selebar container: `bg-<tone>-surface border border-<tone>-line rounded-md p-compact`, ikon tone `size-4` (`info`, `circle-check`, `triangle-alert`, `circle-x`) berwarna `text-<tone>-text`, judul `text-<tone>-text text-sm font-medium`, isi `text-ink text-sm`. `live`: `role="alert"` untuk `danger` dan `warning`, `role="status"` untuk `info` dan `success`; tanpa `live` tidak ada role. `onDismiss` menampilkan tombol ikon `x` dengan `aria-label` dari `labels.dismiss`; komponen tidak menyembunyikan dirinya sendiri, pemanggil yang menghapusnya |

Kapan dipakai: `message` form yang gagal, di atas tombol submit (`live`); keterangan halaman yang bertahan (fitur terkunci, data mock). Bukan untuk sukses sesaat: itu `toast`.

### 4.8 `SearchField`

| Props | Catatan |
|---|---|
| `value` (bindable, `string`), `placeholder?` (default "Cari"), `debounceMs?: number` (default 300), `onDebouncedChange?: (value: string) => void`, `id`, `name`, `disabled`, `labels?: { label, clear }` (default "Cari", "Hapus pencarian") | `TextField` dengan prefix ikon `search` dan `type="search"` (tombol batal bawaan WebKit disembunyikan supaya tidak ada dua tombol hapus). Tanpa label terlihat, `aria-label` dari `labels.label`. `value` berubah setiap ketikan; `onDebouncedChange` dipanggil dengan nilai yang di-trim setelah `debounceMs` tanpa ketikan, dan langsung (tanpa menunggu) saat Enter atau saat dikosongkan. Tombol hapus (`size-8` / 32px, ikon `x`, `aria-label` `labels.clear`) tampil saat `value` tidak kosong, mengosongkan, dan mengembalikan fokus ke input. Escape mengosongkan bila tidak kosong dan menghentikan event; bila sudah kosong, event diteruskan (supaya Escape di `Dialog` atau `Sheet` tetap menutup) |

Pemakaian: pencarian daftar (nilai diteruskan ke `ListParams.search` dan URL). `Combobox` tetap men-debounce sendiri di pemanggil (`web-foundation.md` bagian 6.3).

## 5. Field Angka (#108)

### 5.1 Aturan bersama

- `<input type="text">` (bukan `type="number"`: tidak bisa memuat pemisah ribuan dan perilakunya beda antar browser), `autocomplete="off"`, `tabular-nums`, rata kanan bawaan (`align?: 'left' \| 'right'`, default `right`, sama dengan kolom angka di tabel). Bingkai, prefix, suffix, invalid, disabled, dan wiring `FormField` sama dengan `TextField`.
- Logika di file `.ts` murni; komponen hanya menghubungkan event. `utils/number-input.ts` berisi `countDigitsBefore(text: string, caret: number): number` dan `caretAfterDigits(text: string, digits: number): number` (posisi tepat setelah digit ke-n, tanda minus dihitung sebagai digit pertama bila ada).
- **Mengetik:** setiap event `input` mengambil teks dan `selectionStart`, menghitung digit di kiri caret, membuang karakter yang tidak diizinkan, memformat ulang, lalu memasang caret setelah jumlah digit yang sama. Selama komposisi IME (`isComposing`) tidak ada format ulang.
- **Menghapus pemisah:** `beforeinput` `deleteContentBackward` dengan caret tunggal tepat setelah `.` ribuan menghapus digit di kiri pemisah itu; `deleteContentForward` dengan caret tepat sebelum `.` menghapus digit di kanannya. Seleksi yang dihapus memakai perilaku biasa lalu diformat ulang.
- **Menempel:** `beforeinput` `insertFromPaste` (atau `insertFromDrop`) mem-parse seluruh teks hasil tempel dengan parser field (bagian 5.2 dan 5.3) dan mengganti seluruh isi field, berapa pun posisi caret atau seleksi. Gagal: event dibatalkan, nilai lama tetap, alasan diumumkan lewat live region tersembunyi di dalam komponen (`aria-live="polite"`) dengan teks dari `labels`, dan `onReject?(reason)` dipanggil supaya pemanggil bisa menampilkan toast.
- **Minus:** hanya dengan `allowNegative` (default `false`). Tombol `-` di posisi mana pun membalik tanda; tanpa `allowNegative` diabaikan. `-0` menjadi `0`. Saat blur, teks `-` saja dikosongkan.
- **Keyboard mobile:** `inputmode="numeric"` untuk `MoneyField` dan `inputmode="decimal"` untuk `QuantityField`; dengan `allowNegative`, keduanya `inputmode="text"`, karena keypad angka iOS dan sebagian Android tidak punya tombol minus.
- **Nilai dari luar** (reset form, isi awal dari DTO) memformat ulang teks. Selama input fokus dan nilai dari luar sama dengan hasil parse teks saat ini, teks tidak diganti (supaya `2,` yang sedang diketik tidak hilang).
- Nilai dikirim ke `value` setiap ketikan yang menghasilkan nilai valid, tidak menunggu blur, supaya validasi superforms berjalan seperti field teks.

### 5.2 `MoneyField`

| Props | Catatan |
|---|---|
| `value` (bindable, `number \| null`), `allowNegative?`, `showCurrency?: boolean` (default `true`), `align?`, `invalid?`, `id`, `name`, `placeholder`, `disabled`, `readonly`, `required`, `onReject?: (reason: MoneyRejectReason) => void`, `labels?: { fraction, invalid, tooLarge, negative }` | `showCurrency` memasang prefix "Rp" (`text-ink-muted`, `aria-hidden="true"`). Nilai rupiah bulat (UF-K4); `null` saat kosong. `name` ada di `<input>` yang terlihat; nilainya teks terformat, jadi form yang dikirim memakai `$form`, bukan FormData |

`money-input.ts`:

```ts
export type MoneyRejectReason = 'fraction' | 'invalid' | 'tooLarge' | 'negative';
export type MoneyParseResult = { ok: true; value: number | null } | { ok: false; reason: MoneyRejectReason };
export const MONEY_MAX_DIGITS = 15; // 999.999.999.999.999, di bawah Number.MAX_SAFE_INTEGER dan BIGINT
export function formatMoneyInput(value: number | null): string;               // null -> '', 1250000 -> '1.250.000', -5000 -> '-5.000'
export function parseMoneyInput(text: string, options: { allowNegative: boolean }): MoneyParseResult;
```

Aturan `parseMoneyInput` (dipakai untuk tempel; ketikan memakai aturan yang sama per karakter):
- Dibuang dulu: awalan `Rp`, `Rp.`, atau `IDR` (huruf besar kecil bebas), spasi, dan NBSP.
- `,` adalah pemisah desimal (id-ID). Lebih dari satu `,` ditolak `invalid`. Pecahan yang semuanya nol (`1.250.000,00`) diterima sebagai `1250000`; pecahan bukan nol ditolak `fraction`, tanpa pembulatan (pembulatan hanya dari aturan PRD, `money-precision.md`). Akibatnya teks format en-US `1,250,000` ditolak `invalid`, dan `1,25` ditolak `fraction`.
- Pada bagian bulat (sebelum `,`): `.` hanya diterima sebagai pemisah ribuan bila grup pertama 1 sampai 3 digit dan setiap grup setelahnya tepat 3 digit (`^\d{1,3}(\.\d{3})*$`), atau tidak ada `.` sama sekali (`^\d+$`). Bila tidak memenuhi: jika tanpa `,` dan cocok pola `^\d+\.\d{1,2}$` dengan pecahan bukan nol (`1250.50`, `1.25`) ditolak `fraction`; selain itu ditolak `invalid` (termasuk `14250.00` dan `1.2.3`), sehingga nominal tidak pernah berubah 100× diam-diam.
- Selain digit, satu `-` di awal, dan yang di atas: `invalid`. `-` tanpa `allowNegative`: `negative`.
- Lebih dari `MONEY_MAX_DIGITS` digit (tanpa nol di depan): `tooLarge`; saat mengetik, digit ke-16 diabaikan.
- Nol di depan dibuang (`007` menjadi `7`). Teks kosong atau `-` saja: `{ ok: true, value: null }`.
- Ketikan `.` atau `,` diabaikan (tidak ada desimal rupiah).

Teks `labels` bawaan: `fraction` "Nominal harus rupiah bulat", `invalid` "Teks yang ditempel bukan nominal", `tooLarge` "Nominal terlalu besar", `negative` "Nominal tidak boleh minus".

### 5.3 `QuantityField`

| Props | Catatan |
|---|---|
| `value` (bindable, `string`), `maxFractionDigits?: number` (0 sampai 4, default 4), `allowNegative?`, `unit?: string`, `align?`, `invalid?`, `id`, `name`, `placeholder`, `disabled`, `readonly`, `required`, `onReject?: (reason: QuantityRejectReason) => void`, `labels?: { fraction, invalid, tooLarge, negative }` | `unit` (kode satuan, misalnya `kg`) tampil sebagai suffix `text-ink-muted` dengan id `<id>-unit` yang ditambahkan ke `aria-describedby`. Nilai decimal string kanonik (UF-K5); `''` saat kosong, sama dengan default superforms untuk string |

`quantity-input.ts`:

```ts
export type QuantityRejectReason = 'fraction' | 'invalid' | 'tooLarge' | 'negative';
export type QuantityParseResult = { ok: true; value: string } | { ok: false; reason: QuantityRejectReason };
export const QUANTITY_MAX_INTEGER_DIGITS = 10; // NUMERIC(14,4)
export function formatQuantityInput(value: string): string; // '1250.5' -> '1.250,5', '' -> ''
export function parseQuantityInput(text: string, options: { allowNegative: boolean; maxFractionDigits: number }): QuantityParseResult;
export function normalizeDecimalString(value: string): string; // '002.500' -> '2.5', '-0' -> '0', '.5' -> '0.5'
```

Aturan:
- Tampilan id-ID: `.` ribuan, `,` desimal. Pengelompokan memakai `Intl.NumberFormat('id-ID', { maximumFractionDigits: 20 })` dengan **input string** (`format('1250.5')`), bukan `Number`, supaya tidak ada pembulatan float. Nilai dari luar tidak pernah dibulatkan di layar (`'2.5'` dengan `maxFractionDigits={0}` tetap tampil `2,5`); `maxFractionDigits` membatasi ketikan dan tempel saja. Nol di belakang pecahan tidak ditampilkan saat tidak fokus (`2.5000` tampil `2,5`), sama dengan `formatQuantity`.
- Mengetik: `,` atau `.` (tombol desimal numpad menghasilkan `.`) memasukkan pemisah desimal `,` bila belum ada dan `maxFractionDigits > 0`; selain itu diabaikan. Digit pecahan melebihi `maxFractionDigits` dan digit bulat melebihi `QUANTITY_MAX_INTEGER_DIGITS` diabaikan, tanpa pembulatan. Bila nilai tersimpan sudah punya pecahan lebih panjang dari `maxFractionDigits`, digit yang ada tetap tampil dan dapat dihapus satu per satu, tanpa menambah digit pecahan baru. Teks `2,` tetap tampil selama fokus, `value` `'2'`.
- Menghapus `,`: selama masih ada digit pecahan, Backspace dengan caret tunggal tepat setelah `,` hanya memindahkan caret ke kiri `,`, dan Delete tepat sebelum `,` memindahkannya ke kanan; teks dan `value` tidak berubah (`2,5555` tidak menjadi `25.555`). Tanpa digit pecahan (`2,`), `,` terhapus seperti biasa. Hapus kata atau hapus sampai awal baris (Option/Ctrl+Backspace, Cmd+Backspace) dengan caret di dalam pecahan menghapus semua digit di kiri caret, tetapi `,`, tanda minus, dan digit di kanan caret tetap (`2,|5555` menjadi `0,5555`). Seleksi yang memuat `,` tetap dihapus seperti biasa (bagian 5.1).
- Tempel: dengan `,`, teks dibaca format id-ID (`.` ribuan). Tanpa `,`: lebih dari satu `.` berarti ribuan (`1.250.000`); satu `.` yang diikuti tepat tiga digit dan bagian bulatnya bukan all-zero berarti ribuan hanya bila bagian kirinya 1 sampai 3 digit (`1.250` = 1250), sedangkan dengan 4 digit atau lebih di kiri (`1250.125`) tempelan ditolak `invalid`; selain itu `.` adalah desimal (`2.5`, `0.250`, `12.75`, `1250.5`). Pecahan lebih dari `maxFractionDigits`: `fraction`. Selebihnya sama dengan `MoneyField` (`invalid`, `negative`, `tooLarge`).
- Ketikan dan tempel sengaja berbeda untuk `1.250`: mengetik `1.250` (tombol `.` numpad) menghasilkan `'1.25'` (tampil `1,25`), sedangkan menempel `1.250` (format id-ID) menghasilkan `'1250'` (tampil `1.250`).
- `value` selalu lewat `normalizeDecimalString`: tanpa pemisah ribuan, `.` desimal, tanpa nol di depan dan di belakang. Cocok dengan `decimalStringSchema` (`web-foundation.md` bagian 7.8).

Teks `labels` bawaan: `fraction` "Maksimal {n} angka di belakang koma" (`{n}` diganti `maxFractionDigits`), `invalid` "Teks yang ditempel bukan angka", `tooLarge` "Angka terlalu besar", `negative` "Jumlah tidak boleh minus".

### 5.4 Fixture

`money-input.fixtures.json` dan `quantity-input.fixtures.json` di folder komponen berisi kasus `{ "input": string, "options": {...}, "expected": { "ok": true, "value": ... } | { "ok": false, "reason": ... }, "display"?: string }`. Satu file dipakai oleh table test parser, test format bolak-balik (`display` lalu parse kembali ke `value`), dan test komponen untuk tempel. Kasus wajib minimal:

| Field | Input | Hasil |
|---|---|---|
| Money | `Rp 1.250.000` | `1250000`, tampil `1.250.000` |
| Money | `Rp. 1.250.000` | `1250000`, tampil `1.250.000` |
| Money | `Rp.1.250.000,00` | `1250000` |
| Money | `Rp1.250.000,00` | `1250000` |
| Money | `-Rp. 5.000` dengan `allowNegative` | `-5000` |
| Money | `1.250.000,50` | tolak `fraction` |
| Money | `1,250,000` | tolak `invalid` |
| Money | `1250.50` | tolak `fraction` |
| Money | `1.25` | tolak `fraction` |
| Money | `1.2.3` | tolak `invalid` |
| Money | `-5.000` tanpa `allowNegative` | tolak `negative` |
| Money | `-5.000` dengan `allowNegative` | `-5000` |
| Money | `1000000000000000` (16 digit) | tolak `tooLarge` |
| Money | `007` | `7` |
| Money | `` dan `-` | `null` |
| Quantity | `1.250,5` | `'1250.5'`, tampil `1.250,5` |
| Quantity | `2.5` | `'2.5'` |
| Quantity | `1.250` | `'1250'` |
| Quantity | `1250.125` | tolak `invalid` |
| Quantity | `1250.5` | `'1250.5'` |
| Quantity | `0.250` | `'0.25'` |
| Quantity | `0,12345` (max 4) | tolak `fraction` |
| Quantity | `,5` | `'0.5'` |
| Quantity | `12000` dengan `maxFractionDigits: 0` | `'12000'`; `1,5` tolak `fraction` |

Test komponen (project `client`) wajib: caret tetap setelah digit yang sama saat mengetik di tengah (`1.250|.000` lalu `9`), Backspace tepat setelah pemisah menghapus digit di kirinya, tempel yang ditolak tidak mengubah `value` dan mengisi live region, `QuantityField` mengetik `1.250` menghasilkan `'1.25'` sedangkan menempel `1.250` menghasilkan `'1250'`, `allowNegative` mengganti `inputmode`, nilai dari luar memformat ulang, dan `2,` yang sedang diketik tidak hilang saat `value` `'2'` kembali dari binding.

## 6. Tanggal (#109, #110)

### 6.1 `IsoDate` di `web-core` (#109)

```ts
/** Tanggal kalender tanpa jam dan zona waktu, 'YYYY-MM-DD'. Timestamp tetap Date. */
export type IsoDate = string;

/** DTO dan field form wajib. '' -> "Wajib diisi", format atau tanggal salah -> "Tanggal tidak valid". Tetap string, tanpa transform. */
export const isoDateSchema: z.ZodType<IsoDate>;
/** Field form opsional: '' atau IsoDate. Mapper input ke DTO mengubah '' menjadi null. */
export const optionalIsoDateSchema: z.ZodType<IsoDate | ''>;

export function isIsoDate(value: unknown): value is IsoDate;                      // format dan tanggal kalender valid
export function parseIsoDate(value: string | null | undefined): IsoDate | undefined; // input tak dipercaya (query URL), di-trim; undefined bila tidak valid
export function formatDate(value: IsoDate, style?: 'medium' | 'long'): string;    // id-ID: '30 Des 2026' (default), '30 Desember 2026'
export function toIsoDate(value: Date): IsoDate;                                  // tanggal lokal browser dari Date
export function todayIsoDate(now?: Date): IsoDate;                                // hari ini di zona waktu browser (WF-Q3)
```

- `isoDateSchema` dibangun dari `z.iso.date()` (zod 4.6.7) dengan pesan Indonesia. Test wajib: `2026-02-30` dan `2026-13-01` ditolak, `2028-02-29` diterima, `2027-02-29` ditolak, `''` memberi "Wajib diisi". Bila `z.iso.date()` tidak menolak tanggal yang tidak ada, tambahkan `refine` dengan `isIsoDate`.
- `formatDate` tidak pernah lewat `new Date('YYYY-MM-DD')` di zona lokal (itu tengah malam UTC dan bisa bergeser sehari): pecah tahun, bulan, hari, buat `Date.UTC`, lalu format dengan `timeZone: 'UTC'`. Test wajib dijalankan dengan `TZ` negatif dan positif (`America/Los_Angeles`, `Asia/Jakarta`) dan hasilnya sama.
- `IsoDate` dibandingkan sebagai string (`a < b`), karena formatnya berurutan secara leksikografis. Selisih hari dan aritmetika tanggal lain belum dibutuhkan; ditambahkan saat ada fitur yang memerlukan.
- Aturan entity (skill `feature-architecture`): tanggal tanpa jam `IsoDate`, opsional `IsoDate | null`; timestamp `Date` dari `parseDateTime`. DTO memakai `isoDateSchema` (atau `.nullable()`), mapper DTO ke entity menyalin string apa adanya.

### 6.2 `lineAmount` dan schema jumlah (#109)

```ts
/** Decimal string > 0. '' -> "Wajib diisi", 0 atau minus -> "Harus lebih dari 0". */
export const positiveDecimalStringSchema: z.ZodString;

/** jumlah × harga, dibulatkan half up (menjauhi nol) ke rupiah, dihitung dengan BigInt (BR-CORE-PROCUREMENT-012). null bila jumlah bukan decimal string atau hasil di luar safe integer. */
export function lineAmount(quantity: string, unitPrice: number): number | null;
/** Jumlah nilai baris; baris null dilewati. Mengembalikan null bila ada elemen bukan safe integer atau total di luar safe integer. */
export function sumLineAmounts(amounts: (number | null)[]): number | null;
```

- `lineAmount`: jumlah di-scale ke `BigInt` × 10^4 (pecahan dilengkapi nol sampai 4 digit), dikali `BigInt(unitPrice)`, lalu dibagi 10^4 dengan pembulatan half up menjauhi nol. Melempar hanya bila `unitPrice` bukan safe integer (bug pemanggil); bila `quantity` bukan decimal string yang valid atau hasil pembulatan di luar safe integer, mengembalikan `null` (tampil `-` di tabel, tidak merusak render saat pengguna salah ketik nol). `sumLineAmounts` juga mengembalikan `null` bila total di luar safe integer.
- Fixture bersama `fixtures/pricing/line-amount.json` (root repo): `{ "cases": [{ "quantity": "2.5", "unit_price": 14250, "expected": 35625 }, ...], "overflow_cases": [{ "quantity": "10000000", "unit_price": 1000000000, "expected": null }] }`, minimal contoh BR-CORE-PROCUREMENT-012 (`50` × 216000 = 10800000; `2.5` × 14250 = 35625), kasus pembulatan `0.3333` × 3 = 1 (0,9999 naik), `0.0001` × 4999 = 0 (0,4999 turun), `0.0001` × 5000 = 1 (0,5 naik), dan minus `-1.5` × 3 = -5 (-4,5 menjauhi nol), plus kasus overflow JS safe integer di `overflow_cases` (Go `int64` menampung sampai 9,22e18 sehingga menguji batas JS secara terpisah). Test Go `procurement` membaca `cases` dari file yang sama saat nilai baris diimplementasikan di backend; perubahan aturan pembulatan mengubah fixture dulu (`money-precision.md` bagian 3).

### 6.3 `DatePicker` (#110)

| Props | Catatan |
|---|---|
| `value` (bindable, `string`: `YYYY-MM-DD` atau `''`), `min?: string`, `max?: string`, `isDateUnavailable?: (date: string) => boolean`, `id`, `name`, `required?`, `invalid?`, `disabled?`, `readonly?`, `onValueChange?: (value: string) => void`, `labels?: { trigger, clear, previousMonth, nextMonth }` (default "Buka kalender", "Hapus tanggal", "Bulan sebelumnya", "Bulan berikutnya") | Membungkus `bits-ui` DatePicker: field segmen (hari, bulan, tahun, urutan dari locale `id-ID`: `hh/bb/tttt`) yang bisa diketik, tombol ikon `calendar` pembuka popover kalender. Root field memakai tampilan `TextField` (bingkai, invalid, disabled); karena segmen bukan `<input>`, ring wrapper memakai konstanta baru `SEGMENT_FIELD_FOCUS_RING` (`has-[[data-segment]:focus]`) di `utils/interactive.ts`, sejajar dengan `FIELD_FOCUS_RING`, dan tombol kalender memakai `INSET_FOCUS_RING`; di dalam `FormField`, grup segmen `aria-labelledby={field.labelId}` plus `aria-describedby` dan `aria-invalid` (tanpa `aria-required`, karena `bits-ui` memakai `role="group"` yang tidak mengizinkan `aria-required`; status wajib datang dari `*` di `Label` dan pesan validasi schema). `name` mengisi `<input type="hidden">` dengan `value` |

- Opsi `bits-ui` tetap: `locale: 'id-ID'`, `weekStartsOn: 1` (Senin), `weekdayFormat: 'short'` (Sen, Sel, ...), `fixedWeeks: true` (tinggi kalender tidak melompat), `numberOfMonths: 1`, `closeOnDateSelect: true`, `granularity: 'day'`.
- Konversi di `date-value.ts`: `toCalendarDate(value: string): CalendarDate | undefined` (`parseDate` dari `@internationalized/date`, `''` atau string tidak valid menjadi `undefined`) dan `fromDateValue(value: DateValue | undefined): string` (`toString()` atau `''`). Hanya file ini dan komponen tanggal yang meng-import `@internationalized/date`.
- `value` ditulis setiap kali tanggal lengkap (tiga segmen terisi) dan menjadi `''` saat segmen dikosongkan. Saat mengetik tahun, `onValueChange` terpanggil untuk tiap digit yang melengkapi tanggal (`0002-...`, `0020-...`, dst.); filter halaman yang langsung memuat data wajib melakukan debounce. Tanggal di luar `min`/`max` atau yang `isDateUnavailable` tetap ditulis, ditandai invalid oleh `bits-ui`, dan pesannya datang dari schema form (`refine` min/max di schema domain); di kalender, tanggal itu dinonaktifkan. Komponen tidak pernah membuang tanggal yang diketik diam-diam.
- `preventDeselect={isRequired}`: mengklik tanggal yang sudah terpilih di kalender saat `required` mempertahankan nilai; saat tidak `required`, nilai dikosongkan.
- Tombol hapus (ikon `x`, `labels.clear`) tampil saat `value` terisi, tidak `required`, dan tidak `disabled`/`readonly`; mengosongkan dan mengembalikan fokus ke segmen pertama.
- Kalender: permukaan `FLOATING_SURFACE`, judul bulan "Desember 2026" (id-ID), tombol bulan sebelumnya dan berikutnya (`labels`). Sel hari `size-9` (target 36px), `rounded-md`; terpilih `bg-brand-solid text-brand-fg`; hari ini `font-semibold` dengan border `line-strong`; luar bulan `text-ink-subtle`; nonaktif `opacity-50 cursor-not-allowed`; hover hanya pada sel aktif. Lompat tahun lewat kalender di luar cakupan; tahun jauh diketik di segmen.

### 6.4 `DateRangePicker` (#110)

| Props | Catatan |
|---|---|
| `start` dan `end` (bindable, `string`), `startName?`, `endName?`, `min?`, `max?`, `maxDays?: number`, `isDateUnavailable?`, `presets?: { label: string; start: string; end: string }[]`, `id`, `required?`, `invalid?`, `disabled?`, `readonly?`, `onValueChange?: (range: { start: string; end: string }) => void`, `labels?: { trigger, clear, previousMonth, nextMonth, start, end }` (tambahan "Tanggal mulai", "Tanggal akhir" sebagai `aria-label` tiap grup segmen) | Membungkus `bits-ui` DateRangePicker dengan opsi tetap seperti `DatePicker` kecuali `numberOfMonths: 2`. Dua grup segmen dalam satu bingkai, dipisah "–" (`aria-hidden`), masing-masing hanya memakai `aria-describedby` dan `aria-invalid` tanpa `aria-required` pada `role="group"`. `startName`/`endName` mengisi dua input tersembunyi |

- `start` dan `end` berdiri sendiri: salah satunya boleh `''` bila tidak `required` (filter "sejak tanggal X"). Menutup kalender setelah hanya memilih tanggal mulai menyimpan `start` dan membiarkan `end` kosong. Saat keduanya terisi, kalender mencegah `end < start`; validasi `end >= start` dan `maxDays` di schema form tetap wajib untuk tanggal yang diketik. `preventDeselect={isRequired}` dan debounce `onValueChange` di filter halaman berlaku sama seperti `DatePicker`.
- `presets` dirender sebagai daftar tombol di kiri kalender (di layar sempit di atasnya); memilih preset mengisi keduanya dan menutup popover. Preset dihitung pemanggil dengan `todayIsoDate()` dari `web-core`, karena `ui` tidak menentukan zona waktu.
- Pemakaian utama: filter laporan dan daftar (nilai ke URL sebagai `date_from`, `date_to`), bukan field dokumen. Dokumen dengan dua tanggal (tanggal PO dan jatuh tempo) memakai dua `DatePicker`.

## 7. Tampilan (#111)

### 7.1 `Tabs`

| Props | Catatan |
|---|---|
| `value` (bindable, `string`), `items: { value: string; label: string; disabled?: boolean; count?: number }[]`, `children: Snippet<[value: string]>`, `onValueChange?`, `labels?: { list }` (`aria-label` daftar tab, wajib bila halaman punya lebih dari satu `Tabs`) | Membungkus `bits-ui` Tabs, `activationMode: 'automatic'` (panah memilih langsung). Satu gaya: garis bawah. Daftar tab `border-b border-line gap-loose overflow-x-auto`; setiap tab `shrink-0`, `text-sm font-medium text-ink-muted` dengan `py-control-y`, fokus `INSET_FOCUS_RING` + `focus-visible:ring-inset`, aktif `text-ink` dan garis bawah 2px `bg-brand-solid` di `after:bottom-0` (agar tidak terpotong kontainer gulir atau memicu scrollbar vertikal), hover hanya pada tab aktif yang belum terpilih. Saat `activeValue` atau `items` berubah maupun pada render awal, daftar menyesuaikan `scrollLeft`-nya sendiri agar tab aktif masuk area terlihat tanpa memanggil `scrollIntoView`. `count` tampil sebagai `Badge` `neutral` di kanan label. Hanya panel aktif yang di-mount (`role="tabpanel"`, `aria-labelledby` ke tab-nya); `children` menerima `value` aktif dan merender isinya |

Pemakaian: halaman detail dengan bagian setara (PO: Ringkasan, Penerimaan, Riwayat). Pemanggil menyinkronkan `value` ke query URL `?tab=` bila tab perlu bisa dibagikan. Form tidak dipecah ke dalam tab, karena error di tab tersembunyi tidak terlihat; bagian form opsional memakai `Collapsible`.

### 7.2 `DescriptionList`

| Props | Catatan |
|---|---|
| `items: { label: string; value?: string \| number \| null; content?: Snippet; numeric?: boolean; span?: 1 \| 2 \| 3 }[]`, `columns?: 1 \| 2 \| 3` (default 2), `labels?: { empty }` (default "-") | `<dl>` grid: satu kolom di bawah `sm`, `columns` dari `md` ke atas, `gap-x-surface gap-y-loose`. Setiap item `<div>` berisi `<dt class="text-ink-muted text-sm">` di atas `<dd class="text-ink text-sm">`. `content` (snippet, misalnya `Badge` atau tautan) menang atas `value`; `value` `null`, `undefined`, atau `''` menampilkan `labels.empty`. `numeric` memasang `tabular-nums`. Komponen tidak memformat: pemanggil mengirim `formatIdr(...)`, `formatDate(...)`, dan seterusnya. `span` melebarkan item (alamat, catatan) |

Pemakaian: ringkasan header dokumen di halaman detail, di dalam `Card`.

### 7.3 `Sheet`

| Props | Catatan |
|---|---|
| Props `Dialog` (`open`, `title`, `description?`, `children`, `footer?`, `onOpenChange?`, `closeDisabled?`, `labels?: { close }`), `side?: 'right' \| 'left'` (default `right`), `size?: 'sm' \| 'md' \| 'lg'` (default `md`) | Dibangun di atas `bits-ui` Dialog seperti `Dialog` (#86), dengan perilaku yang sama: fokus terkunci, Escape dan klik di luar menutup kecuali `closeDisabled`, fokus kembali ke pemicu, klik di region toast tidak menutup. Panel setinggi layar menempel di sisi `side`, lebar `w-full` dengan maksimum `sm` 24rem, `md` 32rem, `lg` 40rem; `bg-surface-overlay border-l border-line shadow-lg` (sisi kiri: `border-r`), tanpa radius. Header (judul, deskripsi, tombol tutup) dan `footer` tetap; hanya isi yang scroll (`p-surface`). Masuk dengan geser 200ms ease-out, tanpa geser saat `prefers-reduced-motion` |

Pemakaian: form create/edit yang panjang sementara daftar tetap terlihat di belakangnya, panel filter, dan sidebar `AppShell` di layar kecil (#90, `side="left"`). Dialog konfirmasi tetap `ConfirmDialog`.

### 7.4 `Collapsible`

| Props | Catatan |
|---|---|
| `open` (bindable, `boolean`, default `false`), `title: string`, `description?: string`, `disabled?`, `children` | Membungkus `bits-ui` Collapsible. Pemicu tombol selebar container: judul `text-sm font-medium text-ink`, deskripsi `text-ink-muted text-sm`, ikon `chevron-down` yang berputar 180° saat terbuka (150ms); `aria-expanded` dan `aria-controls` dari `bits-ui`. Isi di-mount hanya saat terbuka. Tanpa bingkai sendiri; letakkan di dalam `Card` atau beri pemisah `border-t border-line` dari pemanggil lewat layout |

Pemakaian: bagian form opsional ("Informasi tambahan"). Field wajib tidak pernah berada di bagian yang tertutup. Saat submit gagal dan ada error di field di dalam bagian itu, form hook membukanya (`open = true`) supaya errornya terlihat.

## 8. Resep Tabel Baris

Berlaku untuk baris dokumen yang bisa diedit (PO, penerimaan barang, SO, stock opname; UF-K6). Kode contoh ada di skill `superforms` bagian 7; aturan di bawah adalah kontraknya.

- **Schema:** `items: z.array(lineSchema).min(1, 'Minimal satu baris')`. Setiap baris punya `key: z.string()` yang dibuat klien (`crypto.randomUUID()`) untuk key `{#each}` dan id kontrol; mapper input ke DTO membuang `key`. Field baris memakai schema bagian 5 dan 6: `quantity: positiveDecimalStringSchema`, `unitPrice: z.number().int().nonnegative().nullable().refine((v) => v !== null, 'Wajib diisi')` (default `null` agar field mulai kosong, bukan `0`; gunakan `z.number().int().nonnegative()` hanya bila `0` memang diinginkan sebagai nilai awal), referensi `itemId: z.string().min(1, 'Wajib diisi')`.
- **superforms:** `dataType: 'json'` wajib untuk data bersarang (tanpa itu array tidak terkirim); `$errors.items?.[i]?.quantity` untuk error field, `$errors.items?._errors` untuk error tingkat array ("Minimal satu baris"), ditampilkan dengan satu `HelperText tone="danger"` live (`live={true}`) di atas tabel bersama ringkasan jumlah baris yang belum valid (misalnya `"3 baris belum valid"`).
- **Markup:** primitif `Table` (`TableHeader`, `TableRow`, `TableCell`), bukan `DataTable`: baris yang diedit tidak butuh sorting atau pagination TanStack. Kolom: No, referensi (`Combobox`), satuan (`Select` dari satuan barang terpilih), jumlah (`QuantityField`, tanpa `unit` karena satuan di kolomnya sendiri), harga (`MoneyField`), nilai (baca saja, `numeric`), aksi. Baris total di `<tfoot>` dengan `numeric`. Di layar sempit tabel scroll horizontal di container-nya.
- **Label dan error per sel:** tidak ada `FormField` di sel (label akan berulang setiap baris). Setiap kontrol `aria-label="<Judul kolom> baris <n>"`, id `line-<key>-<field>`, `invalid`, dan `aria-describedby` ke `HelperText tone="danger" live={false}` di bawahnya dengan id `line-<key>-<field>-error` (tanpa `role="alert"` agar submit gagal dengan banyak baris salah tidak membacakan puluhan alert sekaligus).
- **Tambah dan hapus:** tombol `secondary` "Tambah baris" di bawah tabel menambah baris kosong dan memindahkan fokus ke kontrol pertama baris itu (`await tick()`, lalu fokus lewat id). Tombol hapus per baris `ghost` `size="icon"` dengan `aria-label="Hapus baris <n>"`, nonaktif saat hanya ada satu baris; setelah menghapus, fokus pindah ke kontrol pertama baris berikutnya, atau ke "Tambah baris" bila baris terakhir yang dihapus. Tanpa `ConfirmDialog` (belum tersimpan).
- **Keyboard:** urutan Tab alami per baris, kiri ke kanan. Tidak ada navigasi panah antar sel, karena panah milik `Combobox`, `Select`, dan caret field angka.
- **Satu komponen per baris:** `<Feature>LineRow.svelte` di `presentation/components/` memegang state pencarian `Combobox` baris itu (`inputValue`, query lookup sendiri dengan key berisi teks pencarian, sehingga pencarian yang sama memakai cache). Memilih referensi mengisi ulang satuan dan harga bawaan baris dari data lookup (misalnya harga beli terakhir, BR-CORE-PROCUREMENT-009); pengguna bisa mengubahnya sesudahnya. Di form edit, item terpilih tiap baris dimasukkan ke `items` `Combobox` baris itu (`web-foundation.md` bagian 6.3).
- **Nilai dan total:** `unitPrice !== null ? lineAmount(quantity, unitPrice) : null` per baris dan `sumLineAmounts` untuk total (bagian 6.2), ditampilkan dengan `formatIdr`; baris dengan jumlah/harga belum valid atau hasil overflow (`null`) menampilkan `-`. Nilai ini hanya tampilan: server menghitung ulang dan dokumen tersimpan menampilkan nilai dari server.
- **Error dari server:** path `items.0.unit_price` menjadi `items.0.unitPrice` lewat `toFieldErrors`, lalu `applyServerErrors` (#90) memasangnya ke `$errors.items[0].unitPrice`. Path berbasis indeks, jadi baris tidak boleh diurutkan ulang atau dihapus antara submit dan respons: kontrol baris dan tombol tambah/hapus nonaktif selama `$submitting`.
- **Ukuran:** sampai sekitar 100 baris tanpa virtualisasi. Dokumen yang lebih besar ditanyakan ke tech lead sebelum dibangun.
- **Kapan menjadi komponen:** saat fitur kedua memakai resep ini, task fitur itu mengusulkan komponen `@seduhan/ui` lewat kontrak ini (versi baru), bukan menyalin kodenya.

## 9. Test dan Storybook

- Project test dan aturan `web-foundation.md` bagian 10 berlaku. Logika murni (`*-input.ts`, `date-value.ts`, `iso-date.ts`, `line-amount.ts`) di project `server`; komponen di project `client`; setiap komponen punya story `Playground` dan story per state (default, disabled, invalid, readonly bila ada, kosong, terisi) dengan `addon-a11y` `test: 'error'` (`web-foundation.md` bagian 6.6).
- Setiap komponen yang membaca `FormField`: test wiring id atau `aria-labelledby`, `aria-describedby` ke hint dan error, `aria-invalid`, `aria-required` (kecuali `DatePicker` dan `DateRangePicker` yang tidak memasang `aria-required` pada `role="group"`), mengikuti test `TextField` dan `Select` dari #85 dan #86.
- Test pointer di project `client` mengirim event pointer langsung (`packages/ui/src/test/pointer.ts`), karena project itu tidak memuat CSS tema.
- Test wajib per komponen selain yang di bagian 5.4 dan 6.1: `SearchField` (debounce dengan fake timer, Enter dan hapus langsung, Escape kosong diteruskan ke `Dialog`), `Alert` (role per tone hanya saat `live`), `RadioGroup` (panah memilih, satu tab stop), `Switch` (Space mengubah, label `children` bisa diklik), `DatePicker` (header hari pertama "Sen", urutan segmen hari-bulan-tahun, tanggal di luar `max` tetap ditulis dan `aria-invalid`, tombol hapus, input tersembunyi), `DateRangePicker` (hanya `start` setelah menutup, preset mengisi keduanya), `Tabs` (panah dan panel aktif saja yang di-mount), `Sheet` (fokus terkunci, Escape, `closeDisabled`, klik toast tidak menutup), `Collapsible` (`aria-expanded`), `DescriptionList` (nilai kosong menjadi `labels.empty`), `FormField` (semua test #85 lulus tanpa diubah; `labelId` ada di context).

## 10. Pemetaan ke Task

| Task | Bagian | Catatan |
|---|---|---|
| #107 fields-basic | 3, 4, 9 | Termasuk `labelId` di `FormFieldContext` dan ekspor publik `joinIds` |
| #108 fields-number | 3, 5, 9 | `utils/number-input.ts` dan dua fixture |
| #109 iso-date | 3, 6.1, 6.2, 9 | Juga `positiveDecimalStringSchema`, `lineAmount`, `sumLineAmounts`, dan `fixtures/pricing/line-amount.json`; diblokir #88 (`web-core/format`) |
| #110 date | 3, 6.3, 6.4, 9 | `@internationalized/date` 3.12.4 sudah ada di `ui` (UF-K3); task ini tidak menambah dependency, hanya memastikan versinya tetap. Memakai `labelId` dari #107 |
| #111 display | 3, 7, 9 | `Sheet` berbagi logika toast dan `closeDisabled` dengan `Dialog`; ambil, jangan salin |

## 11. Pertanyaan Terbuka

| # | Pertanyaan | Dampak | Sementara |
|---|---|---|---|
| UF-Q1 | Zona waktu untuk "hari ini" (company atau browser), sama dengan WF-Q3 | `todayIsoDate`, preset rentang, isi awal tanggal dokumen | Zona waktu browser |
| UF-Q2 | `FileUpload` dibutuhkan atau tidak (lampiran faktur SIN, bukti RCV) | Komponen baru di versi kontrak berikutnya | Di luar epic #105 |
| UF-Q3 | Kontras non-teks `Switch` dengan token yang ada (bagian 4.5) | Token baru bila gagal 3:1 | Token di bagian 4.5; hasil pemeriksaan dilaporkan di PR #107 |
