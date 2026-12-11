import { CalendarDays, ClipboardList, CreditCard, User } from "lucide-react";

export const navigationItems = {
  User: [
    {
      title: "Профиль",
      href: "/user-profile",
      icon: User,
    },
    {
      title: "Расписание",
      href: "/user-schedule",
      icon: CalendarDays,
    },
    {
      title: "Экзамены",
      href: "/user-exams",
      icon: ClipboardList,
    },
    {
      title: "Оплата",
      href: "/user-payment",
      icon: CreditCard,
    },
  ],
  Instructor: [],
  Teacher: [
    {
      title: "Профиль",
      href: "/teacher-profile",
      icon: User,
    },
    {
      title: "Расписание",
      href: "/teacher-schedule",
      icon: CalendarDays,
    },
    {
      title: "Экзамены",
      href: "/teacher-exams",
      icon: ClipboardList,
    },
    {
      title: "Регультаты",
      href: "/teacher-results",
      icon: ClipboardList,
    },
  ],
  Mechanic: [],
};
