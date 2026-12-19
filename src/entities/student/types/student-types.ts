import type { Page, RefResponse, VehicleRef } from "@/entities/common";
import type { AccountRequest } from "@/entities/employee";

export type StudentStatus = "new" | "studying" | "graduated" | "expelled";

export type StudentRequest = {
  lastName: string;
  firstName: string;
  middleName: string;
  /** ГГГГ-ММ-ДД. */
  birthDate: string;
  phone: string;
  email: string;
  address: string;
};

export type CreateStudentRequest = StudentRequest & {
  groupId: number | null;
  account: AccountRequest | null;
};

export type EnrollmentRequest = {
  groupId: number | null;
  instructorId: number | null;
  vehicleId: number | null;
  status: StudentStatus;
  admissionConfirmed: boolean;
};

export type StudentListQuery = {
  search: string;
  status: StudentStatus | "";
  groupId: number;
  page: number;
  pageSize: number;
};

export type StudentResponse = {
  id: number;
  lastName: string;
  firstName: string;
  middleName: string | null;
  fullName: string;
  shortName: string;
  birthDate: string | null;
  age: number | null;
  phone: string | null;
  email: string | null;
  address: string | null;
  status: StudentStatus;
  admissionConfirmed: boolean;
  registeredAt: string;
  contractNumber: string | null;
  group: RefResponse | null;
  instructor: RefResponse | null;
  vehicle: VehicleRef | null;
  account: { email: string; status: "active" | "blocked" } | null;
};

export type StudentPage = Page<StudentResponse>;

export type UpdateContactsRequest = {
  phone: string;
  email: string;
  address: string;
};
