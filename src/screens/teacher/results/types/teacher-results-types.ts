export type ResultStatus = "passed" | "failed" | "expected";

export type GaiStatus = "confirmed" | "needsExam" | "pending";

export type StudentResult = {
  id: string;
  date: string;
  student: string;
  contract: string;
  group: string;
  checkType: string;
  topic: string;
  score: string;
  mistakes: string | null;
  status: ResultStatus;
  gaiStatus: GaiStatus;
};

export type Retake = {
  id: string;
  student: string;
  contract: string;
  group: string;
  topic: string;
  firstAttempt: string;
  retakeDate: string;
  status: string;
};
