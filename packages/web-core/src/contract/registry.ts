import { z } from 'zod';

/**
 * Every DTO schema mapped to a spec component, as `'<file>#<Component>'`
 * (web-foundation.md section 8). Browser-safe: no `node:` import here.
 */
export const contractRegistry = z.registry<{ spec: string }>();

/** Registers `schema` as the DTO of the spec component `spec` and returns the same schema. */
export function defineDto<S extends z.ZodType>(spec: string, schema: S): S {
	contractRegistry.add(schema, { spec });
	return schema;
}
