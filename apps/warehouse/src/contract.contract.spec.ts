import { checkContracts } from '@seduhan/web-core/contract';
import { expect, test } from 'vitest';

const modules = import.meta.glob('./**/*.dto.ts', { eager: true });

test('DTO cocok dengan api-spec', () => {
	expect(checkContracts({ modules, bundledRoot: '../../api-spec/.bundled' })).toEqual([]);
});
