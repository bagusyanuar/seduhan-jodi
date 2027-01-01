import type { RoleRefDto, UserListItemDto } from './user.dto';

const ROLES: readonly RoleRefDto[] = [
	{ id: '0195a1b2-0000-7000-8000-000000000101', name: 'Admin Gudang', code: 'warehouse_admin' },
	{ id: '0195a1b2-0000-7000-8000-000000000102', name: 'Staf Gudang', code: 'warehouse_staff' },
	{ id: '0195a1b2-0000-7000-8000-000000000103', name: 'Keuangan', code: 'finance' },
	{ id: '0195a1b2-0000-7000-8000-000000000104', name: 'Kurir', code: null }
];

const SEED_NAMES: readonly [string, string][] = [
	['Adi Nugroho', 'adi.nugroho'],
	['Agus Pratama', 'agus.pratama'],
	['Aisyah Putri', 'aisyah.putri'],
	['Andi Wijaya', 'andi.wijaya'],
	['Anita Kusuma', 'anita.kusuma'],
	['Arif Hidayat', 'arif.hidayat'],
	['Ayu Lestari', 'ayu.lestari'],
	['Bagas Saputra', 'bagas.saputra'],
	['Bambang Susanto', 'bambang.susanto'],
	['Bayu Permana', 'bayu.permana'],
	['Budi Santoso', 'budi.santoso'],
	['Cahya Ramadhan', 'cahya.ramadhan'],
	['Citra Dewi', 'citra.dewi'],
	['Dani Kurniawan', 'dani.kurniawan'],
	['Dewi Anggraini', 'dewi.anggraini'],
	['Dian Kartika', 'dian.kartika'],
	['Dimas Prasetyo', 'dimas.prasetyo'],
	['Eka Wulandari', 'eka.wulandari'],
	['Eko Wahyudi', 'eko.wahyudi'],
	['Fajar Maulana', 'fajar.maulana'],
	['Fitri Handayani', 'fitri.handayani'],
	['Gilang Ramadhan', 'gilang.ramadhan'],
	['Hana Safitri', 'hana.safitri'],
	['Hendra Gunawan', 'hendra.gunawan'],
	['Indah Permata', 'indah.permata'],
	['Irfan Hakim', 'irfan.hakim'],
	['Joko Purnomo', 'joko.purnomo'],
	['Kartika Sari', 'kartika.sari'],
	['Larasati Utami', 'larasati.utami'],
	['Maya Puspita', 'maya.puspita'],
	['Nadia Rahma', 'nadia.rahma'],
	['Putra Mahendra', 'putra.mahendra'],
	['Rina Melati', 'rina.melati'],
	['Rizky Fauzan', 'rizky.fauzan'],
	['Siti Rahayu', 'siti.rahayu']
];

export interface UserSeedRecord {
	dto: UserListItemDto;
	createdAtMs: number;
}

export const USER_SEED_RECORDS: readonly UserSeedRecord[] = SEED_NAMES.map(
	([name, username], index) => {
		const num = String(index + 1).padStart(2, '0');
		const role = ROLES[index % ROLES.length]!;
		const secondaryRole = index % 5 === 0 ? ROLES[(index + 1) % ROLES.length]! : null;
		const status = index % 7 === 6 ? 'inactive' : 'active';
		const hasEmail = index % 6 !== 5;
		const hasLogin = index % 4 !== 3;
		const createdAtMs = Date.UTC(2026, 0, 1 + index, 8, 0, 0);
		const lastLoginMs = Date.UTC(2026, 11, 1 + (index % 28), 9 + (index % 8), 15, 0);

		const dto: UserListItemDto = {
			id: `0195a1b2-0000-7000-8000-0000000010${num}`,
			name,
			username,
			email: hasEmail ? `${username}@yuli.example` : null,
			status,
			must_change_password: index % 9 === 0,
			last_login_at: hasLogin ? new Date(lastLoginMs).toISOString() : null,
			roles: secondaryRole ? [role, secondaryRole] : [role]
		};

		return { dto, createdAtMs };
	}
);

export const MOCK_USER_SEEDS: readonly UserListItemDto[] = USER_SEED_RECORDS.map((r) => r.dto);
