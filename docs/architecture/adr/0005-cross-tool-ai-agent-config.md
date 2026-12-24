# ADR-0005: Konfigurasi AI agent lintas tool dengan AGENTS.md dan .agents/

| | |
|---|---|
| **Status** | Accepted |
| **Tanggal** | 2026-12-24 |
| **Pengambil keputusan** | Tech lead project |
| **Dikonsultasikan ke** | - |
| **Menggantikan** | - |
| **Terkait** | ADR-0001 |

---

## Konteks

Tim memakai beberapa AI coding agent: **Claude Code**, **Gemini CLI**, dan **Antigravity**. Monorepo berisi tiga stack (Go, Svelte, Flutter), sehingga setiap agent membutuhkan instruksi, rules per stack, dan skills (workflow langkah demi langkah) yang konsisten.

Setiap tool membaca konfigurasi dari lokasi berbeda (per Desember 2026):

| Tool | Instruksi | Rules | Skills (`SKILL.md`) |
|---|---|---|---|
| Claude Code | `CLAUDE.md`, atau `AGENTS.md` jika tidak ada `CLAUDE.md`; mendukung import `@AGENTS.md` | `.claude/rules/` (frontmatter `paths:`), file bersarang | `.claude/skills/`, tidak membaca `.agents/` |
| Antigravity | `AGENTS.md` / `GEMINI.md` di folder mana pun | `.agents/rules/`, file bersarang | `.agents/skills/` |
| Gemini CLI | `GEMINI.md` secara default, bisa diarahkan ke `AGENTS.md` lewat `context.fileName` | file bersarang | `.gemini/skills/` atau `.agents/skills/` |

Format instruksi (Markdown) dan skills (standar `SKILL.md`) sudah sama. Perbedaannya hanya lokasi file.

## Faktor Pertimbangan

1. Satu sumber kebenaran, tanpa salinan yang bisa berbeda isi
2. Semua tool membaca instruksi dan skills yang sama
3. Rules per stack hanya dimuat saat relevan
4. Perawatan mudah

## Opsi yang Dipertimbangkan

### Opsi 1: Konfigurasi terpisah per tool

- **Kelebihan:** setiap tool memakai fitur khususnya sepenuhnya.
- **Kekurangan:** isi diduplikasi dan pasti berbeda seiring waktu.

### Opsi 2: Symlink semua file ke satu sumber

- **Kelebihan:** satu sumber.
- **Kekurangan:** `CLAUDE.md` yang di-symlink tidak bisa memuat instruksi khusus Claude, dan symlink bermasalah di Windows.

### Opsi 3: AGENTS.md dan .agents/ sebagai sumber, dihubungkan dengan mekanisme bawaan tiap tool

- **Kelebihan:** satu sumber, memakai mekanisme resmi masing-masing tool, symlink hanya di satu tempat.
- **Kekurangan:** rules dengan scope path belum memiliki format frontmatter yang sama di semua tool.

## Keputusan

Kami memilih **Opsi 3**.

```
AGENTS.md                         # sumber utama instruksi (root)
CLAUDE.md                         # @AGENTS.md + instruksi khusus Claude
.gemini/settings.json             # context.fileName: ["AGENTS.md"]
.agents/
  skills/                         # sumber utama skills
  rules/                          # rules per topik atau stack
.claude/
  skills -> ../.agents/skills     # symlink
  rules/                          # rules dengan scope path untuk Claude
  settings.json                   # hooks dan permission khusus Claude
apps/<app>/AGENTS.md              # instruksi spesifik app, dibaca semua tool
```

Ketentuan:

1. **Instruksi** ditulis di `AGENTS.md` (root dan per app). `CLAUDE.md` hanya mengimpor `@AGENTS.md` dan menambahkan hal khusus Claude.
2. **Skills** ditulis sekali di `.agents/skills/`. Claude Code mengaksesnya lewat symlink `.claude/skills`.
3. **Rules per stack** diberi scope path. Sebagai awal, rules ditulis di `.agents/rules/`. Cara menyajikannya ke Claude (symlink dengan frontmatter ganda atau file terpisah) diputuskan setelah diuji di kedua tool.
4. **Pembagian isi:** rules berisi kewajiban dan larangan singkat, skills berisi resep langkah demi langkah dan merujuk ke rules tanpa menyalin isinya. Alasan panjang dirujuk ke ADR.
5. **Bahasa:** semua file konfigurasi agent (`AGENTS.md`, rules, skills) ditulis dalam bahasa Inggris. Dokumentasi produk di `docs/` boleh berbahasa Indonesia.
6. **Format kode** dijaga oleh pre-commit hook git (misalnya `lefthook`), karena hooks setiap tool tidak bisa dibagi.
7. `.agents/` tidak boleh dimasukkan ke `.gitignore`, karena Antigravity berhenti mengindeks folder yang di-ignore.

Rules dan skills awal diadaptasi dari project sebelumnya (flex-be dan flex-fe), dengan penyesuaian untuk multi-outlet, UUID v7, dan outbox pattern.

## Konsekuensi

### Positif

- Semua anggota tim mendapat instruksi dan skills yang sama, apa pun tool-nya.
- Perubahan cukup dilakukan di satu tempat.

### Negatif / Trade-off

- Instruksi khusus satu tool (misalnya hooks Claude) tetap dikelola terpisah.
- Scope path untuk rules perlu diuji karena format frontmatter berbeda antar tool.

### Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Symlink rusak di Windows | Wajibkan `core.symlinks=true` dan Developer Mode, atau ganti dengan script sinkronisasi yang dicek di CI |
| Lokasi konfigurasi tool berubah (dokumentasi Antigravity dan Gemini CLI masih sering berubah) | Tinjau ADR ini saat tool memperbarui konvensinya |
| Rules tidak dimuat oleh salah satu tool | Uji setiap rule baru di ketiga tool saat setup |

## Tindak Lanjut

- [ ] Buat `AGENTS.md` root, `CLAUDE.md`, `.gemini/settings.json`, dan symlink `.claude/skills`
- [ ] Uji format frontmatter rules dengan scope path di Claude Code dan Antigravity
- [ ] Port rules dan skills Go dari flex-be beserta penyesuaiannya
- [ ] Tulis rules Svelte (dari flex-fe) dan Flutter saat app tersebut mulai dikerjakan

## Kapan Ditinjau Ulang

- Jika ketiga tool sudah sepakat pada satu lokasi dan format yang sama untuk rules dan skills.
- Jika tim berhenti memakai salah satu tool.

## Referensi

- [AGENTS.md](https://agents.md)
- [Claude Code reads AGENTS.md](https://claude.com/changelog/claude-code-reads-agents-md)
- [Antigravity: Rules](https://www.antigravity.google/docs/rules/)
- [Antigravity: Agent Skills](https://www.antigravity.google/docs/skills)
- [Gemini CLI: GEMINI.md](https://geminicli.com/docs/cli/gemini-md/)
- [Gemini CLI: Agent Skills](https://geminicli.com/docs/cli/skills/)
