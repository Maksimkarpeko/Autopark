export type { DocumentRequest, DocumentResponse, DocumentType } from "./types/document-types";

export {
  getMyDocuments,
  getStudentDocuments,
  addDocument,
  updateDocument,
  deleteDocument,
} from "./api/document-api";

export { useDocumentStore } from "./model/document-store";
