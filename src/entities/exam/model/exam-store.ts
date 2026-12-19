import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type {
  ExamDetailResponse,
  ExamListQuery,
  ExamListResponse,
  ExamRequest,
  ExamsResponse,
  NextExamResponse,
  StaffExamResponse,
} from "../";

import {
  cancelExam,
  createExam,
  getExam,
  getMyExams,
  getNextExam,
  listExams,
  updateExam,
} from "../api/exam-api";

type ExamState = {
  items: StaffExamResponse[];
  current: ExamDetailResponse | null;
  myExams: ExamsResponse | null;
  nextExam: NextExamResponse | null;
  total: number;
  isLoading: boolean;
  error: string | null;
  fetchExams: (params?: Partial<ExamListQuery>) => Promise<void>;
  fetchExam: (id: number) => Promise<ExamDetailResponse>;
  fetchMyExams: () => Promise<ExamsResponse>;
  fetchNextExam: () => Promise<NextExamResponse>;
  createExam: (data: ExamRequest) => Promise<StaffExamResponse>;
  updateExam: (id: number, data: ExamRequest) => Promise<StaffExamResponse>;
  cancelExam: (id: number) => Promise<StaffExamResponse>;
  clearError: () => void;
};

export const useExamStore = create<ExamState>()((set) => ({
  items: [],
  current: null,
  myExams: null,
  nextExam: null,
  total: 0,
  isLoading: false,
  error: null,

  fetchExams: async (params) => {
    set({ isLoading: true, error: null });
    try {
      const page: ExamListResponse = await listExams(params);
      set({ items: page.items, total: page.total, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchExam: async (id) => {
    set({ isLoading: true, error: null });
    try {
      const exam = await getExam(id);
      set({ current: exam, isLoading: false });
      return exam;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchMyExams: async () => {
    set({ isLoading: true, error: null });
    try {
      const exams = await getMyExams();
      set({ myExams: exams, isLoading: false });
      return exams;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchNextExam: async () => {
    set({ isLoading: true, error: null });
    try {
      const exam = await getNextExam();
      set({ nextExam: exam, isLoading: false });
      return exam;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  createExam: async (data) => {
    set({ isLoading: true, error: null });
    try {
      const exam = await createExam(data);
      set((state) => ({ items: [...state.items, exam], isLoading: false }));
      return exam;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  updateExam: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const exam = await updateExam(id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? exam : item)),
        isLoading: false,
      }));
      return exam;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  cancelExam: async (id) => {
    set({ isLoading: true, error: null });
    try {
      const exam = await cancelExam(id);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? exam : item)),
        isLoading: false,
      }));
      return exam;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  clearError: () => set({ error: null }),
}));
