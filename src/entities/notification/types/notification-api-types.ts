import type { UserRole } from "@/entities/common";


export type CreateNotificationRequest = {
  userId: number | null;
  role: UserRole | null;
  title: string;
  body: string;
  kind: string;
};

export type NotificationListQuery = {
  unreadOnly: boolean;
  page: number;
  pageSize: number;
};


export type NotificationResponse = {
  id: number;
  userId: number | null;
  role: UserRole | null;
  title: string;
  body: string;
  kind: string;
  isRead: boolean;
  createdAt: string;
  readAt: string | null;
};

export type NotificationPage = {
  items: NotificationResponse[];
  total: number;
  page: number;
  pageSize: number;
};

export type UnreadCountResponse = {
  count: number;
};
