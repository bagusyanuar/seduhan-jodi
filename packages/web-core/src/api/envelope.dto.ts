import { z } from 'zod';
import { defineDto } from '../contract/registry';

// Envelope DTOs of api-spec/common.yaml (web-foundation.md section 7.2).
// Wire shape only: no transform or default (section 8.1).

export const paginationMetaDto = defineDto(
	'common#PaginationMeta',
	z.object({
		page: z.number().int(),
		per_page: z.number().int(),
		total_data: z.number().int(),
		total_pages: z.number().int()
	})
);
export type PaginationMetaDto = z.output<typeof paginationMetaDto>;

export const metaDto = defineDto(
	'common#Meta',
	z.object({
		pagination: paginationMetaDto.optional(),
		summary: z.record(z.string(), z.unknown()).optional()
	})
);
export type MetaDto = z.output<typeof metaDto>;

export const errorDto = defineDto(
	'common#Error',
	z.object({
		code: z.string(),
		message: z.string(),
		details: z.unknown().optional()
	})
);
export type ErrorDto = z.output<typeof errorDto>;

export const errorEnvelopeDto = defineDto(
	'common#ErrorEnvelope',
	z.object({
		success: z.literal(false),
		message: z.string().optional(),
		data: z.unknown(),
		error: errorDto
	})
);
export type ErrorEnvelopeDto = z.output<typeof errorEnvelopeDto>;

export const successEnvelopeDto = defineDto(
	'common#SuccessEnvelope',
	z.object({
		success: z.literal(true),
		message: z.string().optional(),
		data: z.unknown(),
		meta: metaDto.optional()
	})
);
export type SuccessEnvelopeDto = z.output<typeof successEnvelopeDto>;
