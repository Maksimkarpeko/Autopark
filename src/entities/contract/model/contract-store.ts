import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type { ContractRequest, ContractResponse } from "../";

import {
  addContract,
  getContract,
  listStudentContracts,
  terminateContract,
  updateContract,
} from "../api/contract-api";

type ContractState = {
  items: ContractResponse[];
  current: ContractResponse | null;
  isLoading: boolean;
  error: string | null;
  fetchContracts: (studentId: number) => Promise<void>;
  fetchContract: (id: number) => Promise<ContractResponse>;
  addContract: (studentId: number, data: ContractRequest) => Promise<ContractResponse>;
  updateContract: (id: number, data: ContractRequest) => Promise<ContractResponse>;
  terminateContract: (id: number) => Promise<void>;
  clearError: () => void;
};

export const useContractStore = create<ContractState>()((set) => ({
  items: [],
  current: null,
  isLoading: false,
  error: null,

  fetchContracts: async (studentId) => {
    set({ isLoading: true, error: null });
    try {
      const items = await listStudentContracts(studentId);
      set({ items, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchContract: async (id) => {
    set({ isLoading: true, error: null });
    try {
      const contract = await getContract(id);
      set({ current: contract, isLoading: false });
      return contract;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  addContract: async (studentId, data) => {
    set({ isLoading: true, error: null });
    try {
      const contract = await addContract(studentId, data);
      set((state) => ({ items: [...state.items, contract], current: contract, isLoading: false }));
      return contract;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  updateContract: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const contract = await updateContract(id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? contract : item)),
        current: contract,
        isLoading: false,
      }));
      return contract;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  terminateContract: async (id) => {
    set({ isLoading: true, error: null });
    try {
      await terminateContract(id);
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
