export type EditUserProfileText = {
  blockTitle: string;
  editing: string;
  readonly: string;
  fields: {
    fullName: string;
    birthDate: string;
    phone: string;
    email: string;
    address: string;
    passport: string;
    medicalCert: string;
  };
  medicalValid: string;
  medicalExpiry: string;
  medicalRemaining: string;
};

export const editUserProfileValidationMessages = {
  fullName: "Укажите ФИО полностью",
  birthDate: "Укажите дату рождения",
  phone: "Некорректный номер телефона",
  email: "Некорректный email адрес",
  address: "Укажите адрес регистрации",
  passport: "Укажите паспортные данные",
  snils: "Укажите СНИЛС",
  medicalCert: "Укажите данные медосмотра",
} as const;
