import {
	mapMeDtoToProfile,
	meDto,
	parseApiResponse,
	safeApiCall,
	type ApiClient,
	type AuthRepository,
	type Result,
	type SessionProfile
} from '@seduhan/web-core';
import type { CredentialRepository } from '../domain/credential.repository';
import { loginResultDto } from './auth.dto';
import {
	mapChangePasswordInputToDto,
	mapLoginInputToDto,
	mapLoginResultDtoToToken
} from './auth.mapper';

/**
 * The real endpoints (`GET /auth/me`, `POST /auth/logout`). It takes the HTTP instance lazily:
 * the instance belongs to the api client, which itself needs the session store, which needs
 * this repository (docs/architecture/web-foundation.md section 7.4).
 */
export class AuthRepositoryImpl implements AuthRepository {
	readonly #http: () => ApiClient['http'];

	constructor(http: () => ApiClient['http']) {
		this.#http = http;
	}

	getMe(): Promise<Result<SessionProfile>> {
		return safeApiCall(async () => {
			const response = await this.#http().get<unknown>('/auth/me');
			return mapMeDtoToProfile(parseApiResponse(meDto, response.data));
		});
	}

	logout(): Promise<Result<void>> {
		return safeApiCall(async () => {
			await this.#http().post('/auth/logout');
		});
	}
}

export class CredentialRepositoryImpl implements CredentialRepository {
	readonly #http: () => ApiClient['http'];

	constructor(http: () => ApiClient['http']) {
		this.#http = http;
	}

	login(identifier: string, password: string): Promise<Result<{ accessToken: string }>> {
		return safeApiCall(async () => {
			const response = await this.#http().post<unknown>(
				'/auth/login',
				mapLoginInputToDto(identifier, password)
			);
			return mapLoginResultDtoToToken(parseApiResponse(loginResultDto, response.data));
		});
	}

	changePassword(currentPassword: string, newPassword: string): Promise<Result<void>> {
		return safeApiCall(async () => {
			await this.#http().put(
				'/auth/password',
				mapChangePasswordInputToDto(currentPassword, newPassword)
			);
		});
	}
}
