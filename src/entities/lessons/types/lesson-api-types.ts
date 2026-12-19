import type { RefResponse, VehicleRef } from "@/entities/common";
import type { GroupBrief } from "@/entities/group";

export type LessonKind = "theory" | "practice";
export type LessonStatus = "planned" | "done" | "cancelled";

export type LessonStaff = {
  name: string;
  shortName: string;
};

export type LessonVehicle = {
  model: string;
  plate: string;
};

export type LessonPlace = {
  name: string | null;
  address: string | null;
};

/** Карточка занятия в кабинете учащегося. */
export type LessonResponse = {
  id: number;
  kind: LessonKind;
  date: string;
  startTime: string;
  endTime: string;
  durationMinutes: number;
  /** Академические часы. */
  hours: number;
  topic: string;
  description: string | null;
  status: LessonStatus;
  attendance: "present" | "absent_excused" | "absent" | null;
  staff: LessonStaff | null;
  vehicle: LessonVehicle | null;
  place: LessonPlace;
};

/** Одна форма и для лекции, и для вождения: лишние поля игнорируются. */
export type LessonRequest = {
  groupId: number | null;
  /** Только администратор; по умолчанию преподаватель группы. */
  teacherId: number | null;
  studentId: number | null;
  /** Только администратор; по умолчанию инструктор учащегося. */
  instructorId: number | null;
  vehicleId: number | null;
  siteId: number | null;
  topic: string;
  description: string;
  date: string;
  startTime: string;
  endTime: string;
  /** Теория — аудитория; практика — сектор площадки. */
  location: string;
  address: string;
  format: string;
};

export type RescheduleRequest = {
  date: string;
  startTime: string;
  endTime: string;
};

export type LessonListQuery = {
  kind: LessonKind | "";
  from: string;
  to: string;
  status: LessonStatus | "";
  groupId: number;
  personId: number;
  studentId: number;
};

export type AttendanceCounts = {
  present: number;
  absent: number;
  excused: number;
  marked: number;
};

export type StaffLessonResponse = {
  id: number;
  kind: LessonKind;
  date: string;
  startTime: string;
  endTime: string;
  durationMinutes: number;
  hours: number;
  topic: string;
  description: string | null;
  status: LessonStatus;
  format: string | null;
  place: LessonPlace;
  group: GroupBrief | null;
  staff: RefResponse | null;
  student: RefResponse | null;
  vehicle: VehicleRef | null;
  site: RefResponse | null;
  attendance: AttendanceCounts;
  journalFilled: boolean;
};

export type LessonListResponse = {
  from: string;
  to: string;
  total: number;
  items: StaffLessonResponse[];
};

export type WorkloadResponse = {
  from: string;
  to: string;
  lessons: number;
  plannedHours: number;
  doneHours: number;
  plannedMinutes: number;
  doneMinutes: number;
  normHours: number;
  loadPercent: number;
};
