import { readFileSync } from 'node:fs';
import path from 'node:path';
import { z } from 'zod';
import { normalize, UNSUPPORTED, type CanonicalSchema } from './normalize';
import { contractRegistry } from './registry';

export interface ContractIssue {
	/** Export name of the DTO schema. */
	dto: string;
	/** Spec reference the DTO declares, `'<file>#<Component>'`. */
	spec: string;
	/** JSON path of the field, `$` for the component itself. */
	path: string;
	message: string;
}

export interface CheckContractsOptions {
	/** Module namespaces, usually `import.meta.glob('./**\/*.dto.ts', { eager: true })`. */
	modules: Record<string, unknown>;
	/** Folder of the bundled spec (`api-spec/.bundled`), relative to the working directory. */
	bundledRoot: string;
}

const SPEC_REF = /^([^#]+)#([^#/]+)$/;

/** Formats an issue as `<dto> -> <spec>: <path>: <message>`. */
export function formatContractIssue(issue: ContractIssue): string {
	return `${issue.dto} -> ${issue.spec}: ${issue.path}: ${issue.message}`;
}

function describe(schema: CanonicalSchema): string {
	return schema.kind === 'unknown' ? 'tanpa tipe' : schema.kind;
}

function compare(
	spec: CanonicalSchema,
	dto: CanonicalSchema,
	at: string,
	out: { path: string; message: string }[]
): void {
	if (spec.kind !== dto.kind) {
		out.push({ path: at, message: `tipe beda: spec ${describe(spec)}, DTO ${describe(dto)}` });
		return;
	}
	// `z.unknown()` already accepts null, so nullability of a schema without type is not compared.
	if (spec.kind !== 'unknown' && spec.nullable !== dto.nullable) {
		out.push({
			path: at,
			message: spec.nullable
				? 'nullable di spec, tidak nullable di DTO'
				: 'tidak nullable di spec, nullable di DTO'
		});
	}
	if ((spec.format ?? '') !== (dto.format ?? '')) {
		out.push({
			path: at,
			message: `format beda: spec ${spec.format ?? 'tanpa format'}, DTO ${dto.format ?? 'tanpa format'}`
		});
	}
	const specEnum = spec.enum?.join(', ');
	const dtoEnum = dto.enum?.join(', ');
	if (specEnum !== dtoEnum) {
		out.push({
			path: at,
			message: `enum beda: spec ${specEnum === undefined ? 'tanpa enum' : `[${specEnum}]`}, DTO ${dtoEnum === undefined ? 'tanpa enum' : `[${dtoEnum}]`}`
		});
	}
	if (spec.kind === 'array' && spec.items && dto.items) {
		compare(spec.items, dto.items, `${at}[]`, out);
	}
	if (spec.kind === 'object') {
		const specProps = spec.properties ?? {};
		const dtoProps = dto.properties ?? {};
		const specRequired = new Set(spec.required);
		const dtoRequired = new Set(dto.required);
		const names = [...new Set([...Object.keys(specProps), ...Object.keys(dtoProps)])].sort();
		for (const name of names) {
			const field = `${at}.${name}`;
			const specProp = specProps[name];
			const dtoProp = dtoProps[name];
			if (specProp === undefined) {
				out.push({ path: field, message: 'ada di DTO, tidak ada di spec' });
				continue;
			}
			if (dtoProp === undefined) {
				out.push({ path: field, message: 'ada di spec, tidak ada di DTO' });
				continue;
			}
			if (specRequired.has(name) !== dtoRequired.has(name)) {
				out.push({
					path: field,
					message: specRequired.has(name)
						? 'wajib di spec, opsional di DTO'
						: 'opsional di spec, wajib di DTO'
				});
			}
			compare(specProp, dtoProp, field, out);
		}
		for (const name of [...specRequired].filter((n) => !(n in specProps)).sort()) {
			out.push({
				path: `${at}.${name}`,
				message: 'ada di required spec, tidak ada di properties spec'
			});
		}
	}
}

const FORBIDDEN_WRAPPER_TYPES = new Set(['default', 'prefault', 'catch']);

function hasZod(value: unknown): boolean {
	return (
		typeof value === 'object' &&
		value !== null &&
		'_zod' in value &&
		typeof (value as { _zod?: unknown })._zod === 'object'
	);
}

function findForbiddenWrappers(
	schema: unknown,
	at: string,
	out: { path: string; message: string }[],
	seen = new Set<unknown>()
): void {
	if (typeof schema !== 'object' || schema === null || seen.has(schema)) return;
	seen.add(schema);
	const def = (schema as { _zod?: { def?: Record<string, unknown> } })._zod?.def;
	if (!def) return;
	const type = def.type;
	if (typeof type === 'string' && FORBIDDEN_WRAPPER_TYPES.has(type)) {
		out.push({ path: at, message: `${UNSUPPORTED}: .${type}() tidak diperbolehkan (DTO)` });
	}
	if (def.element !== undefined) findForbiddenWrappers(def.element, `${at}[]`, out, seen);
	if (def.rest !== undefined) findForbiddenWrappers(def.rest, `${at}[]`, out, seen);
	if (typeof def.getter === 'function') {
		findForbiddenWrappers((def.getter as () => unknown)(), at, out, seen);
	}
	if (typeof def.shape === 'object' && def.shape !== null) {
		for (const [key, child] of Object.entries(def.shape as Record<string, unknown>).sort(
			([a], [b]) => a.localeCompare(b)
		)) {
			findForbiddenWrappers(child, `${at}.${key}`, out, seen);
		}
	}
	for (const [key, val] of Object.entries(def)) {
		if (key === 'element' || key === 'rest' || key === 'getter' || key === 'shape') continue;
		if (hasZod(val)) {
			findForbiddenWrappers(val, at, out, seen);
		} else if (Array.isArray(val)) {
			for (const entry of val) {
				if (hasZod(entry)) findForbiddenWrappers(entry, at, out, seen);
			}
		}
	}
}

/**
 * Compares every DTO registered with `defineDto` among the exports of `modules`
 * with the spec component it names (web-foundation.md section 8.4).
 * Returns an empty array when all match.
 */
export function checkContracts(options: CheckContractsOptions): ContractIssue[] {
	const issues: ContractIssue[] = [];
	type BundleLoadResult =
		| { ok: true; data: unknown }
		| { ok: false; reason: 'missing' }
		| { ok: false; reason: 'invalid'; detail: string };
	const bundles = new Map<string, BundleLoadResult>();
	const seen = new Set<unknown>();

	const loadBundle = (file: string): BundleLoadResult => {
		if (!bundles.has(file)) {
			const location = path.resolve(process.cwd(), options.bundledRoot, `${file}.json`);
			let result: BundleLoadResult;
			try {
				const raw = readFileSync(location, 'utf8');
				result = { ok: true, data: JSON.parse(raw) };
			} catch (error) {
				if ((error as NodeJS.ErrnoException).code === 'ENOENT') {
					result = { ok: false, reason: 'missing' };
				} else {
					result = {
						ok: false,
						reason: 'invalid',
						detail: error instanceof Error ? error.message : String(error)
					};
				}
			}
			bundles.set(file, result);
		}
		return bundles.get(file)!;
	};

	const entries = Object.entries(options.modules).sort(([a], [b]) => a.localeCompare(b));
	for (const [, namespace] of entries) {
		if (typeof namespace !== 'object' || namespace === null) continue;
		for (const [dto, value] of Object.entries(namespace).sort(([a], [b]) => a.localeCompare(b))) {
			if (!(value instanceof z.ZodType) || seen.has(value)) continue;
			const meta = contractRegistry.get(value);
			if (meta === undefined) continue;
			seen.add(value);
			const spec = meta.spec;
			const push = (at: string, message: string) => issues.push({ dto, spec, path: at, message });

			const match = SPEC_REF.exec(spec);
			if (!match) {
				push('$', `referensi spec tidak valid, harus '<file>#<Component>'`);
				continue;
			}
			const [, file = '', component = ''] = match;
			const bundleResult = loadBundle(file);
			if (!bundleResult.ok) {
				push(
					'$',
					bundleResult.reason === 'missing'
						? `file spec '${file}' tidak ditemukan di ${options.bundledRoot} (jalankan pnpm spec:bundle)`
						: `file spec '${file}' tidak valid di ${options.bundledRoot}: ${bundleResult.detail}`
				);
				continue;
			}
			const bundle = bundleResult.data;
			const specSchema = (bundle as { components?: { schemas?: Record<string, unknown> } })
				.components?.schemas?.[component];
			if (specSchema === undefined) {
				push('$', `komponen '${component}' tidak ditemukan di spec '${file}'`);
				continue;
			}

			let dtoJson: unknown;
			try {
				dtoJson = z.toJSONSchema(value, {
					target: 'openapi-3.0',
					io: 'output',
					unrepresentable: 'throw'
				});
			} catch (error) {
				push(
					'$',
					`${UNSUPPORTED} di DTO: ${error instanceof Error ? error.message : String(error)}`
				);
				continue;
			}

			const wrapperIssues: { path: string; message: string }[] = [];
			findForbiddenWrappers(value, '$', wrapperIssues);
			for (const issue of wrapperIssues) push(issue.path, issue.message);

			const specSide = normalize(specSchema, bundle);
			const dtoSide = normalize(dtoJson, dtoJson);
			if (specSide.problem) push(specSide.problem.path, `${specSide.problem.message} (spec)`);
			if (dtoSide.problem) push(dtoSide.problem.path, `${dtoSide.problem.message} (DTO)`);
			if (!specSide.schema || !dtoSide.schema) continue;

			const found: { path: string; message: string }[] = [];
			compare(specSide.schema, dtoSide.schema, '$', found);
			for (const issue of found) push(issue.path, issue.message);
		}
	}
	if (seen.size === 0) {
		issues.push({
			dto: '(none)',
			spec: '-',
			path: '$',
			message: 'tidak ada DTO terdaftar di modules'
		});
	}
	return issues;
}
