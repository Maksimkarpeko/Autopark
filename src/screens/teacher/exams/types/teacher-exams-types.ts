export type ExamStudentStatus = "passed" | "failed" | "expected" | "absent";

export type ExamGaiStatus = "admitted" | "retake" | "inProgress" | "reserve";

export type ExamNoteTone = "default" | "danger" | "info";

export type ExamStudent = {
  id: string;
  index: string;
  name: string;
  note: string;
  noteTone: ExamNoteTone;
  ticket: string;
  errors: string;
  result: ExamStudentStatus;
  comment: string;
  gaiStatus: ExamGaiStatus;
};
