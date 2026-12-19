import { create } from "zustand";

import { getErrorMessage } from "@/shared/api";

import type { CreateNotificationRequest, NotificationListQuery, NotificationResponse } from "../";

import {
  createNotification,
  getUnreadCount,
  listNotifications,
  markAllNotificationsRead,
  markNotificationRead,
} from "../api/notification-api";

type NotificationState = {
  items: NotificationResponse[];
  unreadCount: number;
  total: number;
  isLoading: boolean;
  error: string | null;
  fetchNotifications: (params?: Partial<NotificationListQuery>) => Promise<void>;
  fetchUnreadCount: () => Promise<number>;
  markRead: (id: number) => Promise<NotificationResponse>;
  markAllRead: () => Promise<void>;
  createNotification: (data: CreateNotificationRequest) => Promise<NotificationResponse>;
  clearError: () => void;
};

export const useNotificationStore = create<NotificationState>()((set) => ({
  items: [],
  unreadCount: 0,
  total: 0,
  isLoading: false,
  error: null,

  fetchNotifications: async (params) => {
    set({ isLoading: true, error: null });
    try {
      const page = await listNotifications(params);
      set({ items: page.items, total: page.total, isLoading: false });
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  fetchUnreadCount: async () => {
    set({ isLoading: true, error: null });
    try {
      const result = await getUnreadCount();
      set({ unreadCount: result.count, isLoading: false });
      return result.count;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  markRead: async (id) => {
    set({ isLoading: true, error: null });
    try {
      const notification = await markNotificationRead(id);
      set((state) => ({
        items: state.items.map((item) => (item.id === id ? notification : item)),
        unreadCount: notification.isRead ? Math.max(0, state.unreadCount - 1) : state.unreadCount,
        isLoading: false,
      }));
      return notification;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  markAllRead: async () => {
    set({ isLoading: true, error: null });
    try {
      await markAllNotificationsRead();
      set((state) => ({
        items: state.items.map((item) => ({ ...item, isRead: true, readAt: item.readAt ?? null })),
        unreadCount: 0,
        isLoading: false,
      }));
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  createNotification: async (data) => {
    set({ isLoading: true, error: null });
    try {
      const notification = await createNotification(data);
      set((state) => ({ items: [notification, ...state.items], isLoading: false }));
      return notification;
    } catch (error) {
      set({ error: getErrorMessage(error), isLoading: false });
      throw error;
    }
  },

  clearError: () => set({ error: null }),
}));
