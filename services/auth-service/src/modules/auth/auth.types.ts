export interface JwtPayload {
  userId: string;
  email: string;
  role: string;
  exp?: number;
}

export interface AuthUser {
  userId: string;
  email: string;
  role: string;
}
