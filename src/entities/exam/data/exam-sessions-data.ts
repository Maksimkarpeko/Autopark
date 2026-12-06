import type { ExamSession, UpcomingExam } from "../types/exam-types";

export const upcomingExam: UpcomingExam = {
  badge: "Ближайшее испытание",
  stage: "Этап I: квалификационный контроль",
  status: "Назначен",
  title: "Внутренний теоретический экзамен (допуск к ГАИ)",
  description:
    "Официальная предэкзаменационная аттестация курсантов категории «B» перед направлением в регистрационно-экзаменационный отдел.",
  requirement: "При себе иметь паспорт гражданина РФ и индивидуальную книжку учёта вождения.",
  printAction: "Печать направления",
  testAction: "Пройти тренировочный тест",
  details: [
    {
      id: "schedule",
      label: "Дата и время",
      value: "24 мая 2024 г., 10:00",
      note: "Явка за 15 минут",
    },
    {
      id: "place",
      label: "Место проведения",
      value: "Класс № 1, Центр",
      note: "Центральный филиал",
    },
    {
      id: "rules",
      label: "Регламент и норматив",
      value: "20 вопросов ПДД",
      note: "Не более 1 ошибки",
    },
    {
      id: "chair",
      label: "Председатель комиссии",
      value: "Дмитриев В. А.",
      note: "Аттестационная комиссия",
    },
  ],
};

export const examSessions: ExamSession[] = [
  {
    id: 1,
    date: "24 мая 2024",
    time: "10:00 (МСК)",
    title: "Внутренний экзамен: Теория ПДД",
    description: "Теоретическая часть аттестации автошколы • 20 билетов",
    tag: null,
    locationId: "classroom",
    location: "Компьютерный класс № 1",
    locationDetail: "Главный учебный корпус",
    status: "expected",
  },
  {
    id: 2,
    date: "31 мая 2024",
    time: "09:00 (МСК)",
    title: "Внутренний практический экзамен: Автодром и Город",
    description: "Комплексная оценка навыков управления ТС категории «B»",
    tag: null,
    locationId: "autodrome",
    location: "Автодром «Северный»",
    locationDetail: "Сектор закрытой площадки + маршрут № 4",
    status: "expected",
  },
  {
    id: 3,
    date: "07 июня 2024",
    time: "08:30 (МСК)",
    title: "Государственный экзамен в ГАИ (Теория + Практика)",
    description: "Итоговая государственная аттестация на право управления ТС категории «B»",
    tag: "Госаттестация",
    locationId: "trafficInspection",
    location: "ГАИ № 2",
    locationDetail: "ул. Твердского, д. 8, стр. 1",
    status: "expectedApproval",
  },
];
