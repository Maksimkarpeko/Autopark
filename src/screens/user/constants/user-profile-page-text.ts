import { editUserProfileData } from "@/features/edit-user-profile";
import {
  userProfileDetailsData,
  userProfileDocumentData,
  userProfileDocumentFooterData,
} from "@/entities/user";

import type {
  UserProfileDetailsText,
  UserProfileDocumentFooterText,
  UserProfileDocumentText,
} from "@/entities/user";
import type { EditUserProfileText } from "@/features/edit-user-profile";

export const userProfilePageText = {
  actions: {
    edit: "Редактировать",
    save: "Сохранить",
  },
  details: {
    eyebrow: "Учётная карточка учащегося",
    title: "Персональные данные учащегося",
    subtitle: "Сведения из единого реестра учащихся автошколы и параметры договора на обучение",
    statusLabel: "Текущий статус",
    statusValue: "Активное обучение",
    progressTitle: "Прохождение программы",
  } satisfies UserProfileDetailsText,
  edit: {
    blockTitle: "Блок 1. Основные сведения учащегося",
    editing: "Режим редактирования",
    readonly: "только чтение",
    fields: {
      fullName: "Фамилия, имя, отчество",
      birthDate: "Дата рождения",
      phone: "Номер телефона",
      email: "Электронная почта",
      address: "Адрес регистрации по паспорту",
      passport: "Паспорт гражданина РФ",
      medicalCert: "Медицинская справка (форма № 003-В/у)",
    },
    medicalValid: "Действительна",
    medicalExpiry: "Срок действия: до 20.01.2025",
    medicalRemaining: "(осталось 8 месяцев)",
  } satisfies EditUserProfileText,
  document: {
    blockTitle: "Блок 2. Сведения об обучении и договоре",
    branch: "• Филиал «Сокол»",
    contractLabel: "Номер и дата договора",
    groupLabel: "Учебная группа",
    categoryLabel: "Категория транспортного средства",
    completionLabel: "Плановый срок завершения",
    theoryTeacherLabel: "Ведущий преподаватель теории",
    instructorLabel: "Инструктор по вождению",
    carNote: "Механическая трансмиссия, доп. педали сертифицированы",
  } satisfies UserProfileDocumentText,
  documentFooter: {
    areaLabel: "Учебная площадка",
    archiveLabel: "Электронный архив",
    archiveNote: "Все согласия на обработку ПДн получены",
  } satisfies UserProfileDocumentFooterText,
};

export const userProfilePageData = {
  details: userProfileDetailsData,
  edit: editUserProfileData,
  document: userProfileDocumentData,
  documentFooter: userProfileDocumentFooterData,
};
