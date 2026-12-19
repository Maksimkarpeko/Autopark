import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type { ResultListQuery, ResultRequest, ResultResponse, ResultsResponse } from "../";

import {
  createResult,
  deleteResult,
  getMyResults,
  listResults,
  updateResult,
} from "../api/learning-result-api";

type LearningResultState = {
  items: ResultResponse[];
  current: ResultResponse | null;
  myResults: ResultsResponse | null;
  total: number;
  isLoading: boolean;
  error: string | null;
  fetchMyResults: (type?: "all" | "theory" | "practice" | "exam") => Promise<ResultsResponse>;
  fetchResults: (params?: Partial<ResultListQuery>) => Promise<void>;
  createResult: (data: ResultRequest) => Promise<ResultResponse>;
  updateResult: (id: number, data: ResultRequest) => Promise<ResultResponse>;
  deleteResult: (id: number) => Promise<void>;
  clearError: () => void;
};

export const useLearningResultStore = create<LearningResultState>()((set) => ({
  items: [],
  current: null,
  myResults: null,
  total: 0,
  isLoading: false,
  error: null,

  fetchMyResults: async (type) => {
    set({ isLoading: true, error: null });
    try {
      const results = await getMyResults(type);
      set({ myResults: results, isLoading: false });
      return results;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchResults: async (params) => {
    set({ isLoading: true, error: null });
    try {
      const page = await listResults(params);
      set({ items: page.items, total: page.total, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  createResult: async (data) => {
    set({ isLoading: true, error: null });
    try {
      const result = await createResult(data);
      set((state) => ({ items: [...state.items, result], current: result, isLoading: false }));
      return result;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  updateResult: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const result = await updateResult(id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? result : item)),
        current: result,
        isLoading: false,
      }));
      return result;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  deleteResult: async (id) => {
    set({ isLoading: true, error: null });
    try {
      await deleteResult(id);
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
