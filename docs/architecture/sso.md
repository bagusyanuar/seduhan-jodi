# Rancangan SSO (Belum Dibangun)

> Status: rancangan awal. Keputusan final dibuat lewat ADR tersendiri saat SSO dikerjakan.

Aturan yang berlaku **sekarang** agar SSO tidak terhalang (login lewat satu interface provider, identitas terpisah dari user, otorisasi tetap lokal, token tetap diterbitkan sendiri) ada di rule `.agents/rules/go-authentication.md` bagian 6.

## Bentuk yang Diharapkan

- Identity provider OIDC eksternal yang bukan milik salah satu sistem, sehingga keduanya tetap berdiri sendiri. Pakai software IdP open-source yang matang (misalnya Zitadel atau Keycloak) dengan brand login grup, jangan membuat IdP sendiri.
- **Login lokal tetap tersedia di samping SSO.** Tiap aplikasi tetap punya halaman login email dan password, ditambah tombol "masuk dengan akun grup". Admin boleh mewajibkan SSO saja untuk user tertentu (misalnya owner, finance).
- **Authorization Code flow dengan PKCE (hanya `S256`, tidak pernah `plain`)**, dengan `state` dan `nonce` diperiksa serta redirect URI yang persis sama.
- Aplikasi web: API Go bertindak sebagai **confidential client** (backend-for-frontend). Browser tidak pernah memegang token IdP; API memasang refresh cookie `HttpOnly` seperti biasa.
- Mobile (ESS): browser sistem dengan PKCE sebagai public client, lalu aplikasi menukar hasilnya ke API Go miliknya untuk mendapat token internal.

## Penautan Akun

**Penautan akun tidak pernah membuat user baru.** Penautan menambah baris di `org.user_identities` untuk `user_id` yang sudah ada, sehingga semua riwayat (dokumen, approval, audit) tetap pada user yang sama.

Cara yang didukung:

- Mandiri: user yang sudah login menautkan akun grup dari profilnya (membuktikan kredensial lokal dan akun IdP).
- Otomatis saat login SSO pertama berdasarkan email, hanya jika IdP menandai email sudah terverifikasi dan IdP dikelola perusahaan.
- Persiapan massal oleh admin: akun grup dibuat untuk user yang ada berdasarkan email, ditautkan saat login pertama.

Ketentuan:

- Satu identitas IdP (`provider` + `subject`) tertaut ke paling banyak satu user per sistem (unique constraint). Penautan dan pelepasan diaudit.
- Penautan tidak pernah mengubah role; role tetap diberikan manual di tiap sistem.
- Satu akun admin lokal per sistem tetap ada sebagai akses darurat jika IdP mati.
