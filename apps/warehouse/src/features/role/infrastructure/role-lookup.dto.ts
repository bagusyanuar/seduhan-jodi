import { defineDto } from '@seduhan/web-core';
import { z } from 'zod';

export const roleLookupItemDto = defineDto(
	'org/roles#RoleLookupItem',
	z.object({
		id: z.uuid(),
		name: z.string(),
		code: z.string().nullable().optional()
	})
);
export type RoleLookupItemDto = z.output<typeof roleLookupItemDto>;
