import { userProfileDetailsData } from "@/entities/user";

export type EditUserProfileData = {
  fullName: string;
  birthDate: string;
  phone: string;
  email: string;
  address: string;
  passport: string;
  medicalCert: string;
};

export const editUserProfileData: EditUserProfileData = {
  fullName: userProfileDetailsData.fullName,
  birthDate: "14 мая 2004 г. (20 лет)",
  phone: "+375 (29) 482-19-05",
  email: "a.smirnov2004@example.com",
  address: "г. Гомель, ул. Федюнинского, д. 9",
  passport: "Серия 4518 № 918274, выдан РВД по г. Гомель",
  medicalCert: "№ МС-48192 от 20.01.2024",
};
