import z from "zod";

import { editUserProfileValidationMessages } from "../constants/edit-user-profile-text";

export const userProfileSchema = z.object({
  fullName: z.string().min(2, editUserProfileValidationMessages.fullName),
  birthDate: z.string().min(1, editUserProfileValidationMessages.birthDate),
  phone: z.string().min(7, editUserProfileValidationMessages.phone),
  email: z.string().email(editUserProfileValidationMessages.email),
  address: z.string().min(5, editUserProfileValidationMessages.address),
  passport: z.string().min(5, editUserProfileValidationMessages.passport),
  snils: z.string().min(5, editUserProfileValidationMessages.snils),
  medicalCert: z.string().min(3, editUserProfileValidationMessages.medicalCert),
});

export type UserProfileFormValues = z.infer<typeof userProfileSchema>;
