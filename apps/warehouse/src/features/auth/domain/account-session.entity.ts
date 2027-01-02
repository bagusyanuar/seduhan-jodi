export interface AccountSession {
	id: string;
	userAgent: string | null;
	ip: string | null;
	createdAt: Date;
	lastUsedAt: Date;
	isCurrent: boolean;
}
