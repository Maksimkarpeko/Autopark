import { Activity, CarFront, CheckCircle2, Info } from "lucide-react";

import type { StatsType } from "../types/statistics-type";

export const stats: StatsType[] = [
  {
    title: "Проведено занятий",
    value: "28",
    description: "/ 56 ак. ч.",
    icon: Activity,
    footer: "Освоение курса",
    progress: 50,
  },
  {
    title: "Посещено занятий",
    value: "27",
    description: "96.4% норма",
    icon: CheckCircle2,
    footer: "Учёт очных часов теории и практики в ГИБДД",
  },
  {
    title: "Пропуски занятий",
    value: "1",
    description: "занятие",
    icon: Info,
    footer: "Уважительная причина (справка)",
  },
  {
    title: "Ближайшее занятие",
    value: "Завтра, 14:00",
    description: "ПРАКТИКА",
    icon: CarFront,
    footer: "Автодром «Северный»",
  },
];
