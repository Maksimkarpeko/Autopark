export type TeacherScheduleLesson = {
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
