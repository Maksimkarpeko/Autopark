import {
  CalendarDays,
  Car,
  CircleCheck,
  ClipboardList,
  CreditCard,
  Fuel,
  User,
  Wrench,
} from "lucide-react";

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
  Instructor: [
    {
      title: "Профиль",
      href: "/instructor-profile",
      icon: User,
    },
    {
      title: "Расписание",
      href: "/instructor-schedule",
      icon: CalendarDays,
    },
    {
      title: "Результаты",
      href: "/instructor-results",
      icon: CircleCheck,
    },
    {
      title: "Расходники",
      href: "/instructor-consumables",
      icon: Fuel,
    },
  ],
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
      title: "Результаты",
      href: "/teacher-results",
      icon: CircleCheck,
    },
  ],
  Mechanic: [
    {
      title: "Профиль",
      href: "/mechanic-profile",
      icon: User,
    },
    {
      title: "Автопарк",
      href: "/mechanic-autopark",
      icon: Car,
    },
    {
      title: "ТО и ремонт",
      href: "/mechanic-repairs",
      icon: Wrench,
    },
    {
      title: "Расходники и ГСМ",
      href: "/mechanic-consumables",
      icon: Fuel,
    },
  ],
};
