import { pool } from "../../configs/db";
import { User } from "./user.model";

export async function findUserById(id: string): Promise<User | null> {
  const result = await pool.query(
    `
    SELECT id, email, password, role, created_at
    FROM users
    WHERE id = $1
    LIMIT 1
    `,
    [id],
  );

  return result.rows[0] ?? null;
}

export async function findUserByEmail(email: string): Promise<User | null> {
  const result = await pool.query(
    `
    SELECT id, email, password, role, created_at
    FROM users
    WHERE email = $1
    LIMIT 1
    `,
    [email],
  );

  return result.rows[0] ?? null;
}

export async function createUser(data: {
  email: string;
  password: string;
  role: "USER" | "ADMIN";
}): Promise<User> {
  const result = await pool.query(
    `
    INSERT INTO users (email, password, role)
    VALUES ($1, $2, $3)
    RETURNING id, email, password, role, created_at
    `,
    [data.email, data.password, data.role],
  );

  return result.rows[0];
}
