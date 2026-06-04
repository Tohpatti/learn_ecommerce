import { pool } from "../../configs/db";
import { Profile } from "./profile.model";

export async function findProfileByUserId(
  userId: string,
): Promise<Profile | null> {
  const result = await pool.query(
    `SELECT * FROM profiles WHERE user_id = $1 LIMIT 1`,
    [userId],
  );
  return result.rows[0] ?? null;
}

export async function upsertProfile(
  userId: string,
  data: {
    name?: string;
    bio?: string;
    avatar_url?: string;
    phone?: string;
  } = {},
): Promise<Profile> {
  const result = await pool.query(
    `
    INSERT INTO profiles (user_id, name, bio, avatar_url, phone)
    VALUES ($1, $2, $3, $4, $5)
    ON CONFLICT (user_id) DO UPDATE SET
      name       = COALESCE(EXCLUDED.name, profiles.name),
      bio        = COALESCE(EXCLUDED.bio, profiles.bio),
      avatar_url = COALESCE(EXCLUDED.avatar_url, profiles.avatar_url),
      phone      = COALESCE(EXCLUDED.phone, profiles.phone),
      updated_at = NOW()
    RETURNING *
    `,
    [
      userId,
      data.name ?? null,
      data.bio ?? null,
      data.avatar_url ?? null,
      data.phone ?? null,
    ],
  );
  return result.rows[0];
}
