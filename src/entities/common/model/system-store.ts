import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type { HealthResponse } from "../";

import { getHealth } from "../api/system-api";

type SystemState = {
  health: HealthResponse | null;
  isLoading: boolean;
  error: string | null;
  fetchHealth: () => Promise<HealthResponse>;
  clearError: () => void;
};

export const useSystemStore = create<SystemState>()((set) => ({
  health: null,
  isLoading: false,
  error: null,

  fetchHealth: async () => {
    set({ isLoading: true, error: null });
    try {
      const health = await getHealth();
      set({ health, isLoading: false });
      return health;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  clearError: () => set({ error: null }),
}));
