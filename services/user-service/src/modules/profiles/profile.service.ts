import { findProfileByUserId, upsertProfile } from "./profile.repository";
import { logger } from "../../configs/logger";
import type {
  ProfileResponseDto,
  UpdateProfileRequestDto,
} from "./profile.dto";

function toResponseDto(profile: {
  id: string;
  user_id: string;
  name: string | null;
  bio: string | null;
  avatar_url: string | null;
  phone: string | null;
  created_at: Date;
  updated_at: Date;
}): ProfileResponseDto {
  return {
    id: profile.id,
    userId: profile.user_id,
    name: profile.name,
    bio: profile.bio,
    avatarUrl: profile.avatar_url,
    phone: profile.phone,
    createdAt: profile.created_at,
    updatedAt: profile.updated_at,
  };
}

export async function getMyProfileService(
  userId: string,
): Promise<ProfileResponseDto> {
  logger.info({ userId }, "Fetching user profile");

  const profile = await upsertProfile(userId);

  logger.info({ userId, profileId: profile.id }, "Profile fetched");
  return toResponseDto(profile);
}

export async function updateMyProfileService(
  userId: string,
  dto: UpdateProfileRequestDto,
): Promise<ProfileResponseDto> {
  logger.info({ userId }, "Updating user profile");

  const profile = await upsertProfile(userId, {
    name: dto.name,
    bio: dto.bio,
    avatar_url: dto.avatarUrl,
    phone: dto.phone,
  });

  logger.info({ userId, profileId: profile.id }, "Profile updated");
  return toResponseDto(profile);
}
