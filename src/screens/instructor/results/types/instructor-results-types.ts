export type DrivingResultStatus = "passed" | "completed" | "needsWork" | "pending";

export type DrivingResult = {
  id: string;
  date: string;
  student: string;
  group: string;
  contract: string;
  topic: string;
  location: string;
  status: DrivingResultStatus;
  time: string;
  comment: string;
};

export type ExamResultStatus = "passed" | "failed" | "expected";

export type ExamRegistryRow = {
  id: string;
  date: string;
  student: string;
  group: string;
  stage: string;
  location: string;
  status: ExamResultStatus;
  penalty: string;
  attempt: string;
  comment: string;
};
