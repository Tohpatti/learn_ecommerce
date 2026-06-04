import { Context, Next } from "hono";
import { AUTH_SERVICE_URL, INTERNAL_API_KEY } from "../configs/auth";
import { UnauthorizedError } from "../errors";

export interface AuthUser {
  userId: string;
  email: string;
  role: string;
}

export async function authMiddleware(c: Context, next: Next): Promise<void> {
  const authHeader = c.req.header("Authorization");
  if (!authHeader || !authHeader.startsWith("Bearer ")) {
    throw new UnauthorizedError("Missing or invalid Authorization header");
  }

  const token = authHeader.split(" ")[1];

  let user: AuthUser;
  try {
    const response = await fetch(`${AUTH_SERVICE_URL}/auth/internal/verify`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "x-internal-key": INTERNAL_API_KEY!,
      },
      body: JSON.stringify({ token }),
    });

    if (!response.ok) {
      throw new UnauthorizedError("Invalid or expired token");
    }

    user = (await response.json()) as AuthUser;
  } catch (error) {
    if (error instanceof UnauthorizedError) throw error;
    throw new UnauthorizedError("Failed to verify token");
  }

  c.set("user", user);

  await next();
}
