export type ExamPillTone = "amber" | "blue" | "emerald" | "neutral";

export type ExamDetailId = "schedule" | "place" | "rules" | "chair";

export type ExamLocationId = "classroom" | "autodrome" | "trafficInspection";

export type ExamAccessStatus = "expected" | "expectedApproval";

export type ExamResultStatus = "passed" | "expected";

export type ExamResultType = "theory" | "practice" | "exam";

export type ExamDetail = {
  id: ExamDetailId;
  label: string;
  value: string;
  note: string;
};

export type UpcomingExam = {
  badge: string;
  stage: string;
  status: string;
  title: string;
  description: string;
  requirement: string;
  printAction: string;
  testAction: string;
  details: ExamDetail[];
};

export type ExamSession = {
  id: number;
  date: string;
  time: string;
  title: string;
  description: string;
  tag: string | null;
  locationId: ExamLocationId;
  location: string;
  locationDetail: string;
  status: ExamAccessStatus;
};

export type ExamResult = {
  id: number;
  date: string;
  type: ExamResultType;
  title: string;
  topic: string;
  status: ExamResultStatus;
  score: string;
  comment: string;
};

export type ExamResultsSummary = {
  total: number;
  passed: number;
  pending: number;
};
