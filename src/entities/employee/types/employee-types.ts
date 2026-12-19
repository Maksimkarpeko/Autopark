export type EmployeePosition = "teacher" | "instructor" | "admin" | "hr" | "mechanic";
export type EmployeeStatus = "active" | "dismissed";
export type AccountStatus = "active" | "blocked";

export type EmployeeRequest = {
  lastName: string;
  firstName: string;
  middleName: string;
  phone: string;
  experienceYears: number | null;
  classroom: string;
};

export type AccountRequest = {
  email: string;
  password: string;
};

export type CreateEmployeeRequest = EmployeeRequest & {
  position: EmployeePosition;
  account: AccountRequest | null;
};

export type AssignmentRequest = {
  position: EmployeePosition;
  status: EmployeeStatus;
};

export type StaffListQuery = {
  search: string;
  position: EmployeePosition | "";
  status: EmployeeStatus | "";
  page: number;
  pageSize: number;
};

export type EmployeeAccount = {
  email: string;
  status: AccountStatus;
};

export type EmployeeResponse = {
  id: number;
  lastName: string;
  firstName: string;
  middleName: string | null;
  fullName: string;
  shortName: string;
  position: EmployeePosition;
  status: EmployeeStatus;
  phone: string | null;
  experienceYears: number | null;
  classroom: string | null;
  account: EmployeeAccount | null;
};

export type EmployeeListResponse = {
  items: EmployeeResponse[];
  total: number;
  page: number;
  pageSize: number;
};

export type StructureItem = {
  position: EmployeePosition;
  active: number;
  dismissed: number;
};

export type StructureResponse = {
  totalActive: number;
  totalDismissed: number;
  items: StructureItem[];
};
