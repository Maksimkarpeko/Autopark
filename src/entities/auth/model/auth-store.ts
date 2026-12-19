import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type { AuthResponse, LoginRequest, RegisterRequest } from "../";
import type { UserInfo } from "@/entities/user";

import { getMe, login, logout, register } from "../api/auth-api";

type AuthState = {
  user: UserInfo | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  error: string | null;
  register: (data: RegisterRequest) => Promise<AuthResponse>;
  login: (data: LoginRequest) => Promise<AuthResponse>;
  fetchMe: () => Promise<UserInfo>;
  logout: () => Promise<void>;
  clearError: () => void;
  reset: () => void;
};

const initialState = {
  user: null,
  isAuthenticated: false,
  isLoading: false,
  error: null,
};

export const useAuthStore = create<AuthState>()((set) => ({
  ...initialState,

  register: async (data) => {
    set({ isLoading: true, error: null });
    try {
      const response = await register(data);
      set({ user: response.user, isAuthenticated: true, isLoading: false });
      return response;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  login: async (data) => {
    set({ isLoading: true, error: null });
    try {
      const response = await login(data);
      set({ user: response.user, isAuthenticated: true, isLoading: false });
      return response;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchMe: async () => {
    set({ isLoading: true, error: null });
    try {
      const user = await getMe();
      set({ user, isAuthenticated: true, isLoading: false });
      return user;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  logout: async () => {
    set({ isLoading: true, error: null });
    try {
      await logout();
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    } finally {
      set(initialState);
    }
  },

  clearError: () => set({ error: null }),
  reset: () => set(initialState),
}));
