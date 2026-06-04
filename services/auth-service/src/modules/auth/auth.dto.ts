export interface RegisterRequestDto {
  email: string;
  password: string;
}

export interface RegisterResponseDto {
  token: string;
}

export interface MeResponseDto {
  id: string;
  email: string;
  role: string;
  createdAt: Date;
}

export interface LoginResponseDto {
  accessToken: string;
  refreshToken: string;
}

export interface RefreshRequestDto {
  refreshToken: string;
}

export interface RefreshResponseDto {
  accessToken: string;
}

export interface VerifyTokenRequestDto {
  token: string;
}
export interface VerifyTokenResponseDto {
  userId: string;
  email: string;
  role: string;
}
