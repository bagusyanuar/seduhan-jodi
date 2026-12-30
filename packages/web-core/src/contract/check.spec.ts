import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { describe, expect, test } from 'vitest';
import { z } from 'zod';
import { checkContracts, formatContractIssue, type ContractIssue } from './check';
import { defineDto } from './registry';

const bundledRoot = 'src/contract/__fixtures__';

function check(exports: Record<string, unknown>): ContractIssue[] {
	return checkContracts({ modules: { './sample.dto.ts': exports }, bundledRoot });
}

function messages(exports: Record<string, unknown>): string[] {
	return check(exports).map(formatContractIssue);
}

const tag = () =>
	z.object({
		code: z.string().nullable().optional(),
		label: z.string()
	});

const item = () => ({
	id: z.uuid(),
	name: z.string(),
	count: z.number().int(),
	note: z.string().nullable().optional(),
	status: z.enum(['active', 'inactive']),
	tags: z.array(tag())
});

describe('checkContracts', () => {
	test('matching object passes', () => {
		expect(check({ itemDto: defineDto('sample#Item', z.object(item())) })).toEqual([]);
	});

	test('ignores exports that are not registered DTOs', () => {
		expect(
			check({
				helper: z.object({ a: z.string() }),
				value: 42,
				itemDto: defineDto('sample#Item', z.object(item()))
			})
		).toEqual([]);
	});

	test('field missing in DTO', () => {
		const { note: _note, ...rest } = item();
		expect(messages({ itemDto: defineDto('sample#Item', z.object(rest)) })).toEqual([
			'itemDto -> sample#Item: $.note: ada di spec, tidak ada di DTO'
		]);
	});

	test('extra field in DTO', () => {
		expect(
			messages({ itemDto: defineDto('sample#Item', z.object({ ...item(), extra: z.string() })) })
		).toEqual(['itemDto -> sample#Item: $.extra: ada di DTO, tidak ada di spec']);
	});

	test('renamed field reports both names', () => {
		const { name: _name, ...rest } = item();
		expect(
			messages({ itemDto: defineDto('sample#Item', z.object({ ...rest, full_name: z.string() })) })
		).toEqual([
			'itemDto -> sample#Item: $.full_name: ada di DTO, tidak ada di spec',
			'itemDto -> sample#Item: $.name: ada di spec, tidak ada di DTO'
		]);
	});

	test('type change', () => {
		expect(
			messages({
				itemDto: defineDto('sample#Item', z.object({ ...item(), name: z.number().int() }))
			})
		).toEqual(['itemDto -> sample#Item: $.name: tipe beda: spec string, DTO integer']);
	});

	test('z.number() is not integer', () => {
		expect(
			messages({ itemDto: defineDto('sample#Item', z.object({ ...item(), count: z.number() })) })
		).toEqual(['itemDto -> sample#Item: $.count: tipe beda: spec integer, DTO number']);
	});

	test('required differs in both directions', () => {
		expect(
			messages({
				itemDto: defineDto(
					'sample#Item',
					z.object({ ...item(), name: z.string().optional(), note: z.string().nullable() })
				)
			})
		).toEqual([
			'itemDto -> sample#Item: $.name: wajib di spec, opsional di DTO',
			'itemDto -> sample#Item: $.note: opsional di spec, wajib di DTO'
		]);
	});

	test('nullable differs', () => {
		expect(
			messages({
				itemDto: defineDto(
					'sample#Item',
					z.object({ ...item(), note: z.string().optional(), name: z.string().nullable() })
				)
			})
		).toEqual([
			'itemDto -> sample#Item: $.name: tidak nullable di spec, nullable di DTO',
			'itemDto -> sample#Item: $.note: nullable di spec, tidak nullable di DTO'
		]);
	});

	test('enum set differs', () => {
		expect(
			messages({
				itemDto: defineDto('sample#Item', z.object({ ...item(), status: z.enum(['active']) }))
			})
		).toEqual([
			'itemDto -> sample#Item: $.status: enum beda: spec ["active", "inactive"], DTO ["active"]'
		]);
	});

	test('z.literal matches a single-value enum', () => {
		expect(check({ flagDto: defineDto('sample#Flag', z.literal(true)) })).toEqual([]);
		expect(messages({ flagDto: defineDto('sample#Flag', z.literal(false)) })).toEqual([
			'flagDto -> sample#Flag: $: enum beda: spec [true], DTO [false]'
		]);
	});

	test('format uuid is checked, int64 is ignored', () => {
		expect(
			messages({ itemDto: defineDto('sample#Item', z.object({ ...item(), id: z.string() })) })
		).toEqual(['itemDto -> sample#Item: $.id: format beda: spec uuid, DTO tanpa format']);
	});

	test('allOf of two objects merges', () => {
		const loginResult = z.object({ access_token: z.string(), user: tag() });
		expect(check({ loginResultDto: defineDto('sample#LoginResult', loginResult) })).toEqual([]);
		expect(
			messages({ loginResultDto: defineDto('sample#LoginResult', z.object({ user: tag() })) })
		).toEqual([
			'loginResultDto -> sample#LoginResult: $.access_token: ada di spec, tidak ada di DTO'
		]);
	});

	test('nested $ref through array items resolves', () => {
		const tags = z.array(z.object({ code: z.string().optional(), label: z.string() }));
		expect(messages({ itemDto: defineDto('sample#Item', z.object({ ...item(), tags })) })).toEqual([
			'itemDto -> sample#Item: $.tags[].code: nullable di spec, tidak nullable di DTO'
		]);
	});

	test('schema without type matches only z.unknown()', () => {
		const problem = (details: z.ZodType) =>
			z.object({ code: z.string(), details: details.optional() });
		expect(check({ problemDto: defineDto('sample#Problem', problem(z.unknown())) })).toEqual([]);
		expect(messages({ problemDto: defineDto('sample#Problem', problem(z.string())) })).toEqual([
			'problemDto -> sample#Problem: $.details: tipe beda: spec tanpa tipe, DTO string'
		]);
	});

	test('free object matches only z.record(z.string(), z.unknown())', () => {
		expect(
			check({
				reportDto: defineDto(
					'sample#Report',
					z.object({ summary: z.record(z.string(), z.unknown()) })
				)
			})
		).toEqual([]);
		expect(
			messages({ reportDto: defineDto('sample#Report', z.object({ summary: z.object({}) })) })
		).toEqual(['reportDto -> sample#Report: $.summary: tipe beda: spec free-object, DTO object']);
	});

	test('spec oneOf is not supported', () => {
		expect(messages({ choiceDto: defineDto('sample#Choice', z.string()) })).toEqual([
			'choiceDto -> sample#Choice: $: pola belum didukung: oneOf (spec)'
		]);
	});

	test('Zod union is not supported', () => {
		expect(
			messages({
				itemDto: defineDto(
					'sample#Item',
					z.object({ ...item(), name: z.union([z.string(), z.number()]) })
				)
			})
		).toEqual(['itemDto -> sample#Item: $.name: pola belum didukung: anyOf (DTO)']);
	});

	test('typed record is not supported', () => {
		expect(
			messages({
				reportDto: defineDto(
					'sample#Report',
					z.object({ summary: z.record(z.string(), z.string()) })
				)
			})
		).toEqual([
			'reportDto -> sample#Report: $.summary: pola belum didukung: additionalProperties bertipe (DTO)'
		]);
	});

	test('Zod transform becomes an issue instead of throwing', () => {
		const issues = check({
			itemDto: defineDto(
				'sample#Item',
				z.object({ ...item(), count: z.string().transform(Number) })
			)
		});
		expect(issues).toHaveLength(1);
		expect(issues[0]).toMatchObject({ dto: 'itemDto', spec: 'sample#Item', path: '$' });
		expect(issues[0]?.message).toMatch(
			/^pola belum didukung di DTO: Transforms cannot be represented/
		);
	});

	test('unknown spec file is one issue', () => {
		const issues = check({ ghostDto: defineDto('missing#Item', z.object(item())) });
		expect(issues).toHaveLength(1);
		expect(issues[0]).toMatchObject({ dto: 'ghostDto', spec: 'missing#Item', path: '$' });
		expect(issues[0]?.message).toContain("file spec 'missing' tidak ditemukan");
	});

	test('unknown component is one issue', () => {
		expect(messages({ ghostDto: defineDto('sample#Ghost', z.object(item())) })).toEqual([
			"ghostDto -> sample#Ghost: $: komponen 'Ghost' tidak ditemukan di spec 'sample'"
		]);
	});

	test('malformed spec reference is one issue', () => {
		expect(messages({ badDto: defineDto('sample', z.string()) })).toEqual([
			"badDto -> sample: $: referensi spec tidak valid, harus '<file>#<Component>'"
		]);
	});

	test('issue names the DTO, the spec reference, and the field path', () => {
		const { label: _label, ...tagRest } = tag().shape;
		const issues = check({
			itemDto: defineDto('sample#Item', z.object({ ...item(), tags: z.array(z.object(tagRest)) }))
		});
		expect(issues).toEqual([
			{
				dto: 'itemDto',
				spec: 'sample#Item',
				path: '$.tags[].label',
				message: 'ada di spec, tidak ada di DTO'
			}
		]);
		expect(formatContractIssue(issues[0]!)).toBe(
			'itemDto -> sample#Item: $.tags[].label: ada di spec, tidak ada di DTO'
		);
	});

	test('allOf required-only member with unsupported keys is rejected', () => {
		expect(
			messages({
				tokenDto: defineDto('sample#AllOfRequiredWithExtra', z.object({ access_token: z.string() }))
			})
		).toEqual(['tokenDto -> sample#AllOfRequiredWithExtra: $: pola belum didukung: oneOf (spec)']);
	});

	test('nullable beside $ref in spec is rejected as unsupported', () => {
		expect(
			messages({
				nullableRefDto: defineDto(
					'sample#NullableRef',
					z.object({ status: z.enum(['active', 'inactive']).nullable() })
				)
			})
		).toEqual([
			'nullableRefDto -> sample#NullableRef: $.status: pola belum didukung: nullable di samping $ref, pakai allOf (spec)'
		]);
	});

	test('Zod .default(), .prefault(), and .catch() are rejected', () => {
		expect(
			messages({
				itemDto: defineDto(
					'sample#Item',
					z.object({
						...item(),
						name: z.string().default('kopi'),
						status: z.enum(['active', 'inactive']).prefault('active'),
						count: z.number().int().catch(0)
					})
				)
			})
		).toEqual([
			'itemDto -> sample#Item: $.count: pola belum didukung: .catch() tidak diperbolehkan (DTO)',
			'itemDto -> sample#Item: $.name: pola belum didukung: .default() tidak diperbolehkan (DTO)',
			'itemDto -> sample#Item: $.status: pola belum didukung: .prefault() tidak diperbolehkan (DTO)'
		]);
	});

	test('Zod .default() and .catch() inside intersection (.and()) are rejected', () => {
		const { name: _name, count: _count, ...base } = item();
		expect(
			messages({
				itemDto: defineDto(
					'sample#Item',
					z.object(base).and(
						z.object({
							name: z.string().default('kopi'),
							count: z.number().int().catch(0)
						})
					)
				)
			})
		).toEqual([
			'itemDto -> sample#Item: $.count: pola belum didukung: .catch() tidak diperbolehkan (DTO)',
			'itemDto -> sample#Item: $.name: pola belum didukung: .default() tidak diperbolehkan (DTO)'
		]);
	});

	test('corrupt spec bundle reports invalid file instead of missing', () => {
		const dir = mkdtempSync(path.join(os.tmpdir(), 'web-core-corrupt-'));
		try {
			writeFileSync(path.join(dir, 'corrupt.json'), '{ invalid json\n');
			const issues = checkContracts({
				modules: { './sample.dto.ts': { corruptDto: defineDto('corrupt#Item', z.object(item())) } },
				bundledRoot: dir
			});
			expect(issues).toHaveLength(1);
			expect(issues[0]?.message).toMatch(/^file spec 'corrupt' tidak valid/);
		} finally {
			rmSync(dir, { recursive: true, force: true });
		}
	});

	test('empty modules reports an issue instead of passing silently', () => {
		expect(messages({})).toEqual(['(none) -> -: $: tidak ada DTO terdaftar di modules']);
	});
});
