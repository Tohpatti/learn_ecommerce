export interface ProfileResponseDto {
  id: string;
  userId: string;
  name: string | null;
  bio: string | null;
  avatarUrl: string | null;
  phone: string | null;
  createdAt: Date;
  updatedAt: Date;
}

export interface UpdateProfileRequestDto {
  name?: string;
  bio?: string;
  avatarUrl?: string;
  phone?: string;
}
