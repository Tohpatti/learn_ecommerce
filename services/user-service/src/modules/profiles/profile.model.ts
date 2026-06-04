export interface Profile {
  id: string;
  user_id: string;
  name: string | null;
  bio: string | null;
  avatar_url: string | null;
  phone: string | null;
  created_at: Date;
  updated_at: Date;
}
