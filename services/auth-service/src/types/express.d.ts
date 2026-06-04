import { JwtPayload } from "../modules/auth/auth.types";

declare global {
  namespace Express {
    interface Request {
      user?: AuthUser;
      token?: string;
      tokenPayload?: JwtPayload;
    }
  }
}
