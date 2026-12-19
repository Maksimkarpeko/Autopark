import type { Page, RefResponse } from "@/entities/common";

export type GroupCategory = "A" | "B" | "C" | "D";
export type StudyForm = "day" | "evening" | "weekend";
export type GroupStatus = "studying" | "exam_prep" | "finished";

export type GroupRequest = {
  name: string;
  branch: string;
  category: GroupCategory;
  studyForm: StudyForm;
  status: GroupStatus;
  startDate: string;
  plannedEndDate: string;
  theoryHoursTotal: number;
  drivingHoursTotal: number;
  teacherId: number | null;
  siteId: number | null;
};

export type GroupListQuery = {
  search: string;
  status: GroupStatus | "";
  teacherId: number;
  page: number;
  pageSize: number;
};

export type GroupProgress = {
  theoryHoursDone: number;
  theoryHoursTotal: number;
  theoryPercent: number;
};

export type GroupResponse = {
  id: number;
  name: string;
  branch: string | null;
  category: GroupCategory;
  studyForm: StudyForm;
  status: GroupStatus;
  startDate: string;
  plannedEndDate: string | null;
  theoryHoursTotal: number;
  drivingHoursTotal: number;
  teacher: RefResponse | null;
  site: RefResponse | null;
  studentsCount: number;
  progress: GroupProgress;
  avgAttendance: number | null;
};

export type GroupPage = Page<GroupResponse>;


export type GroupBrief = {
  id: number;
  name: string;
  category: GroupCategory;
  studentsCount: number;
};
