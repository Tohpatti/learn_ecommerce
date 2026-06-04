import bcrypt from "bcrypt";
import { pool } from "../../configs/db";
import { randomUUID } from "crypto";

export async function seedTestUser() {
  const email = "test@example.com";
  const plainPassword = "password123";

  const exists = await pool.query(`SELECT 1 FROM users WHERE email = $1`, [
    email,
  ]);

  if (exists.rowCount) {
    console.log("✅ Test user already exists");
    return;
  }

  const hashed = await bcrypt.hash(plainPassword, 10);

  await pool.query(
    `
    INSERT INTO users (id, email, password, role)
    VALUES ($1, $2, $3, $4)
    `,
    [randomUUID(), email, hashed, "USER"],
  );

  console.log("🧪 Test user seeded:");
  console.log("   email:", email);
  console.log("   password:", plainPassword);
}
