import type { UserRole } from "./role-type";

import { ROLES } from "./role-type";

export const RoleAccess: Record<string, readonly UserRole[]> = {
  "/user-profile": [ROLES.USER],
  "/user-exams": [ROLES.USER],
  "/user-payment": [ROLES.USER],
  "/user-schedule": [ROLES.USER],
  "/teacher-schedule": [ROLES.TEACHER],
  "/teacher-profile": [ROLES.TEACHER],
  "/teacher-results": [ROLES.TEACHER],
  "/teacher-exams": [ROLES.TEACHER],
  "/instructor-profile": [ROLES.INSTRUCTOR],
  "/instructor-schedule": [ROLES.INSTRUCTOR],
  "/instructor-results": [ROLES.INSTRUCTOR],
  "/instructor-consumables": [ROLES.INSTRUCTOR],
  "/mechanic-profile": [ROLES.MECHANIC],
  "/mechanic-autopark": [ROLES.MECHANIC],
  "/mechanic-repairs": [ROLES.MECHANIC],
  "/mechanic-consumables": [ROLES.MECHANIC],
};

export const RoleHome: Record<UserRole, string> = {
  [ROLES.USER]: "/user-profile",
  [ROLES.MECHANIC]: "/mechanic-profile",
  [ROLES.TEACHER]: "/teacher-profile",
  [ROLES.INSTRUCTOR]: "/instructor-profile",
};
