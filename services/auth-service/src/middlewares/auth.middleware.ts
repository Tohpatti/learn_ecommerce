import { Request, Response, NextFunction } from "express";
import { verifyToken } from "../configs/jwt";
import { logger } from "../configs/logger";
import { redis } from "../configs/redis";
import { UnauthorizedError, ValidationError } from "../errors";

export async function authMiddleware(
  req: Request,
  res: Response,
  next: NextFunction,
) {
  try {
    const header = req.headers.authorization;
    if (!header) throw new UnauthorizedError("No token");

    const token = header.split(" ")[1];
    if (!token) throw new ValidationError("Invalid token format");

    const isBlacklisted = await redis.get(`bl:${token}`);
    if (isBlacklisted) throw new UnauthorizedError("Token revoked");

    const payload = verifyToken(token);
    if (!payload.userId || !payload.email || !payload.role) {
      throw new UnauthorizedError("Invalid token payload");
    }

    req.user = {
      userId: payload.userId,
      email: payload.email,
      role: payload.role,
    };

    req.tokenPayload = payload;
    req.token = token;

    logger.info({ userId: payload.userId }, "Request authenticated");
    next();
  } catch (err) {
    logger.warn({ err }, "Authentication failed");
    next(err);
  }
}
