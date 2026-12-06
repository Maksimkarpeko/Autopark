export type PaymentStatus = "paid" | "pending";

export type PaymentStatusTone = "amber" | "emerald";

export type PaymentDetailId = "order" | "payer" | "requisites";

export type PaymentSummary = {
  contractNumber: string;
  contractDate: string;
  totalPrice: string;
  paidAmount: string;
  debtAmount: string;
  category: string;
  hours: string;
  paidStages: number;
  totalStages: number;
  progress: number;
  nextPaymentDue: string;
};

export type PaymentDetail = {
  id: PaymentDetailId;
  label: string;
  title: string;
  description: string;
  action?: string;
};

export type PaymentTransaction = {
  id: number;
  date: string;
  time: string | null;
  transactionId: string | null;
  purpose: string;
  purposeDetail: string;
  method: string;
  amount: string;
  status: PaymentStatus;
};
