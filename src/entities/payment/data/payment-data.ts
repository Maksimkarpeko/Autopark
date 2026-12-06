import type { PaymentDetail, PaymentSummary, PaymentTransaction } from "../types/payment-types";

export const paymentSummary: PaymentSummary = {
  contractNumber: "АШ-842/24",
  contractDate: "15.02.2024",
  totalPrice: "1746 BYN",
  paidAmount: "1164 BYN",
  debtAmount: "582 BYN",
  category: "Категория «B» (МКПП)",
  hours: "56 акад. часов",
  paidStages: 2,
  totalStages: 3,
  progress: 67,
  nextPaymentDue: "До 25 мая 2024 г.",
};

export const paymentDetails: PaymentDetail[] = [
  {
    id: "order",
    label: "Порядок расчетов",
    title: "Беспроцентная рассрочка на 3 этапа",
    description: "Оплата без комиссии через банковские карты национальной платежной системы.",
  },
  {
    id: "payer",
    label: "Плательщик по договору",
    title: "Смирнов Алексей Владимирович",
    description: "Паспортные данные внесены в регистрационную карточку учебной части.",
  },
  {
    id: "requisites",
    label: "Официальные реквизиты",
    title: "ИНН 7701492100 / КПП 770101001",
    description: "Лицензия № 039842 от 12.11.2021",
    action: "Скачать скан договора с печатью",
  },
];

export const paymentTransactions: PaymentTransaction[] = [
  {
    id: 1,
    date: "15.02.2024",
    time: "11:24",
    transactionId: "TP-940218",
    purpose: "Оплата 1-го этапа обучения",
    purposeDetail: "Теоретический курс базовой подготовки",
    method: "МИР •• 4812",
    amount: "582 BYN",
    status: "paid",
  },
  {
    id: 2,
    date: "28.03.2024",
    time: "16:40",
    transactionId: "TP-981452",
    purpose: "Оплата 2-го этапа обучения",
    purposeDetail: "Практический курс вождения (Часть 1)",
    method: "Безналичный",
    amount: "582 BYN",
    status: "paid",
  },
  {
    id: 3,
    date: "25.05.2024",
    time: null,
    transactionId: null,
    purpose: "Оплата 3-го этапа обучения",
    purposeDetail: "Практический курс и внутренняя аттестация",
    method: "По графику договора",
    amount: "582 BYN",
    status: "pending",
  },
];
