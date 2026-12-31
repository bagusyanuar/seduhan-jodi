const dateFormatter = new Intl.DateTimeFormat('id-ID', {
	dateStyle: 'medium'
});

const dateTimeFormatter = new Intl.DateTimeFormat('id-ID', {
	dateStyle: 'medium',
	timeStyle: 'short'
});

export function formatDateTime(value: Date, style: 'date' | 'datetime' = 'datetime'): string {
	if (Number.isNaN(value.getTime())) {
		throw new RangeError('Invalid Date');
	}
	return style === 'date' ? dateFormatter.format(value) : dateTimeFormatter.format(value);
}
