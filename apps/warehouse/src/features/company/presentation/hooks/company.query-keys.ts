export const companyKeys = {
	all: ['company'] as const,
	detail: () => [...companyKeys.all, 'detail'] as const,
	warehouse: () => [...companyKeys.all, 'warehouse'] as const
};

export const locationLookupKeys = {
	all: ['location', 'lookup'] as const
};
