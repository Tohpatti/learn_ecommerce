import { Request, Response, NextFunction } from "express";
import { AppError } from "../errors/AppError";
import { logger } from "../configs/logger";

export function errorHandler(
  err: unknown,
  req: Request,
  res: Response,
  next: NextFunction,
) {
  if (err instanceof AppError) {
    logger.warn(
      {
        err: { message: err.message, statusCode: err.statusCode },
        path: req.path,
        method: req.method,
      },
      "Request error",
    );

    return res.status(err.statusCode).json({
      success: false,
      message: err.message,
    });
  }

  logger.error(
    {
      err,
      path: req.path,
      method: req.method,
    },
    "Unexpected error",
  );

  return res.status(500).json({
    success: false,
    message: "Internal server error",
  });
}
