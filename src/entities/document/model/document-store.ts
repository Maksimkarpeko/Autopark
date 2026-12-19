import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type { DocumentRequest, DocumentResponse } from "../";

import {
  addDocument,
  deleteDocument,
  getMyDocuments,
  getStudentDocuments,
  updateDocument,
} from "../api/document-api";

type DocumentState = {
  items: DocumentResponse[];
  current: DocumentResponse | null;
  isLoading: boolean;
  error: string | null;
  fetchMyDocuments: () => Promise<void>;
  fetchStudentDocuments: (studentId: number) => Promise<void>;
  addDocument: (studentId: number, data: DocumentRequest) => Promise<DocumentResponse>;
  updateDocument: (id: number, data: DocumentRequest) => Promise<DocumentResponse>;
  deleteDocument: (id: number) => Promise<void>;
  clearError: () => void;
};

export const useDocumentStore = create<DocumentState>()((set) => ({
  items: [],
  current: null,
  isLoading: false,
  error: null,

  fetchMyDocuments: async () => {
    set({ isLoading: true, error: null });
    try {
      const items = await getMyDocuments();
      set({ items, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchStudentDocuments: async (studentId) => {
    set({ isLoading: true, error: null });
    try {
      const items = await getStudentDocuments(studentId);
      set({ items, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  addDocument: async (studentId, data) => {
    set({ isLoading: true, error: null });
    try {
      const document = await addDocument(studentId, data);
      set((state) => ({ items: [...state.items, document], current: document, isLoading: false }));
      return document;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  updateDocument: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const document = await updateDocument(id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? document : item)),
        current: document,
        isLoading: false,
      }));
      return document;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  deleteDocument: async (id) => {
    set({ isLoading: true, error: null });
    try {
      await deleteDocument(id);
      set((state) => ({
        items: state.items.filter((item) => item.id !== id),
        current: state.current?.id === id ? null : state.current,
        isLoading: false,
      }));
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  clearError: () => set({ error: null }),
}));
