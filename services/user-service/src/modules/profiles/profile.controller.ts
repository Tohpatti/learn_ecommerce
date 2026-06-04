import { Context } from "hono";
import { getMyProfileService, updateMyProfileService } from "./profile.service";
import type { UpdateProfileRequestDto } from "./profile.dto";

export async function getMyProfileController(c: Context): Promise<Response> {
  const user = c.get("user");

  const profile = await getMyProfileService(user.userId);

  return c.json(profile);
}

export async function updateMyProfileController(c: Context): Promise<Response> {
  const user = c.get("user");
  const body = await c.req.json<UpdateProfileRequestDto>();

  const profile = await updateMyProfileService(user.userId, body);

  return c.json(profile);
}
