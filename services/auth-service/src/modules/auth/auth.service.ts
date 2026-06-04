import bcrypt from "bcrypt";
import {
  findUserById,
  findUserByEmail,
  createUser,
} from "../users/user.repository";
import { signToken, signRefreshToken, verifyToken } from "../../configs/jwt";
import { logger } from "../../configs/logger";
import { redis } from "../../configs/redis";
import { JwtPayload } from "./auth.types";
import type {
  RegisterRequestDto,
  RegisterResponseDto,
  MeResponseDto,
  LoginResponseDto,
  RefreshRequestDto,
  RefreshResponseDto,
  VerifyTokenRequestDto,
  VerifyTokenResponseDto,
} from "./auth.dto";
import { isValidEmail } from "../../utils/validators/email";
import {
  ValidationError,
  ConflictError,
  UnauthorizedError,
} from "../../errors";

const BCRYPT_ROUNDS = parseInt(process.env.BCRYPT_ROUNDS || "10", 10);
const REDIS_USER_TTL = 3600; // 1 hour

async function generateTokenAndCache(user: {
  id: string;
  email: string;
  role: string;
}): Promise<{ accessToken: string; refreshToken: string }> {
  const payload: JwtPayload = {
    userId: user.id,
    email: user.email,
    role: user.role,
  };

  const accessToken = signToken(payload);
  const refreshToken = signRefreshToken(payload);

  await redis.set(
    `user:${user.id}`,
    JSON.stringify(user),
    "EX",
    REDIS_USER_TTL,
  );

  const decoded = verifyToken(refreshToken);
  const ttl = decoded.exp! - Math.floor(Date.now() / 1000);
  await redis.set(`rt:${user.id}`, refreshToken, "EX", ttl);

  return { accessToken, refreshToken };
}

export async function loginService({
  email,
  password,
}: {
  email: string;
  password: string;
}): Promise<LoginResponseDto> {
  logger.info({ email }, "Login attempt");

  const user = await findUserByEmail(email);
  if (!user) {
    logger.warn({ email }, "Login failed — user not found");
    throw new UnauthorizedError("Invalid credentials");
  }

  const isValid = await bcrypt.compare(password, user.password);
  if (!isValid) {
    logger.warn({ email }, "Login failed — invalid password");
    throw new UnauthorizedError("Invalid credentials");
  }

  logger.info({ email }, "Login successful");
  return generateTokenAndCache(user);
}

export async function registerService(
  dto: RegisterRequestDto,
): Promise<RegisterResponseDto> {
  logger.info({ email: dto.email }, "Registration attempt");

  const normalizedEmail = dto.email.toLowerCase().trim();
  if (!isValidEmail(normalizedEmail)) {
    logger.warn(
      { email: dto.email },
      "Registration failed — invalid email format",
    );
    throw new ValidationError("Invalid email format");
  }

  if (dto.password.length < 8) {
    logger.warn(
      { email: dto.email },
      "Registration failed — password too short",
    );
    throw new ValidationError("Password must be at least 8 characters");
  }

  const passwordHash = await bcrypt.hash(dto.password, BCRYPT_ROUNDS);

  try {
    const newUser = await createUser({
      email: normalizedEmail,
      password: passwordHash,
      role: "USER",
    });

    logger.info({ email: dto.email }, "User registered successfully");
    const { accessToken } = await generateTokenAndCache(newUser);

    return { token: accessToken };
  } catch (error: any) {
    if (error.code === "23505") {
      logger.warn(
        { email: dto.email },
        "Registration failed — email already in use",
      );
      throw new ConflictError("Email already in use");
    }

    logger.error(
      { email: dto.email, error: error.message },
      "Registration failed — unexpected error",
    );
    throw error;
  }
}

export async function getMeService(userId: string): Promise<MeResponseDto> {
  const user = await findUserById(userId);
  if (!user) {
    logger.warn({ userId }, "Find user by ID failed — user not found");
    throw new UnauthorizedError("User not found");
  }

  return {
    id: user.id,
    email: user.email,
    role: user.role,
    createdAt: user.created_at,
  };
}

export async function refreshTokenService(
  dto: RefreshRequestDto,
): Promise<RefreshResponseDto> {
  let payload: JwtPayload;
  try {
    payload = verifyToken(dto.refreshToken);
  } catch {
    logger.warn("Refresh token attempt failed — invalid refresh token");
    throw new UnauthorizedError("Invalid refresh token");
  }

  const stored = await redis.get(`rt:${payload.userId}`);
  if (!stored || stored !== dto.refreshToken) {
    logger.warn(
      "Refresh token attempt failed — refresh token expired or already used",
    );
    throw new UnauthorizedError("Refresh token expired or already used");
  }

  const accessToken = signToken({
    userId: payload.userId,
    email: payload.email,
    role: payload.role,
  });

  return { accessToken };
}

export async function logoutService(token: string, payload: JwtPayload) {
  if (!payload.exp) {
    logger.warn("Logout failed — invalid token payload: missing exp claim");
    throw new UnauthorizedError("Invalid token payload: missing exp claim");
  }

  const currentTime = Math.floor(Date.now() / 1000);
  const ttl = payload.exp - currentTime;

  if (ttl > 0) {
    await redis.set(`bl:${token}`, "true", "EX", ttl);
  }

  await redis.del(`rt:${payload.userId}`);
}

export async function verifyTokenService(
  dto: VerifyTokenRequestDto,
): Promise<VerifyTokenResponseDto> {
  let payload: JwtPayload;
  try {
    payload = verifyToken(dto.token);
  } catch {
    logger.warn("Token verification failed — invalid token");
    throw new UnauthorizedError("Invalid token");
  }

  const isBlacklisted = await redis.get(`bl:${dto.token}`);
  if (isBlacklisted) {
    logger.warn("Token verification failed — token has been revoked");
    throw new UnauthorizedError("Token has been revoked");
  }

  return {
    userId: payload.userId,
    email: payload.email,
    role: payload.role,
  };
}
