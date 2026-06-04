import { Request, Response, NextFunction } from "express";
import { ForbiddenError } from "../errors";

const INTERNAL_API_KEY = process.env.INTERNAL_API_KEY;

export async function internalKeyMiddleware(
  req: Request,
  res: Response,
  next: NextFunction,
): Promise<void> {
  const key = req.headers["x-internal-key"];

  if (!INTERNAL_API_KEY) {
    res.status(500).json({ message: "Internal API key not configured" });
    return;
  }

  if (!key || key !== INTERNAL_API_KEY) {
    throw new ForbiddenError("Forbidden: invalid internal API key");
  }

  next();
}
