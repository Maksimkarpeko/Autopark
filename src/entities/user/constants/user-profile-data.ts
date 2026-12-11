const fullName = "Смирнов Алексей Владимирович";
const contractNumber = "АШ-842/24";
const groupNumber = "24-В";
const transmission = "МКПП";

export type UserProfileDetailsData = {
  fullName: string;
  courseInfo: string;
  group: string;
  transmission: string;
  validUntil: string;
  progressPercent: number;
  theory: string;
  driving: string;
};

export type UserProfileDocumentData = {
  contract: string;
  group: string;
  category: string;
  completion: string;
  theoryTeacher: string;
  classroom: string;
  instructor: string;
  experience: string;
  carModel: string;
  carPlate: string;
};

export type UserProfileDocumentFooterData = {
  areaName: string;
  areaAddress: string;
  archiveName: string;
};

export const userProfileDetailsData: UserProfileDetailsData = {
  fullName,
  courseInfo: `Курсант филиала «Сокол» • Договор ${contractNumber}`,
  group: `Группа ${groupNumber}`,
  transmission,
  validUntil: "До 15.06.2024",
  progressPercent: 68,
  theory: "Теория: 92/134 ч.",
  driving: "Вождение: 38/56 ч.",
};

export const userProfileDocumentData: UserProfileDocumentData = {
  contract: `${contractNumber} от 15 февраля 2024 г.`,
  group: `№ ${groupNumber} (вечерняя форма)`,
  category: `«В» (легковые автомобили, ${transmission})`,
  completion: "15 июня 2024 г.",
  theoryTeacher: "Смирнова Е. В.",
  classroom: "Каб. 204",
  instructor: "Ковалёв С. Н.",
  experience: "Стаж 12 лет",
  carModel: "Hyundai Solaris",
  carPlate: "о 742 вв 777",
};

export const userProfileDocumentFooterData: UserProfileDocumentFooterData = {
  areaName: "Автодром «Северный»",
  areaAddress: "г. Гомель, ул. Речицкий просп. 11",
  archiveName: "Пакет документов № 842",
};
