import type { PaymentStatus, PaymentStatusTone } from "../types/payment-types";

type StatusMeta = {
  label: string;
  tone: PaymentStatusTone;
};

export const paymentStatusMeta: Record<PaymentStatus, StatusMeta> = {
  paid: { label: "Зачислен", tone: "emerald" },
  pending: { label: "Ожидает оплаты", tone: "amber" },
};

export const paymentToneClasses: Record<PaymentStatusTone, string> = {
  amber: "bg-amber-100 text-amber-800",
  emerald: "bg-emerald-100 text-emerald-800",
};
