export interface DemoItem {
	id: string;
	code: string;
	name: string;
	category: string;
	stock: number;
}

const NAMES = ['Gula pasir', 'Kopi arabika', 'Susu UHT', 'Teh hijau', 'Sirup karamel', 'Cup 12 oz'];
const CATEGORIES = ['Bahan baku', 'Minuman', 'Kemasan'];

/** Deterministic rows so tests and stories see the same table. */
export function seedItems(count: number): DemoItem[] {
	return Array.from({ length: count }, (_, i) => {
		const n = i + 1;
		return {
			id: `item-${n}`,
			code: `BRG-${String(n).padStart(3, '0')}`,
			name: `${NAMES[i % NAMES.length]} ${n}`,
			category: CATEGORIES[i % CATEGORIES.length] ?? 'Lainnya',
			stock: (n * 37) % 500
		};
	});
}
