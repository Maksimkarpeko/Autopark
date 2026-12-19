export type AttendanceStatus = "present" | "absent_excused" | "absent";

export type AttendanceMark = {
  studentId: number;
  status: AttendanceStatus;
  reason: string;
  comment: string;
};

export type AttendanceRequest = {
  items: AttendanceMark[];
};

export type AttendanceItem = {
  studentId: number;
  studentName: string;
  status: AttendanceStatus;
  reason: string | null;
  comment: string | null;
  markedAt: string | null;
};

export type AttendanceListResponse = {
  lessonId: number;
  kind: "theory" | "practice";
  items: AttendanceItem[];
};
