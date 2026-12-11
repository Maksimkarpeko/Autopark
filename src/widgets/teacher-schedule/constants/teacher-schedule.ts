import { teacherScheduleText } from "./teacher-schedule-text";

export const lessonPeriodFilters = [
  { id: "current", label: teacherScheduleText.currentWeek },
  { id: "next", label: teacherScheduleText.nextWeek },
];

export const lessonTypeFilters = [
  { id: "all", label: teacherScheduleText.allLessonTypes },
  { id: "theory", label: teacherScheduleText.lessonTypes.theory },
  { id: "practice", label: teacherScheduleText.lessonTypes.practice },
];
