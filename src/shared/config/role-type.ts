export const ROLES = {
  INSTRUCTOR: "Instructor",
  USER: "User",
  TEACHER: "Teacher",
  MECHANIC: "Mechanic",
} as const;

export type UserRole = (typeof ROLES)[keyof typeof ROLES];

export function isUserRole(value: unknown): value is UserRole {
  return typeof value === "string" && Object.values(ROLES).includes(value as UserRole);
}
