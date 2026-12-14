import { NextResponse, type NextRequest } from "next/server";

import { RoleAccess, RoleHome } from "@/shared/config/role-access";
import { isUserRole } from "@/shared/config/role-type";

export function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl;
  const token = request.cookies.get("token")?.value;

  if (pathname === "/") {
    if (isUserRole(token)) {
      return NextResponse.redirect(new URL(RoleHome[token], request.url));
    }

    return NextResponse.next();
  }

  const protectedPathname = Object.entries(RoleAccess).find(
    ([route]) => pathname === route || pathname.startsWith(`${route}/`),
  );

  if (!protectedPathname) {
    return NextResponse.next();
  }

  if (!isUserRole(token)) {
    return NextResponse.redirect(new URL("/login", request.url));
  }

  const [, allowedRoles] = protectedPathname;

  if (!allowedRoles.includes(token)) {
    return NextResponse.redirect(new URL("/forbidden", request.url));
  }

  return NextResponse.next();
}

export const config = {
  matcher: [
    "/",
    "/user-profile/:path*",
    "/user-exams/:path*",
    "/user-payment/:path*",
    "/user-schedule/:path*",
    "/teacher-schedule/:path*",
    "/teacher-profile/:path*",
    "/teacher-results/:path*",
    "/teacher-exams/:path*",
    "/instructor-profile/:path*",
    "/instructor-schedule/:path*",
    "/instructor-results/:path*",
    "/instructor-consumables/:path*",
    "/mechanic-profile/:path*",
    "/mechanic-autopark/:path*",
    "/mechanic-repairs/:path*",
    "/mechanic-consumables/:path*",
  ],
};
