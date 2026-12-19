import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type { GroupListQuery, GroupRequest, GroupResponse } from "../";
import type { StudentResponse } from "@/entities/student";

import {
  createGroup,
  deleteGroup,
  getGroup,
  getGroupStudents,
  listGroups,
  updateGroup,
} from "../api/group-api";

type GroupState = {
  items: GroupResponse[];
  current: GroupResponse | null;
  students: StudentResponse[];
  total: number;
  isLoading: boolean;
  error: string | null;
  fetchGroups: (params?: Partial<GroupListQuery>) => Promise<void>;
  fetchGroup: (id: number) => Promise<GroupResponse>;
  fetchStudents: (id: number, page?: number, pageSize?: number) => Promise<void>;
  createGroup: (data: GroupRequest) => Promise<GroupResponse>;
  updateGroup: (id: number, data: GroupRequest) => Promise<GroupResponse>;
  deleteGroup: (id: number) => Promise<void>;
  clearError: () => void;
};

export const useGroupStore = create<GroupState>()((set) => ({
  items: [],
  current: null,
  students: [],
  total: 0,
  isLoading: false,
  error: null,

  fetchGroups: async (params) => {
    set({ isLoading: true, error: null });
    try {
      const page = await listGroups(params);
      set({ items: page.items, total: page.total, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchGroup: async (id) => {
    set({ isLoading: true, error: null });
    try {
      const group = await getGroup(id);
      set({ current: group, isLoading: false });
      return group;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchStudents: async (id, page, pageSize) => {
    set({ isLoading: true, error: null });
    try {
      const result = await getGroupStudents(id, page, pageSize);
      set({ students: result.items, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  createGroup: async (data) => {
    set({ isLoading: true, error: null });
    try {
      const group = await createGroup(data);
      set((state) => ({ items: [...state.items, group], current: group, isLoading: false }));
      return group;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  updateGroup: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const group = await updateGroup(id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? group : item)),
        current: group,
        isLoading: false,
      }));
      return group;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  deleteGroup: async (id) => {
    set({ isLoading: true, error: null });
    try {
      await deleteGroup(id);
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
