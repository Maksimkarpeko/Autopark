export type PersonalData = {
  fullName: string;
  position: string;
  department: string;
  workPhone: string;
  corporateEmail: string;
};

export type QualificationData = {
  status: string;
  document: string;
  validUntil: string;
  signature: string;
};

export type TeacherProfileData = {
  personal: PersonalData;
  qualification: QualificationData;
};

export const teacherProfileData: TeacherProfileData = {
  personal: {
    fullName: "Смирнова Елена Викторовна",
    position: "Преподаватель высшей категории",
    department: "Кафедра теории ПДД / Филиал «Центральный»",
    workPhone: "+375 (29) 642-18-30",
    corporateEmail: "e.smirnova@autodrive-school.ru",
  },
  qualification: {
    status: "ДЕЙСТВИТЕЛЬНО",
    document: "Удостоверение преподавателя ПДД № 77-041298",
    validUntil: "до 18.11.2027",
    signature: "CERT-RU-8842-2024",
  },
};
