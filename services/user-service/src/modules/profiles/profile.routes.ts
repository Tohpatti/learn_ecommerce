import { Hono } from "hono";
import { authMiddleware } from "../../middlewares/auth.middleware";
import {
  getMyProfileController,
  updateMyProfileController,
} from "./profile.controller";
import type { AuthUser } from "../../middlewares/auth.middleware";

type Variables = {
  user: AuthUser;
};

const router = new Hono<{ Variables: Variables }>();

router.get("/me", authMiddleware, getMyProfileController);
router.put("/me", authMiddleware, updateMyProfileController);

export default router;
