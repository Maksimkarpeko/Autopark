export type VehicleStatus = "На линии" | "Плановое ТО" | "В ремонте";

export type Vehicle = {
  id: string;
  model: string;
  plate: string;
  category: string;
  transmission: string;
  mileage: string;
  instructor: string;
  nextService: string;
  status: VehicleStatus;
};
