import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type {
  AccountRequest,
  AssignmentRequest,
  CreateEmployeeRequest,
  EmployeeRequest,
  EmployeeResponse,
  StaffListQuery,
  StructureResponse,
} from "../";

import {
  changeAssignment,
  createEmployee,
  createEmployeeAccount,
  deleteEmployee,
  getEmployee,
  getStructure,
  listEmployees,
  updateEmployee,
} from "../api/employee-api";

type EmployeeState = {
  items: EmployeeResponse[];
  current: EmployeeResponse | null;
  structure: StructureResponse | null;
  total: number;
  isLoading: boolean;
  error: string | null;
  fetchEmployees: (params?: Partial<StaffListQuery>) => Promise<void>;
  fetchEmployee: (id: number) => Promise<EmployeeResponse>;
  fetchStructure: () => Promise<StructureResponse>;
  createEmployee: (data: CreateEmployeeRequest) => Promise<EmployeeResponse>;
  updateEmployee: (id: number, data: EmployeeRequest) => Promise<EmployeeResponse>;
  changeAssignment: (id: number, data: AssignmentRequest) => Promise<EmployeeResponse>;
  createAccount: (id: number, data: AccountRequest) => Promise<EmployeeResponse>;
  deleteEmployee: (id: number) => Promise<void>;
  clearError: () => void;
};

export const useEmployeeStore = create<EmployeeState>()((set) => ({
  items: [],
  current: null,
  structure: null,
  total: 0,
  isLoading: false,
  error: null,

  fetchEmployees: async (params) => {
    set({ isLoading: true, error: null });
    try {
      const page = await listEmployees(params);
      set({ items: page.items, total: page.total, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchEmployee: async (id) => {
    set({ isLoading: true, error: null });
    try {
      const employee = await getEmployee(id);
      set({ current: employee, isLoading: false });
      return employee;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchStructure: async () => {
    set({ isLoading: true, error: null });
    try {
      const structure = await getStructure();
      set({ structure, isLoading: false });
      return structure;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  createEmployee: async (data) => {
    set({ isLoading: true, error: null });
    try {
      const employee = await createEmployee(data);
      set((state) => ({ items: [...state.items, employee], current: employee, isLoading: false }));
      return employee;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  updateEmployee: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const employee = await updateEmployee(id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? employee : item)),
        current: employee,
        isLoading: false,
      }));
      return employee;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  changeAssignment: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const employee = await changeAssignment(id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? employee : item)),
        current: employee,
        isLoading: false,
      }));
      return employee;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  createAccount: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const employee = await createEmployeeAccount(id, data);
      set({ current: employee, isLoading: false });
      return employee;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  deleteEmployee: async (id) => {
    set({ isLoading: true, error: null });
    try {
      await deleteEmployee(id);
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
