import type { LessonResponse } from "@/entities/lessons";

export type ScheduleTab = "upcoming" | "past" | "all";
export type ScheduleLessonType = "all" | "theory" | "practice";

export type ScheduleDay = {
  date: string;
  lessons: LessonResponse[];
};

export type ScheduleResponse = {
  tab: ScheduleTab;
  type: ScheduleLessonType;
  days: ScheduleDay[];
};

export type ConductedStat = {
  lessons: number;
  theory: number;
  practice: number;
};

export type CourseProgress = {
  hoursDone: number;
  hoursTotal: number;
  percent: number;
};

export type AttendedStat = {
  lessons: number;
  percent: number;
};

export type MissedStat = {
  lessons: number;
  lastExcused: boolean | null;
  lastReason: string | null;
};

export type ScheduleSummary = {
  conducted: ConductedStat;
  course: CourseProgress;
  attended: AttendedStat;
  missed: MissedStat;
  nextLesson: LessonResponse | null;
};
