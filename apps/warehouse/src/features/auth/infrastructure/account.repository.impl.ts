import { parseApiResponse, safeApiCall, type ApiClient, type Result } from '@seduhan/web-core';
import { z } from 'zod';
import type { AccountSession } from '../domain/account-session.entity';
import type { AccountRepository } from '../domain/account.repository';
import { mapSessionDtoToEntity, mapUpdateNameToDto } from './account.mapper';
import { sessionDto } from './auth.dto';

export class AccountRepositoryImpl implements AccountRepository {
	readonly #http: () => ApiClient['http'];

	constructor(http: () => ApiClient['http']) {
		this.#http = http;
	}

	updateName(name: string): Promise<Result<void>> {
		return safeApiCall(async () => {
			await this.#http().patch('/auth/profile', mapUpdateNameToDto(name));
		});
	}

	listSessions(): Promise<Result<AccountSession[]>> {
		return safeApiCall(async () => {
			const response = await this.#http().get<unknown>('/auth/sessions');
			return parseApiResponse(z.array(sessionDto), response.data).map(mapSessionDtoToEntity);
		});
	}

	revokeSession(id: string): Promise<Result<void>> {
		return safeApiCall(async () => {
			await this.#http().delete(`/auth/sessions/${id}`);
		});
	}

	logoutAll(): Promise<Result<void>> {
		return safeApiCall(async () => {
			await this.#http().post('/auth/logout-all');
		});
	}
}
