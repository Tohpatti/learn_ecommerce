/**
 * @type {import('node-pg-migrate').ColumnDefinitions | undefined}
 */
export const shorthands = undefined;

/**
 * @param pgm {import('node-pg-migrate').MigrationBuilder}
 * @param run {() => void | undefined}
 * @returns {Promise<void> | void}
 */
export const up = (pgm) => {
  pgm.createTable("profiles", {
    id: {
      type: "uuid",
      primaryKey: true,
      default: pgm.func("gen_random_uuid()"),
    },
    user_id: {
      type: "uuid",
      unique: true,
      notNull: true,
    },
    name: {
      type: "text",
    },
    bio: {
      type: "text",
    },
    avatar_url: {
      type: "text",
    },
    phone: {
      type: "text",
    },
    created_at: {
      type: "timestamp",
      default: pgm.func("now()"),
    },
    updated_at: {
      type: "timestamp",
      default: pgm.func("now()"),
    },
  });
};

/**
 * @param pgm {import('node-pg-migrate').MigrationBuilder}
 * @param run {() => void | undefined}
 * @returns {Promise<void> | void}
 */
export const down = (pgm) => {
  pgm.dropTable("profiles");
};
