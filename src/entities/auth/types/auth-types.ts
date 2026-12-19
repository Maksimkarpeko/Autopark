import type { UserInfo } from "@/entities/user";

export type RegisterRequest = {
  firstName: string;
  lastName: string;
  email: string;
  password: string;
};

export type LoginRequest = {
  email: string;
  password: string;
  rememberMe: boolean;
};

export type AuthResponse = {
  token: string;
  expiresAt: string;
  user: UserInfo;
};
