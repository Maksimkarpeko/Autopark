import type { PlannedService, RepairRequest } from "../types/mechanic-repairs-types";

export const mechanicRepairsData = {
  stats: {
    incoming: { value: "3 НОВЫЕ", note: "Входящие заявки от инструкторов" },
    planned: { value: "4 ТС", note: "Запланировано ТО на неделю" },
    completed: { value: "11", note: "Выполнено работ за май" },
  },
  requests: [
    {
      id: "1",
      date: "14.05.2025",
      vehicle: "Kia Rio",
      plate: "к 118 ам 777",
      instructor: "Смирнов А. В.",
      description: "Посторонний стук в передней подвеске при повороте",
      priority: "Срочный",
      status: "Новая",
    },
    {
      id: "2",
      date: "14.05.2025",
      vehicle: "Lada Granta",
      plate: "е 309 тс 777",
      instructor: "Козлов Д. Н.",
      description: "Перегорела лампа ближнего света левой фары",
      priority: "Обычный",
      status: "Новая",
    },
    {
      id: "3",
      date: "13.05.2025",
      vehicle: "Hyundai Solaris",
      plate: "м 442 ор 777",
      instructor: "Петрова Е. С.",
      description: "Люфт ручного тормоза — требуется регулировка перед эстакадой",
      priority: "Срочный",
      status: "В работе",
    },
  ] satisfies RepairRequest[],
  planned: [
    {
      id: "1",
      vehicle: "Kia Rio",
      plate: "к 118 ам 777",
      remaining: "Осталось 600 км до ТО-5",
      date: "16.05.2025, 10:00",
    },
    {
      id: "2",
      vehicle: "Lada Granta",
      plate: "е 309 тс 777",
      remaining: "Осталось 850 км до ТО-4",
      date: "19.05.2025, 14:30",
    },
  ] satisfies PlannedService[],
};
