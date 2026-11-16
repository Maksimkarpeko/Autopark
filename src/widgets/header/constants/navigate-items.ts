import { CalendarDays, ClipboardList, CreditCard, User } from "lucide-react";

export const navigationItems = [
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
];
