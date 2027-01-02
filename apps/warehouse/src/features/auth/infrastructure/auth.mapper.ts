import type { ChangePasswordRequestDto, LoginRequestDto, LoginResultDto } from './auth.dto';

export function mapLoginInputToDto(identifier: string, password: string): LoginRequestDto {
	return { identifier, password };
}

export function mapLoginResultDtoToToken(dto: LoginResultDto): { accessToken: string } {
	return { accessToken: dto.access_token };
}

export function mapChangePasswordInputToDto(
	currentPassword: string,
	newPassword: string
): ChangePasswordRequestDto {
	return {
		current_password: currentPassword,
		new_password: newPassword
	};
}
