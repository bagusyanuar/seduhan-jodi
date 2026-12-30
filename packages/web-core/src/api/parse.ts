import { z } from 'zod';
import { ResponseShapeError } from '../errors/app-error';
import { LOCAL_ERROR_MESSAGES } from '../errors/map-api-error';
import { successEnvelopeDto, type PaginationMetaDto } from './envelope.dto';

function issuePaths(issues: readonly z.core.$ZodIssue[], prefix?: string): string[] {
	const paths = issues.map((issue) => {
		const joined = issue.path.map(String).join('.');
		if (prefix) {
			return joined ? `${prefix}.${joined}` : prefix;
		}
		return joined || '$';
	});
	return [...new Set(paths)];
}

function shapeError(paths: string[]): ResponseShapeError {
	return new ResponseShapeError({
		code: 'RESPONSE_SHAPE',
		message: `${LOCAL_ERROR_MESSAGES.RESPONSE_SHAPE} (${paths.join(', ')})`,
		status: null,
		details: { paths }
	});
}

export function parseApiResponse<S extends z.ZodType>(schema: S, raw: unknown): z.output<S> {
	const envelope = successEnvelopeDto.safeParse(raw);
	if (!envelope.success) {
		throw shapeError(issuePaths(envelope.error.issues));
	}

	const payload = schema.safeParse(envelope.data.data);
	if (!payload.success) {
		throw shapeError(issuePaths(payload.error.issues, 'data'));
	}

	return payload.data;
}

export function parseApiResponseWithMeta<S extends z.ZodType>(
	schema: S,
	raw: unknown
): { data: z.output<S>; meta: PaginationMetaDto } {
	const envelope = successEnvelopeDto.safeParse(raw);
	if (!envelope.success) {
		throw shapeError(issuePaths(envelope.error.issues));
	}

	const pagination = envelope.data.meta?.pagination;
	if (!pagination) {
		throw shapeError(['meta.pagination']);
	}

	const payload = schema.safeParse(envelope.data.data);
	if (!payload.success) {
		throw shapeError(issuePaths(payload.error.issues, 'data'));
	}

	return { data: payload.data, meta: pagination };
}
