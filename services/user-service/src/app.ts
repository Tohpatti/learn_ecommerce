import { Hono } from "hono";
import { AppError } from "./errors";
import userRoutes from "./modules/profiles/profile.routes";
import { AuthUser } from "./middlewares/auth.middleware";
import { logger } from "./configs/logger";

type Variables = {
  user: AuthUser;
};

const app = new Hono<{ Variables: Variables }>();

app.onError((err, c) => {
  if (err instanceof AppError) {
    logger.warn(
      {
        err: { message: err.message, statusCode: err.statusCode },
        path: c.req.path,
        method: c.req.method,
      },
      "Request error",
    );

    return c.json({ message: err.message }, err.statusCode as any);
  }

  logger.error({ err, path: c.req.path }, "Unexpected error");
  return c.json({ message: "Internal server error" }, 500);
});

app.get("/health", (c) => {
  return c.json({ status: "ok" });
});

app.route("/users", userRoutes);

export default app;
