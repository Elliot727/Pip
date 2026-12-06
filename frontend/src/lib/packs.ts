/** Ranked-quiz position packs. Colour themes in ThemePicker are not packs. */
export const PACK_IDS = ['', 'holding', 'backgame', 'prime', 'blitz', 'race', 'opening'] as const;

export type PackId = (typeof PACK_IDS)[number];

export const PACKS: { id: PackId; name: string }[] = [
	{ id: '', name: 'All packs' },
	{ id: 'holding', name: 'Holding' },
	{ id: 'backgame', name: 'Backgame' },
	{ id: 'prime', name: 'Prime' },
	{ id: 'blitz', name: 'Blitz' },
	{ id: 'race', name: 'Race' },
	{ id: 'opening', name: 'Opening' }
];

const PACK_KEY = 'pip-quiz-pack-v1';

export function isPackId(value: string): value is PackId {
	return (PACK_IDS as readonly string[]).includes(value);
}

export function loadPackId(): PackId {
	try {
		const stored = localStorage.getItem(PACK_KEY);
		if (stored != null && isPackId(stored)) return stored;
	} catch {
		/* ignore */
	}
	return '';
}

export function savePackId(id: PackId) {
	try {
		localStorage.setItem(PACK_KEY, id);
	} catch {
		/* ignore */
	}
}

export function packEmptyMessage(id: PackId): string {
	if (!id) {
		return 'The ranked quiz bank is empty. Curated positions will appear here once the bank is populated.';
	}
	const name = PACKS.find((pack) => pack.id === id)?.name ?? id;
	return `No ${name.toLowerCase()} positions in the ranked bank yet.`;
}
