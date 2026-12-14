export type ConsumptionSummary = {
  name: string;
  value: string;
  note: string;
  tone: "green" | "amber" | "blue" | "slate";
};

export type ConsumptionEntry = {
  id: string;
  date: string;
  vehicle: string;
  plate: string;
  responsible: string;
  material: string;
  amount: string;
  mileage: string;
  comment: string;
};
