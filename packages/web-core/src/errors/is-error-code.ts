import { AppError } from './app-error';

export function isErrorCode<C extends string>(
	error: unknown,
	...codes: C[]
): error is AppError & { readonly code: C } {
	return error instanceof AppError && codes.includes(error.code as C);
}
