import { Router } from "express";
import {
  loginController,
  logoutController,
  registerController,
  getMeController,
  refreshTokenController,
  verifyTokenController,
} from "./auth.controller";
import { authMiddleware } from "../../middlewares/auth.middleware";
import { internalKeyMiddleware } from "../../middlewares/internalKey.middleware";

const router = Router();

router.post("/login", loginController);
router.post("/register", registerController);
router.get("/me", authMiddleware, getMeController);
router.post("/refresh", refreshTokenController);
router.post("/logout", authMiddleware, logoutController);
router.post("/internal/verify", internalKeyMiddleware, verifyTokenController);
router.get("/internal/verify", internalKeyMiddleware, verifyTokenController);

export default router;
