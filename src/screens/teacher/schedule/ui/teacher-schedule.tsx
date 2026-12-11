"use client";
import { useState } from "react";

import { TeacherScheduleList, LessonDetailPanel } from "@/widgets/teacher-schedule";

type TeacherScheduleLesson = {
  date: string;
  weekday: string;
  group: string;
  time: string;
  duration: string;
  theme: string;
  auditorium: string;
  attendance: string;
  status: "conducted" | "planned" | "today";
  isFocused?: boolean;
  id: string;
};

const lessons: TeacherScheduleLesson[] = [
  {
    id: "1",
    date: "20 мая",
    weekday: "Пн",
    group: "Группа 24-В (Кат. В) • 18:30 — 20:00",
    time: "18:30 — 20:00",
    duration: "90 мин)",
    theme: "Тема 7: Приоритет дорожных знаков и разметки. Проезд перекрестков",
    auditorium: "Аудитория 204 «Главный корпус»",
    attendance: "24/26",
    status: "conducted",
  },
  {
    id: "2",
    date: "22 мая",
    weekday: "Ср",
    group: "Группа 24-В (Кат. В) • 18:30 — 20:00",
    time: "18:30 — 20:00",
    duration: "90 мин)",
    theme: "Тема 12: Остановка и стоянка транспортных средств",
    auditorium: "Аудитория 204 «Главный корпус»",
    attendance: "25 курсантов",
    status: "today",
    isFocused: true,
  },
  {
    id: "3",
    date: "24 мая",
    weekday: "Пт",
    group: "Группа 24-А (Кат. В) • 18:30 — 20:00",
    time: "18:30 — 20:00",
    duration: "90 мин)",
    theme: "Тема 8: Сигналы регулировщика и светофора",
    auditorium: "Аудитория 204 «Главный корпус»",
    attendance: "26 курсантов",
    status: "planned",
  },
  {
    id: "4",
    date: "25 мая",
    weekday: "Сб",
    group: "Группа 24-С (Интенсив, кат. А) • 10:00 — 11:30",
    time: "10:00 — 11:30",
    duration: "90 мин)",
    theme: "Тема 4: Дорожные знаки особых предписаний",
    auditorium: "Аудитория 102 «Мотокласс»",
    attendance: "18 курсантов",
    status: "planned",
  },
];

export const TeacherSchedule = () => {
  const [activeTab, setActiveTab] = useState<string>("current");
  const [activeFilter, setActiveFilter] = useState<string>("all");
  const [selectedLesson, setSelectedLesson] = useState<TeacherScheduleLesson | null>(lessons[1]);

  return (
    <div className="flex flex-col lg:flex-row gap-5">
      <div className="flex-1">
        <TeacherScheduleList
          lessons={lessons}
          activeTab={activeTab}
          setActiveTab={setActiveTab}
          activeFilter={activeFilter}
          setActiveFilter={setActiveFilter}
          onSelectLesson={(lesson) => setSelectedLesson(lesson)}
          selectedLessonId={selectedLesson?.id ?? null}
        />
      </div>

      {selectedLesson ? (
        <div className="shrink-0">
          <LessonDetailPanel
            lesson={{
              date: selectedLesson.date,
              time: selectedLesson.time,
              duration: selectedLesson.duration,
              group: selectedLesson.group,
              auditorium: selectedLesson.auditorium,
              students: selectedLesson.attendance,
              format: "Очная лекция",
              topic: selectedLesson.theme,
              topicDescription:
                "Разбор спорных ситуаций: стоянка на краю проезжей части, действия знаке 3.27–3.30, табличке 8.24.",
              materials: [
                { name: "Презентация_Лекция12.pdf", size: "4.2 МБ" },
                { name: "Контрольный лист (20 вопросов)", size: "Тест" },
              ],
              controlValue: "5 на 25 в списке",
              studentsList: [
                { name: "Смирнов А. В.", present: true },
                { name: "Волков Д. А.", present: true },
                { name: "Морозов К. С.", present: false },
                { name: "Соколова А. П.", present: false },
                { name: "Кузнецов Д.", present: false },
              ],
            }}
            onExportJournal={() => {}}
            onEditTheme={() => {}}
            onTransfer={() => {}}
          />
        </div>
      ) : null}
    </div>
  );
};
