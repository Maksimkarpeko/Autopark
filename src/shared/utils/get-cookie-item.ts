import "server-only";

import { cookies } from "next/headers";

import { APP_TEXT } from "../constants/app-text";

export const getCookieItem = async (name: string) => {
  try {
    const cookieStore = await cookies();

    return cookieStore.get(name)?.value ?? null;
  } catch (error) {
    console.error(APP_TEXT.errors.getCookieItem(name), error);
    return null;
  }
};
