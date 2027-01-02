import { setMockCompanyName } from '$features/auth/infrastructure/auth.repository.mock';
import { apiClient } from '$lib/shared/infrastructure/api';
import { MOCK_FLAGS } from '$lib/shared/infrastructure/di/mock-config';
import type { CompanyRepository } from '../domain/company.repository';
import { CompanyRepositoryImpl } from '../infrastructure/company.repository.impl';
import { CompanyRepositoryMock } from '../infrastructure/company.repository.mock';
import { createCompanyUseCases } from './company.use-cases';

const repository: CompanyRepository = MOCK_FLAGS.company
	? new CompanyRepositoryMock(setMockCompanyName)
	: new CompanyRepositoryImpl(() => apiClient.http);

export const companyUseCases = createCompanyUseCases(repository);
