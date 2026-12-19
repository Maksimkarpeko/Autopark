export type ExamResultOutcome = "passed" | "failed";

export type ExamResultRequest = {
  studentId: number;
  outcome: ExamResultOutcome;
  score: string;
  comment: string;
};

export type ExamResultResponse = {
  id: number;
  examId: number;
  studentId: number;
  studentName: string;
  attemptNo: number;
  outcome: ExamResultOutcome;
  score: string | null;
  comment: string | null;
  recordedAt: string | null;
};

export type ExamResultListResponse = {
  examId: number;
  items: ExamResultResponse[];
};
