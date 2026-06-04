export const AUTH_SERVICE_URL = process.env.AUTH_SERVICE_URL;
export const INTERNAL_API_KEY = process.env.INTERNAL_API_KEY;

if (!AUTH_SERVICE_URL) {
  throw new Error("Missing env: AUTH_SERVICE_URL");
}

if (!INTERNAL_API_KEY) {
  throw new Error("Missing env: INTERNAL_API_KEY");
}
