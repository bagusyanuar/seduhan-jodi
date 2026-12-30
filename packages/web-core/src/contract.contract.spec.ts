import { expect, test } from 'vitest';
import { checkContracts } from './contract/node';

const modules = import.meta.glob('./**/*.dto.ts', { eager: true });
test('DTO cocok dengan api-spec', () => {
	expect(checkContracts({ modules, bundledRoot: '../../api-spec/.bundled' })).toEqual([]);
});
