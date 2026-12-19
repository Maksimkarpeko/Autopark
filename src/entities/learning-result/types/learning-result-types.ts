export type ResultOutcome = "passed" | "failed" | "pending";
export type ResultKind = "theory" | "practice" | "exam";

export type ResultRequest = {
  studentId: number;
  kind: "theory" | "practice";
  lessonId: number;
  date: string;
  title: string;
  subtitle: string;
  outcome: ResultOutcome;
  grade: string;
  comment: string;
};

export type ResultResponse = {
  id: number;
  studentId: number;
  studentName: string;
  kind: "theory" | "practice";
  lessonId: number | null;
  date: string;
  title: string;
  subtitle: string | null;
  outcome: ResultOutcome;
  grade: string | null;
  comment: string | null;
  recordedAt: string | null;
};

export type ResultListQuery = {
  studentId: number;
  kind: "theory" | "practice" | "";
  from: string;
  to: string;
  page: number;
  pageSize: number;
};

export type ResultListResponse = {
  items: ResultResponse[];
  total: number;
  page: number;
  pageSize: number;
};


export type ResultItem = {
  date: string;
  kind: ResultKind;
  title: string;
  subtitle: string | null;
  outcome: ResultOutcome;
  grade: string | null;
  comment: string | null;
};

export type ResultsSummary = {
  total: number;
  passed: number;
  failed: number;
  pending: number;
};

export type ResultsResponse = {
  type: "all" | ResultKind;
  summary: ResultsSummary;
  updatedAt: string | null;
  items: ResultItem[];
};
