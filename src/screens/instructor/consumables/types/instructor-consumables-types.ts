export type ConsumableSummary = {
  name: string;
  value: string;
  note: string;
  tone: "green" | "blue" | "amber" | "slate";
};

export type ConsumableRecord = {
  id: string;
  material: string;
  detail: string;
  amount: string;
  date: string;
  mileage: string;
  comment: string;
};
