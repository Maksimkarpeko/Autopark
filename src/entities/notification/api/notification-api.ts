import { apiGet, apiPost } from "@/shared/api";

import type {
  CreateNotificationRequest,
  NotificationListQuery,
  NotificationPage,
  NotificationResponse,
  UnreadCountResponse,
} from "../";

export function listNotifications(
  params: Partial<NotificationListQuery> = {},
): Promise<NotificationPage> {
  return apiGet<NotificationPage>("/notifications", params);
}

export function getUnreadCount(): Promise<UnreadCountResponse> {
  return apiGet<UnreadCountResponse>("/notifications/unread-count");
}

export function markNotificationRead(id: number): Promise<NotificationResponse> {
  return apiPost<NotificationResponse>(`/notifications/${id}/read`);
}

export async function markAllNotificationsRead(): Promise<void> {
  await apiPost("/notifications/read-all");
}

export function createNotification(data: CreateNotificationRequest): Promise<NotificationResponse> {
  return apiPost<NotificationResponse>("/notifications", data);
}
