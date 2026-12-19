export { NOTIFICATION_TEXT } from "./constants/notification-text";
export { INITIAL_NOTIFICATIONS } from "./data/notifications-data";
export type { Notification } from "./types/notification-types";
export type {
  CreateNotificationRequest,
  NotificationListQuery,
  NotificationPage,
  NotificationResponse,
  UnreadCountResponse,
} from "./types/notification-api-types";
export { NotificationFooter } from "./ui/notification-footer";
export { NotificationList } from "./ui/notification-list";
export { NotificationHeader } from "./ui/notification-header";

export {
  listNotifications,
  getUnreadCount,
  markNotificationRead,
  markAllNotificationsRead,
  createNotification,
} from "./api/notification-api";

export { useNotificationStore } from "./model/notification-store";
