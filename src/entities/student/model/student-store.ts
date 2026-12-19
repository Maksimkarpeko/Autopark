import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type {
  CreateStudentRequest,
  EnrollmentRequest,
  StudentListQuery,
  StudentProfileResponse,
  StudentRequest,
  StudentResponse,
  UpdateContactsRequest,
} from "../";
import type { AccountRequest } from "@/entities/employee";

import {
  changeEnrollment,
  createStudent,
  createStudentAccount,
  expelStudent,
  getMyProfile,
  getStudent,
  listStudents,
  updateMyContacts,
  updateStudent,
} from "../api/student-api";

type StudentState = {
  items: StudentResponse[];
  current: StudentResponse | null;
  profile: StudentProfileResponse | null;
  total: number;
  isLoading: boolean;
  error: string | null;
  fetchStudents: (params?: Partial<StudentListQuery>) => Promise<void>;
  fetchStudent: (id: number) => Promise<StudentResponse>;
  fetchMyProfile: () => Promise<StudentProfileResponse>;
  updateMyContacts: (data: UpdateContactsRequest) => Promise<StudentProfileResponse>;
  createStudent: (data: CreateStudentRequest) => Promise<StudentResponse>;
  updateStudent: (id: number, data: StudentRequest) => Promise<StudentResponse>;
  changeEnrollment: (id: number, data: EnrollmentRequest) => Promise<StudentResponse>;
  createAccount: (id: number, data: AccountRequest) => Promise<StudentResponse>;
  expelStudent: (id: number) => Promise<void>;
  clearError: () => void;
};

export const useStudentStore = create<StudentState>()((set) => ({
  items: [],
  current: null,
  profile: null,
  total: 0,
  isLoading: false,
  error: null,

  fetchStudents: async (params) => {
    set({ isLoading: true, error: null });
    try {
      const page = await listStudents(params);
      set({ items: page.items, total: page.total, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchStudent: async (id) => {
    set({ isLoading: true, error: null });
    try {
      const student = await getStudent(id);
      set({ current: student, isLoading: false });
      return student;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchMyProfile: async () => {
    set({ isLoading: true, error: null });
    try {
      const profile = await getMyProfile();
      set({ profile, isLoading: false });
      return profile;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  updateMyContacts: async (data) => {
    set({ isLoading: true, error: null });
    try {
      const profile = await updateMyContacts(data);
      set({ profile, isLoading: false });
      return profile;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  createStudent: async (data) => {
    set({ isLoading: true, error: null });
    try {
      const student = await createStudent(data);
      set((state) => ({ items: [...state.items, student], current: student, isLoading: false }));
      return student;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  updateStudent: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const student = await updateStudent(id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? student : item)),
        current: student,
        isLoading: false,
      }));
      return student;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  changeEnrollment: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const student = await changeEnrollment(id, data);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? student : item)),
        current: student,
        isLoading: false,
      }));
      return student;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  createAccount: async (id, data) => {
    set({ isLoading: true, error: null });
    try {
      const student = await createStudentAccount(id, data);
      set({ current: student, isLoading: false });
      return student;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  expelStudent: async (id) => {
    set({ isLoading: true, error: null });
    try {
      await expelStudent(id);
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
