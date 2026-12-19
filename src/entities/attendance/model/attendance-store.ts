import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type { AttendanceListResponse, AttendanceRequest } from "../";
import type { LessonKind } from "@/entities/lessons";

import { getAttendance, saveAttendance } from "../api/attendance-api";

type AttendanceState = {
  current: AttendanceListResponse | null;
  isLoading: boolean;
  error: string | null;
  fetchAttendance: (kind: LessonKind, lessonId: number) => Promise<AttendanceListResponse>;
  saveAttendance: (
    kind: LessonKind,
    lessonId: number,
    data: AttendanceRequest,
  ) => Promise<AttendanceListResponse>;
  clearError: () => void;
};

export const useAttendanceStore = create<AttendanceState>()((set) => ({
  current: null,
  isLoading: false,
  error: null,

  fetchAttendance: async (kind, lessonId) => {
    set({ isLoading: true, error: null });
    try {
      const attendance = await getAttendance(kind, lessonId);
      set({ current: attendance, isLoading: false });
      return attendance;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  saveAttendance: async (kind, lessonId, data) => {
    set({ isLoading: true, error: null });
    try {
      const attendance = await saveAttendance(kind, lessonId, data);
      set({ current: attendance, isLoading: false });
      return attendance;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  clearError: () => set({ error: null }),
}));
