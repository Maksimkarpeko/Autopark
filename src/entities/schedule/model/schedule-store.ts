import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type { ScheduleLessonType, ScheduleResponse, ScheduleSummary, ScheduleTab } from "../";
import type { LessonKind, LessonResponse } from "@/entities/lessons";

import { getSchedule, getScheduleSummary, getStudentLesson } from "../api/schedule-api";

type ScheduleState = {
  summary: ScheduleSummary | null;
  schedule: ScheduleResponse | null;
  currentLesson: LessonResponse | null;
  isLoading: boolean;
  error: string | null;
  fetchSummary: () => Promise<ScheduleSummary>;
  fetchSchedule: (tab?: ScheduleTab, type?: ScheduleLessonType) => Promise<ScheduleResponse>;
  fetchLesson: (kind: LessonKind, id: number) => Promise<LessonResponse>;
  clearError: () => void;
};

export const useScheduleStore = create<ScheduleState>()((set) => ({
  summary: null,
  schedule: null,
  currentLesson: null,
  isLoading: false,
  error: null,

  fetchSummary: async () => {
    set({ isLoading: true, error: null });
    try {
      const summary = await getScheduleSummary();
      set({ summary, isLoading: false });
      return summary;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchSchedule: async (tab, type) => {
    set({ isLoading: true, error: null });
    try {
      const schedule = await getSchedule(tab, type);
      set({ schedule, isLoading: false });
      return schedule;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchLesson: async (kind, id) => {
    set({ isLoading: true, error: null });
    try {
      const lesson = await getStudentLesson(kind, id);
      set({ currentLesson: lesson, isLoading: false });
      return lesson;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  clearError: () => set({ error: null }),
}));
