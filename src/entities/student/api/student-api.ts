import { apiDelete, apiGet, apiPost, apiPut } from "@/shared/api";

import type {
  CreateStudentRequest,
  EnrollmentRequest,
  StudentPage,
  StudentProfileResponse,
  StudentRequest,
  StudentResponse,
  UpdateContactsRequest,
} from "../";
import type { AccountRequest } from "@/entities/employee";

export function getMyProfile(): Promise<StudentProfileResponse> {
  return apiGet<StudentProfileResponse>("/students/me/profile");
}

export function updateMyContacts(data: UpdateContactsRequest): Promise<StudentProfileResponse> {
  return apiPut<StudentProfileResponse>("/students/me", data);
}

export function listStudents(
  params: {
    search?: string;
    status?: string;
    groupId?: number;
    page?: number;
    pageSize?: number;
  } = {},
): Promise<StudentPage> {
  return apiGet<StudentPage>("/students", params);
}

export function createStudent(data: CreateStudentRequest): Promise<StudentResponse> {
  return apiPost<StudentResponse>("/students", data);
}

export function getStudent(id: number): Promise<StudentResponse> {
  return apiGet<StudentResponse>(`/students/${id}`);
}

export function updateStudent(id: number, data: StudentRequest): Promise<StudentResponse> {
  return apiPut<StudentResponse>(`/students/${id}`, data);
}

export function changeEnrollment(id: number, data: EnrollmentRequest): Promise<StudentResponse> {
  return apiPut<StudentResponse>(`/students/${id}/enrollment`, data);
}

export function createStudentAccount(id: number, data: AccountRequest): Promise<StudentResponse> {
  return apiPost<StudentResponse>(`/students/${id}/account`, data);
}

export async function expelStudent(id: number): Promise<void> {
  await apiDelete(`/students/${id}`);
}
