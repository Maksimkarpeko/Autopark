"use server";
import { cookies } from "next/headers";

import type { UserRole } from "@/shared/config/role-type";

export const mockAuth = async (role: UserRole) => {
  const cookiesStore = await cookies();

  cookiesStore.set("token", role, {
    httpOnly: true,
    secure: process.env.NODE_ENV === "production",
    sameSite: "lax",
    path: "/",
    maxAge: 60 * 60 * 24,
  });
};
