import type { UserRole } from "@/entities/common";

export type UserInfo = {
  id: number;
  email: string;
  role: UserRole;
  shortName: string;
  initials: string;
};
