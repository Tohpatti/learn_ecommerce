import { Request, Response } from "express";
import {
  loginService,
  registerService,
  getMeService,
  logoutService,
  refreshTokenService,
  verifyTokenService,
} from "./auth.service";
import type {
  RegisterRequestDto,
  RegisterResponseDto,
  MeResponseDto,
  RefreshRequestDto,
  RefreshResponseDto,
  VerifyTokenRequestDto,
  VerifyTokenResponseDto,
} from "./auth.dto";

export async function loginController(
  req: Request,
  res: Response,
): Promise<void> {
  const { email, password } = req.body;

  const result = await loginService({ email, password });

  res.json(result);
}

export async function registerController(
  req: Request,
  res: Response,
): Promise<void> {
  const dto: RegisterRequestDto = {
    email: req.body.email,
    password: req.body.password,
  };

  const response: RegisterResponseDto = await registerService(dto);

  res.status(201).json(response);
}

export async function getMeController(
  req: Request,
  res: Response,
): Promise<void> {
  const userId = req.user!.userId;

  const userInfo: MeResponseDto = await getMeService(userId);

  res.json(userInfo);
}

export async function refreshTokenController(
  req: Request,
  res: Response,
): Promise<void> {
  const dto: RefreshRequestDto = {
    refreshToken: req.body.refreshToken,
  };

  const result: RefreshResponseDto = await refreshTokenService(dto);

  res.json(result);
}

export async function logoutController(
  req: Request,
  res: Response,
): Promise<void> {
  const token = req.token!;
  const payload = req.tokenPayload!;

  await logoutService(token, payload);

  res.json({ message: "Logged out successfully" });
}

export async function verifyTokenController(
  req: Request,
  res: Response,
): Promise<void> {
  let token: string | undefined;

  const authHeader = req.headers["authorization"];
  if (authHeader && authHeader.startsWith("Bearer ")) {
    token = authHeader.split(" ")[1];
  } else {
    token = req.body?.token;
  }

  if (!token) {
    res.status(400).json({ message: "Token is required" });
    return;
  }

  const dto: VerifyTokenRequestDto = { token };
  const result: VerifyTokenResponseDto = await verifyTokenService(dto);
  res.json(result);
}
