import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type {
  LessonKind,
  LessonListQuery,
  LessonRequest,
  RescheduleRequest,
  StaffLessonResponse,
  WorkloadResponse,
} from "../";

import {
  cancelLesson,
  createLesson,
  getLesson,
  getWorkload,
  listLessons,
  rescheduleLesson,
  updateLesson,
} from "../api/lesson-api";

type LessonState = {
  items: StaffLessonResponse[];
  current: StaffLessonResponse | null;
  workload: WorkloadResponse | null;
  total: number;
  isLoading: boolean;
  error: string | null;
  fetchLessons: (params?: Partial<LessonListQuery>) => Promise<void>;
  fetchLesson: (kind: LessonKind, id: number) => Promise<StaffLessonResponse>;
  fetchWorkload: (from?: string, to?: string) => Promise<WorkloadResponse>;
  createLesson: (kind: LessonKind, data: LessonRequest) => Promise<StaffLessonResponse>;
  updateLesson: (kind: LessonKind, id: number, data: LessonRequest) => Promise<StaffLessonResponse>;
  rescheduleLesson: (
    kind: LessonKind,
    id: number,
    data: RescheduleRequest,
  ) => Promise<StaffLessonResponse>;
  cancelLesson: (kind: LessonKind, id: number) => Promise<StaffLessonResponse>;
  clearError: () => void;
};

export const useLessonStore = create<LessonState>()((set) => ({
  items: [],
  current: null,
  workload: null,
  total: 0,
  isLoading: false,
  error: null,

  fetchLessons: async (params) => {
    set({ isLoading: true, error: null });
    try {
      const page = await listLessons(params);
      set({ items: page.items, total: page.total, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchLesson: async (kind, id) => {
    set({ isLoading: true, error: null });
    try {
      const lesson = await getLesson(kind, id);
      set({ current: lesson, isLoading: false });
      return lesson;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchWorkload: async (from, to) => {
    set({ isLoading: true, error: null });
    try {
      const workload = await getWorkload(from, to);
      set({ workload, isLoading: false });
      return workload;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  createLesson: async (kind, data) => {
    set({ isLoading: true, error: null });
    try {
      const lesson = await createLesson(kind, data);
      set((state) => ({ items: [...state.items, lesson], current: lesson, isLoading: false }));
      return lesson;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  updateLesson: async (kind, id, data) => {
    set({ isLoading: true, error: null });
    try {
      const lesson = await updateLesson(kind, id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? lesson : item)),
        current: lesson,
        isLoading: false,
      }));
      return lesson;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  rescheduleLesson: async (kind, id, data) => {
    set({ isLoading: true, error: null });
    try {
      const lesson = await rescheduleLesson(kind, id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? lesson : item)),
        current: lesson,
        isLoading: false,
      }));
      return lesson;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  cancelLesson: async (kind, id) => {
    set({ isLoading: true, error: null });
    try {
      const lesson = await cancelLesson(kind, id);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? lesson : item)),
        current: lesson,
        isLoading: false,
      }));
      return lesson;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  clearError: () => set({ error: null }),
}));
