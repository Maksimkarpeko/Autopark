export type Lesson = {
  id: number;
  date: string;
  time: string;
  duration: string;
  type: "practice" | "theory";
  status: "scheduled" | "completed";
  title: string;
  teacher: string;
  location: string;
  action: string;
};

export type LessonsText = {
  practice: string;
  theory: string;
  completed: string;
  scheduled: string;
  protocol: string;
  details: string;
  emptyTitle: string;
  emptyHint: string;
};
