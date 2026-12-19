export type {
  Transmission,
  VehicleListQuery,
  VehiclePage,
  VehicleRef,
  VehicleRequest,
  VehicleResponse,
  VehicleStatus,
  VehicleStatusRequest,
  VehicleUtilizationItem,
  VehicleUtilizationResponse,
} from "./types/vehicle-types";

export {
  listVehicles,
  getVehicle,
  createVehicle,
  updateVehicle,
  setVehicleStatus,
  retireVehicle,
  getUtilization,
} from "./api/vehicle-api";

export { useVehicleStore } from "./model/vehicle-store";
