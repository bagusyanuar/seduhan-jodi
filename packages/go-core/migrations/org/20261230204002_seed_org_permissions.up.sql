INSERT INTO org.permissions (code, module, group_label, label, description, sort_order, owner_only_grant) VALUES
    ('org.user.view', 'org', 'Office: User', 'Lihat user', 'Lihat daftar dan detail user', 10, false),
    ('org.user.manage', 'org', 'Office: User', 'Kelola user (buat, ubah, nonaktifkan, aktifkan kembali)', 'Buat, ubah, nonaktifkan, dan aktifkan kembali user', 20, true),
    ('org.user.reset_password', 'org', 'Office: User', 'Reset password user lain', 'Reset password sementara user lain', 30, false),
    ('org.role.view', 'org', 'Office: Role', 'Lihat role dan permission', 'Lihat daftar role dan permission', 40, false),
    ('org.role.manage', 'org', 'Office: Role', 'Kelola role', 'Buat, ubah, nonaktifkan, dan aktifkan kembali role', 50, true),
    ('org.login_history.view', 'org', 'Office: User', 'Lihat riwayat login semua user', 'Lihat riwayat percobaan login semua user', 60, false),
    ('org.company.manage', 'org', 'Office: Pengaturan', 'Kelola pengaturan company dan lokasi', 'Ubah profil company dan lokasi', 70, false),
    ('org.company_tax.manage', 'org', 'Office: Pengaturan', 'Ubah status pajak company', 'Ubah status PKP dan NPWP company', 80, true)
ON CONFLICT (code) DO NOTHING;

INSERT INTO org.builtin_roles (code, name, description, sort_order) VALUES
    ('owner', 'Owner', 'Pemilik usaha dengan semua hak akses', 10),
    ('admin', 'Admin', 'Administrator operasional backoffice', 20),
    ('warehouse_staff', 'Staf gudang', 'Staf operasional gudang', 30),
    ('purchasing', 'Purchasing', 'Pengelola pembelian dan pemasok', 40),
    ('sales_admin', 'Admin penjualan', 'Pengelola pesanan dan penjualan', 50),
    ('finance', 'Finance', 'Pengelola keuangan dan akuntansi', 60)
ON CONFLICT (code) DO NOTHING;

INSERT INTO org.builtin_role_permissions (role_code, permission_code) VALUES
    ('admin', 'org.user.view'),
    ('admin', 'org.user.manage'),
    ('admin', 'org.user.reset_password'),
    ('admin', 'org.role.view'),
    ('admin', 'org.role.manage'),
    ('admin', 'org.login_history.view'),
    ('admin', 'org.company.manage')
ON CONFLICT (role_code, permission_code) DO NOTHING;
