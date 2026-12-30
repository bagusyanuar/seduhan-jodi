export interface AppErrorOptions {
	code: string;
	message: string;
	status?: number | null;
	details?: unknown;
	cause?: unknown;
}

export class AppError extends Error {
	readonly code: string;
	readonly status: number | null;
	readonly details: unknown;

	constructor(options: AppErrorOptions) {
		super(options.message, options.cause !== undefined ? { cause: options.cause } : undefined);
		this.name = new.target.name;
		this.code = options.code;
		this.status = options.status ?? null;
		this.details = options.details ?? null;
	}
}

export interface ValidationErrorOptions extends AppErrorOptions {
	fieldErrors?: Record<string, string[]>;
}

export class ValidationError extends AppError {
	readonly fieldErrors: Record<string, string[]>;

	constructor(options: ValidationErrorOptions) {
		super(options);
		this.fieldErrors = options.fieldErrors ?? {};
	}
}

export class UnprocessableError extends AppError {}

export class UnauthorizedError extends AppError {}

export class ForbiddenError extends AppError {}

export class NotFoundError extends AppError {}

export class ConflictError extends AppError {}

export interface LockedErrorOptions extends AppErrorOptions {
	lockedUntil?: Date | null;
}

export class LockedError extends AppError {
	readonly lockedUntil: Date | null;

	constructor(options: LockedErrorOptions) {
		super(options);
		this.lockedUntil = options.lockedUntil ?? null;
	}
}

export interface ServerErrorOptions extends AppErrorOptions {
	requestId?: string | null;
}

export class ServerError extends AppError {
	readonly requestId: string | null;

	constructor(options: ServerErrorOptions) {
		super(options);
		this.requestId = options.requestId ?? null;
	}
}

export class NetworkError extends AppError {}

export class ResponseShapeError extends AppError {}
