export type InstructorLessonStatus = "Завершен" | "ПРОВЕДЕНО" | "ЗАПЛАНИРОВАНО" | "ОТМЕНЕНО";

export type InstructorLesson = {
  id: string;
  time: string;
  duration: string;
  status: InstructorLessonStatus;
  student: string;
  contract: string;
  group: string;
  car: string;
  location: string;
  topic: string;
  note?: string;
  day: string;
};

export type ActiveLesson = {
  number: string;
  date: string;
  student: string;
  group: string;
  contract: string;
  phone: string;
  progress: number;
  progressDetail: string;
  lessonNumber: string;
  remaining: string;
  car: string;
  plate: string;
  meetingPoint: string;
  route: string;
  topic: string;
  program: string;
  attendanceNote: string;
};
