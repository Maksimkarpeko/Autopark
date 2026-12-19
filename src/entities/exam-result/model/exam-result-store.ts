import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type { ExamResultListResponse, ExamResultRequest, ExamResultResponse } from "../";

import { deleteExamResult, getExamResults, recordExamResult } from "../api/exam-result-api";

type ExamResultState = {
  items: ExamResultResponse[];
  isLoading: boolean;
  error: string | null;
  fetchResults: (examId: number) => Promise<ExamResultListResponse>;
  recordResult: (examId: number, data: ExamResultRequest) => Promise<ExamResultResponse>;
  deleteResult: (id: number) => Promise<void>;
  clearError: () => void;
};

export const useExamResultStore = create<ExamResultState>()((set) => ({
  items: [],
  isLoading: false,
  error: null,

  fetchResults: async (examId) => {
    set({ isLoading: true, error: null });
    try {
      const result = await getExamResults(examId);
      set({ items: result.items, isLoading: false });
      return result;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  recordResult: async (examId, data) => {
    set({ isLoading: true, error: null });
    try {
      const result = await recordExamResult(examId, data);
      set((state) => ({ items: [...state.items, result], isLoading: false }));
      return result;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  deleteResult: async (id) => {
    set({ isLoading: true, error: null });
    try {
      await deleteExamResult(id);
      set((state) => ({
        items: state.items.filter((item) => item.id !== id),
        isLoading: false,
      }));
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  clearError: () => set({ error: null }),
}));
