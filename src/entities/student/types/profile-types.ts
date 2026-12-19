import type { StudentStatus } from "./student-types";

export type ProfileCard = {
  fullName: string;
  branch: string | null;
  contractNumber: string | null;
  group: string | null;
  transmission: "manual" | "auto" | null;
  status: StudentStatus;
  plannedEndDate: string | null;
};

export type ProfileProgress = {
  percent: number;
  theoryDone: number;
  theoryTotal: number;
  drivingDone: number;
  drivingTotal: number;
};

export type MedicalStatus = "valid" | "expiring" | "expired" | "unknown";

export type MedicalInfo = {
  number: string;
  issuedAt: string | null;
  validUntil: string | null;
  status: MedicalStatus;
  monthsLeft: number;
};

export type ProfilePersonal = {
  fullName: string;
  birthDate: string | null;
  age: number | null;
  phone: string | null;
  email: string | null;
  address: string | null;
  passport: string | null;
  medical: MedicalInfo | null;
};

export type ContractInfo = {
  number: string;
  date: string | null;
};

export type GroupInfo = {
  name: string;
  form: "day" | "evening" | null;
};

export type TeacherInfo = {
  name: string;
  room: string | null;
};

export type InstructorInfo = {
  name: string;
  experienceYears: number | null;
};

export type VehicleInfo = {
  model: string;
  plate: string;
  transmission: "manual" | "auto" | null;
  note: string | null;
};

export type SiteInfo = {
  name: string;
  address: string | null;
};

export type ArchiveInfo = {
  packageNumber: string | null;
  consentsReceived: boolean;
};

export type ProfileTraining = {
  contract: ContractInfo | null;
  group: GroupInfo | null;
  category: string | null;
  plannedEndDate: string | null;
  teacher: TeacherInfo | null;
  instructor: InstructorInfo | null;
  vehicle: VehicleInfo | null;
  site: SiteInfo | null;
  archive: ArchiveInfo | null;
};


export type StudentProfileResponse = {
  card: ProfileCard;
  progress: ProfileProgress;
  personal: ProfilePersonal;
  training: ProfileTraining;
};
