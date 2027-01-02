# Architecture Decision Records (ADR)

Catatan keputusan teknis penting di Seduhan Jodi. Setiap ADR membahas **satu** keputusan: konteks, opsi yang dipertimbangkan, keputusan, dan konsekuensinya.

Template: [`../../templates/adr-template.md`](../../templates/adr-template.md)

## Aturan

- File diberi nama `NNNN-judul-keputusan.md` dengan nomor urut yang tidak pernah dipakai ulang.
- ADR berstatus `Accepted` **tidak diedit isinya**. Jika keputusan berubah, buat ADR baru, lalu ubah status ADR lama menjadi `Superseded oleh ADR-XXXX`. Perbaikan typo atau link diperbolehkan.
- Setiap ADR baru ditambahkan ke daftar di bawah.

## Daftar ADR

| No | Judul | Status | Tanggal |
|---|---|---|---|
| [0001](./0001-monorepo-pnpm-turborepo.md) | Monorepo dengan pnpm workspace dan Turborepo | Accepted | 2026-12-24 |
| [0002](./0002-go-modular-monolith.md) | Backend Go sebagai modular monolith | Accepted | 2026-12-24 |
| [0003](./0003-flutter-for-tablet-apps.md) | Flutter untuk aplikasi tablet (POS, KDS, ESS) | Accepted | 2026-12-24 |
| [0004](./0004-powersync-offline-first-pos.md) | PowerSync untuk POS offline-first | Accepted | 2026-12-24 |
| [0005](./0005-cross-tool-ai-agent-config.md) | Konfigurasi AI agent lintas tool dengan AGENTS.md dan .agents/ | Accepted | 2026-12-24 |
| [0006](./0006-backoffice-svelte-spa.md) | Backoffice sebagai SvelteKit SPA dengan UI library sendiri dan client API hasil generate | Accepted, keputusan 3 digantikan oleh ADR-0015 | 2026-12-24 |
| [0007](./0007-flutter-app-stack.md) | Stack aplikasi Flutter (Riverpod, Drift + PowerSync, UI kit `S`, package Dart bersama) | Accepted | 2026-12-24 |
| [0008](./0008-database-and-migration-strategy.md) | Strategi database dan migration (satu PostgreSQL, schema dan migration per modul) | Accepted | 2026-12-24 |
| [0009](./0009-multi-company-and-distribution-module.md) | Multi-company dalam satu database, dengan modul distribution untuk bisnis distributor | Superseded oleh ADR-0010 | 2026-12-25 |
| [0010](./0010-separate-systems-per-management.md) | Sistem terpisah per manajemen (Seduhan Jodi dan Yuli) dalam satu monorepo, integrasi menyusul | Accepted, bagian struktur backend digantikan oleh ADR-0012 | 2026-12-25 |
| [0011](./0011-team-split-and-module-ownership.md) | Pembagian tim per sistem, fondasi bersama lebih dulu, dan kepemilikan modul | Accepted, pemegang modul `org` dan definisi selesai fase 0 digantikan oleh ADR-0014; nama `backoffice-core` digantikan oleh ADR-0015 | 2026-12-25 |
| [0012](./0012-backend-apps-per-system-and-go-core.md) | Aplikasi backend per sistem dengan Go module bersama `packages/go-core` dan `go.work` | Accepted | 2026-12-25 |
| [0013](./0013-docs-per-system.md) | Dokumentasi produk per sistem, dengan spek modul bersama terpisah | Accepted | 2026-12-25 |
| [0014](./0014-org-module-built-by-warehouse-developer.md) | Inti modul `org` dibangun developer sistem warehouse | Accepted | 2026-12-27 |
| [0015](./0015-hand-written-dto-and-contract-check.md) | DTO dan schema Zod tulis tangan dengan contract check terhadap OpenAPI spec, serta nama package `@seduhan/web-core` | Accepted | 2026-12-29 |
| [0016](./0016-hosting-deploy-backup.md) | Hosting di VPS dengan Docker Compose, deploy lewat GitHub Actions, dan backup ke Google Drive | Accepted, pemicu deploy staging dan cara memberi tag rilis digantikan oleh ADR-0017 | 2027-01-02 |
| [0017](./0017-release-by-tag-command.md) | Rilis staging dan production lewat command yang memasang git tag | Accepted | 2027-01-02 |
