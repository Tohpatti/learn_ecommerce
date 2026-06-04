import dotenv from "dotenv";
dotenv.config();

import { serve } from "@hono/node-server";
import app from "./app";
import { pool } from "./configs/db";

const PORT = Number(process.env.PORT) || 3001;

async function bootstrap() {
  await pool.query("SELECT 1");
  console.log("Database connected");

  serve({
    fetch: app.fetch,
    port: PORT,
  });

  console.log(`User Service running on port ${PORT}`);
}

bootstrap().catch((err) => {
  console.error("Failed to start:", err);
  process.exit(1);
});
