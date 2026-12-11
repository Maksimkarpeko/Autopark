import type { Notification } from "../types/notification-types";

export const INITIAL_NOTIFICATIONS: Notification[] = [
  {
    id: 1,
    category: "УЧЕБНАЯ ЧАСТЬ • РАСПИСАНИЕ",
    title: "Изменение расписания: занятие гр. 24-В перенесено на 19:00",
    date: "Сегодня, 08:30",
    isRead: false,
    color: "text-emerald-800",
  },
  {
    id: 2,
    category: "АТТЕСТАЦИОННАЯ КОМИССИЯ",
    title: "Приближение экзамена: Внутренний теоретический экзамен гр. 24-А 24 мая",
    date: "Вчера, 16:45",
    isRead: false,
    color: "text-blue-700",
  },
  {
    id: 3,
    category: "КУРАТОР ПОТОКА",
    title: "Изменение состава: в группу 24-С переведен курсант Николаев Д. П.",
    date: "21 мая, 12:10",
    isRead: true,
  },
  {
    id: 4,
    category: "ЭЛЕКТРОННЫЙ ЖУРНАЛ",
    title: "Напоминание: внесите результаты",
    date: "20 мая, 10:30",
    isRead: true,
  },
];
