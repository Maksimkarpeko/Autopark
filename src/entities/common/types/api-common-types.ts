
export type Page<T> = {
  items: T[];
  total: number;
  page: number;
  pageSize: number;
};

export type ErrorDetail = {
  code: string;
  message: string;
};

export type ErrorResponse = {
  error: ErrorDetail;
};

export type RefResponse = {
  id: number;
  name: string;
};

export type VehicleRef = {
  id: number;
  model: string;
  plate: string;
};

export type HealthResponse = {
  status: "ok";
};

export type UserRole =
  | "student"
  | "teacher"
  | "instructor"
  | "admin"
  | "hr"
  | "mechanic";
