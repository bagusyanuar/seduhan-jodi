// Canonical form shared by both sides of the contract check (web-foundation.md
// section 8.4): an OpenAPI 3.0 component from a bundled spec, and the
// `z.toJSONSchema(..., { target: 'openapi-3.0' })` output of a DTO.

export type CanonicalKind =
	'string' | 'integer' | 'number' | 'boolean' | 'object' | 'array' | 'free-object' | 'unknown';

export interface CanonicalSchema {
	kind: CanonicalKind;
	nullable: boolean;
	format?: string;
	/** Values serialized with `JSON.stringify`, sorted, without `null`. */
	enum?: string[];
	properties?: Record<string, CanonicalSchema>;
	required?: string[];
	items?: CanonicalSchema;
}

/** A problem found while normalizing one side; `path` is a JSON path like `$.roles[].code`. */
export interface NormalizeProblem {
	path: string;
	message: string;
}

type JsonObject = Record<string, unknown>;

const SCALAR_TYPES = new Set(['string', 'integer', 'number', 'boolean']);
const CHECKED_FORMATS = new Set(['uuid', 'date-time', 'date', 'email']);
const STRUCTURAL_KEYS = new Set([
	'type',
	'format',
	'enum',
	'nullable',
	'properties',
	'required',
	'items',
	'allOf',
	'$ref',
	'additionalProperties',
	'$defs',
	'definitions'
]);
const IGNORED_KEYS = new Set([
	'$schema',
	'$id',
	'id',
	'title',
	'description',
	'example',
	'examples',
	'default',
	'deprecated',
	'readOnly',
	'writeOnly',
	'externalDocs',
	'xml',
	'pattern',
	'minimum',
	'maximum',
	'exclusiveMinimum',
	'exclusiveMaximum',
	'multipleOf',
	'minLength',
	'maxLength',
	'minItems',
	'maxItems',
	'uniqueItems',
	'minProperties',
	'maxProperties'
]);

export const UNSUPPORTED = 'pola belum didukung';

function isObject(value: unknown): value is JsonObject {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}

class UnsupportedError extends Error {
	constructor(
		readonly path: string,
		detail: string
	) {
		super(`${UNSUPPORTED}: ${detail}`);
	}
}

function resolvePointer(root: unknown, ref: string): unknown {
	if (ref === '#') return root;
	if (!ref.startsWith('#/')) return undefined;
	let node: unknown = root;
	for (const raw of ref.slice(2).split('/')) {
		const key = decodeURIComponent(raw).replaceAll('~1', '/').replaceAll('~0', '~');
		if (!isObject(node) || !(key in node)) return undefined;
		node = node[key];
	}
	return node;
}

interface Context {
	root: unknown;
	/** `$ref`s being resolved on the current branch, to stop on recursive schemas. */
	stack: string[];
}

function deref(node: unknown, ctx: Context, path: string): { node: unknown; ctx: Context } {
	let current = node;
	let stack = ctx.stack;
	while (isObject(current) && typeof current.$ref === 'string') {
		if (current.nullable === true) {
			throw new UnsupportedError(path, 'nullable di samping $ref, pakai allOf');
		}
		const ref = current.$ref;
		if (stack.includes(ref)) throw new UnsupportedError(path, `referensi rekursif ${ref}`);
		const target = resolvePointer(ctx.root, ref);
		if (target === undefined) throw new UnsupportedError(path, `$ref ${ref} tidak bisa di-resolve`);
		stack = [...stack, ref];
		current = target;
	}
	return { node: current, ctx: { root: ctx.root, stack } };
}

function checkKeys(node: JsonObject, path: string): void {
	for (const key of Object.keys(node)) {
		if (STRUCTURAL_KEYS.has(key) || IGNORED_KEYS.has(key) || key.startsWith('x-')) continue;
		throw new UnsupportedError(path, key);
	}
	const additional = node.additionalProperties;
	if (
		additional !== undefined &&
		typeof additional !== 'boolean' &&
		!(isObject(additional) && Object.keys(additional).length === 0)
	) {
		throw new UnsupportedError(path, 'additionalProperties bertipe');
	}
	if (Array.isArray(node.type)) throw new UnsupportedError(path, 'type berupa array');
	if (node.type === 'null') throw new UnsupportedError(path, 'type null');
}

/** Flattens `allOf` (recursively, through `$ref`) into one object schema. */
function mergeAllOf(node: JsonObject, ctx: Context, path: string): CanonicalSchema {
	const members: unknown[] | undefined = Array.isArray(node.allOf) ? node.allOf : undefined;
	if (members === undefined || members.length === 0) {
		throw new UnsupportedError(path, 'allOf kosong');
	}
	const properties: Record<string, CanonicalSchema> = {};
	const required = new Set<string>();
	const own = { ...node };
	delete own.allOf;
	const parts =
		own.properties !== undefined || own.required !== undefined ? [...members, own] : members;
	for (const member of parts) {
		const { node: raw } = deref(member, ctx, path);
		if (
			isObject(raw) &&
			raw.properties === undefined &&
			raw.allOf === undefined &&
			(raw.type === undefined || raw.type === 'object') &&
			Array.isArray(raw.required) &&
			Object.keys(raw).every(
				(k) => k === 'required' || k === 'type' || IGNORED_KEYS.has(k) || k.startsWith('x-')
			)
		) {
			// A member that only adds `required` names.
			for (const name of raw.required) if (typeof name === 'string') required.add(name);
			continue;
		}
		const part = normalizeNode(member, ctx, path);
		if (part.kind !== 'object') {
			throw new UnsupportedError(path, `allOf dengan anggota bertipe ${part.kind}`);
		}
		for (const [name, schema] of Object.entries(part.properties ?? {})) {
			const existing = properties[name];
			if (existing === undefined || existing.kind === 'unknown') {
				properties[name] = schema;
			} else if (schema.kind !== 'unknown' && JSON.stringify(existing) !== JSON.stringify(schema)) {
				throw new UnsupportedError(`${path}.${name}`, 'allOf dengan properti yang bentrok');
			}
		}
		for (const name of part.required ?? []) required.add(name);
	}
	return {
		kind: 'object',
		nullable: node.nullable === true,
		properties,
		required: [...required].sort()
	};
}

function normalizeNode(input: unknown, outer: Context, path: string): CanonicalSchema {
	if (input === true) return { kind: 'unknown', nullable: false };
	const { node, ctx } = deref(input, outer, path);
	if (node === true) return { kind: 'unknown', nullable: false };
	if (!isObject(node)) throw new UnsupportedError(path, 'schema bukan objek');
	checkKeys(node, path);

	if (node.allOf !== undefined) return mergeAllOf(node, ctx, path);

	const nullable = node.nullable === true;
	const type = node.type;

	if (type === undefined) {
		if (node.properties !== undefined) return normalizeObject(node, ctx, path, nullable);
		if (node.items !== undefined || node.enum !== undefined || node.format !== undefined) {
			throw new UnsupportedError(path, 'schema tanpa type');
		}
		return { kind: 'unknown', nullable };
	}

	if (type === 'object') return normalizeObject(node, ctx, path, nullable);

	if (type === 'array') {
		if (node.items === undefined) throw new UnsupportedError(path, 'array tanpa items');
		return { kind: 'array', nullable, items: normalizeNode(node.items, ctx, `${path}[]`) };
	}

	if (typeof type !== 'string' || !SCALAR_TYPES.has(type)) {
		throw new UnsupportedError(path, `type ${JSON.stringify(type)}`);
	}
	const result: CanonicalSchema = { kind: type as CanonicalKind, nullable };
	if (typeof node.format === 'string' && CHECKED_FORMATS.has(node.format)) {
		result.format = node.format;
	}
	if (node.enum !== undefined) {
		if (!Array.isArray(node.enum)) throw new UnsupportedError(path, 'enum bukan array');
		result.enum = [
			...new Set(node.enum.filter((value) => value !== null).map((value) => JSON.stringify(value)))
		].sort();
	}
	return result;
}

function normalizeObject(
	node: JsonObject,
	ctx: Context,
	path: string,
	nullable: boolean
): CanonicalSchema {
	const props = node.properties;
	if (props === undefined) return { kind: 'free-object', nullable };
	if (!isObject(props)) throw new UnsupportedError(path, 'properties bukan objek');
	const properties: Record<string, CanonicalSchema> = {};
	for (const [name, schema] of Object.entries(props)) {
		properties[name] = normalizeNode(schema, ctx, `${path}.${name}`);
	}
	const required = Array.isArray(node.required)
		? node.required.filter((name): name is string => typeof name === 'string')
		: [];
	return { kind: 'object', nullable, properties, required: [...new Set(required)].sort() };
}

/**
 * Normalizes `schema` (resolving `$ref`s against `root`). Throws nothing: an
 * unsupported pattern becomes a problem and the result is `undefined`.
 */
export function normalize(
	schema: unknown,
	root: unknown
):
	| { schema: CanonicalSchema; problem?: undefined }
	| { schema?: undefined; problem: NormalizeProblem } {
	try {
		return { schema: normalizeNode(schema, { root, stack: [] }, '$') };
	} catch (error) {
		if (error instanceof UnsupportedError)
			return { problem: { path: error.path, message: error.message } };
		throw error;
	}
}
