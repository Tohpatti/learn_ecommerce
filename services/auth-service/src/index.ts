import dotenv from "dotenv";
dotenv.config();

import app from "./app";
import { initDb } from "./configs/db";
import { logger } from "./configs/logger";
const PORT = process.env.PORT || 3000;

async function bootstrap() {
  await initDb();
  logger.info("Database initialized");

  app.listen(PORT, () => {
    logger.info({ port: PORT }, "Auth service started");
  });
}

bootstrap().catch((err) => {
  logger.fatal({ err }, "Failed to start auth service");
  process.exit(1);
});
