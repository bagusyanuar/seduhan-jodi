import { mapApiError } from '../errors/map-api-error';
import { err, ok, type Result } from '../result';

export async function safeApiCall<T>(fn: () => Promise<T>): Promise<Result<T>> {
	try {
		const data = await fn();
		return ok(data);
	} catch (error) {
		return err(mapApiError(error));
	}
}
