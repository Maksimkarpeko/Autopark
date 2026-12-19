import { apiDelete, apiGet, apiPost, apiPut } from "@/shared/api";

import type { DocumentRequest, DocumentResponse } from "../";

export function getMyDocuments(): Promise<DocumentResponse[]> {
  return apiGet<DocumentResponse[]>("/students/me/documents");
}

export function getStudentDocuments(studentId: number): Promise<DocumentResponse[]> {
  return apiGet<DocumentResponse[]>(`/students/${studentId}/documents`);
}

export function addDocument(studentId: number, data: DocumentRequest): Promise<DocumentResponse> {
  return apiPost<DocumentResponse>(`/students/${studentId}/documents`, data);
}

export function updateDocument(id: number, data: DocumentRequest): Promise<DocumentResponse> {
  return apiPut<DocumentResponse>(`/documents/${id}`, data);
}

export async function deleteDocument(id: number): Promise<void> {
  await apiDelete(`/documents/${id}`);
}
