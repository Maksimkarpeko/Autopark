import type { UserRole } from "./role-type";

import { ROLES } from "./role-type";

export const RoleAccess: Record<string, readonly UserRole[]> = {
  "/user-profile": [ROLES.USER],
  "/user-exams": [ROLES.USER],
  "/user-payment": [ROLES.USER],
  "/user-schedule": [ROLES.USER],
};
