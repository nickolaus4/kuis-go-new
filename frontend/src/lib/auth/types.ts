export const SESSION_COOKIE = "msmp_session";

export type Role = "STUDENT" | "ADMIN";

export type User = {
  id: string;
  name: string;
  email: string;
  role: Role;
  grade_level: number | null;
  created_at: string;
  premium?: Premium;
};

export type Premium = { active: boolean; ends_at: string | null };

export type UserResponse = { user: User; premium?: Premium };
