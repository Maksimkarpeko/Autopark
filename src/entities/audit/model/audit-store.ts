import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type { AuditListQuery, AuditResponse } from "../";

import { getAuditEntry, listAuditLog } from "../api/audit-api";

type AuditState = {
  items: AuditResponse[];
  current: AuditResponse | null;
  total: number;
  isLoading: boolean;
  error: string | null;
  fetchLog: (params?: Partial<AuditListQuery>) => Promise<void>;
  fetchEntry: (id: number) => Promise<AuditResponse>;
  clearError: () => void;
};

export const useAuditStore = create<AuditState>()((set) => ({
  items: [],
  current: null,
  total: 0,
  isLoading: false,
  error: null,

  fetchLog: async (params) => {
    set({ isLoading: true, error: null });
    try {
      const page = await listAuditLog(params);
      set({ items: page.items, total: page.total, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchEntry: async (id) => {
    set({ isLoading: true, error: null });
    try {
      const entry = await getAuditEntry(id);
      set({ current: entry, isLoading: false });
      return entry;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  clearError: () => set({ error: null }),
}));
