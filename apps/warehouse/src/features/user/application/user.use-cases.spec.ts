import { err, ok, ServerError, type PaginatedResult } from '@seduhan/web-core';
import { describe, expect, it } from 'vitest';
import type { User } from '../domain/user.entity';
import type { UserRepository } from '../domain/user.repository';
import { createUserUseCases } from './user.use-cases';

describe('createUserUseCases', () => {
	it('returns the repository result on success', async () => {
		const payload: PaginatedResult<User> = {
			items: [
				{
					id: '0195a1b2-0000-7000-8000-000000000010',
					name: 'Budi Santoso',
					username: 'budi.santoso',
					email: 'budi.santoso@yuli.example',
					status: 'active',
					mustChangePassword: false,
					lastLoginAt: null,
					roles: []
				}
			],
			meta: { page: 1, perPage: 10, totalData: 1, totalPages: 1 }
		};
		const repo: UserRepository = {
			list: () => Promise.resolve(ok(payload))
		};
		const useCases = createUserUseCases(repo);

		const result = await useCases.listUsers({ page: 1, perPage: 10 });

		expect(result).toEqual(ok(payload));
	});

	it('returns the same AppError on failure', async () => {
		const error = new ServerError({
			code: 'INTERNAL_ERROR',
			message: 'Server sedang bermasalah.',
			status: 500
		});
		const repo: UserRepository = {
			list: () => Promise.resolve(err(error))
		};
		const useCases = createUserUseCases(repo);

		const result = await useCases.listUsers({ page: 1, perPage: 10 });

		expect(result.success).toBe(false);
		if (!result.success) {
			expect(result.error).toBe(error);
		}
	});
});
