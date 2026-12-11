export type TeacherLessonStatus = "conducted" | "planned" | "today";

export type TeacherLessonCardProps = {
  id: string;
  date: string;
  weekday: string;
  group: string;
  time: string;
  duration: string;
  theme: string;
  auditorium: string;
  attendance: string;
  status: TeacherLessonStatus;
  isFocused?: boolean;
  onClick?: () => void;
};
