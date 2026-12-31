import type { Result } from '../result';
import type { SessionProfile } from './me.mapper';

export interface AuthRepository {
	getMe(): Promise<Result<SessionProfile>>;
	logout(): Promise<Result<void>>;
}
