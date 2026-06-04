import { Request, Response, NextFunction } from "express";
import { ForbiddenError } from "../errors";

export function authorizeMiddleware(allowedRoles: string[]) {
  return (req: Request, _res: Response, next: NextFunction): void => {
    const userRole = req.user?.role;

    if (!userRole) {
      throw new ForbiddenError("Access denied: no role found");
    }

    if (!allowedRoles.includes(userRole)) {
      throw new ForbiddenError("Access denied: insufficient permissions");
    }

    next();
  };
}
