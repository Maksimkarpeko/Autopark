import { z } from "zod";

import { signUpText } from "@/features/auth";

export const signUpSchema = z.object({
  firstName: z
    .string()
    .trim()
    .min(1, signUpText.firstName.prompt)
    .min(2, signUpText.firstName.minLengthDetailed)
    .regex(/^[\p{L}]+(?:[ '-][\p{L}]+)*$/u, signUpText.firstName.invalid),

  lastName: z
    .string()
    .trim()
    .min(1, signUpText.lastName.prompt)
    .min(2, signUpText.lastName.minLengthDetailed)
    .regex(/^[\p{L}]+(?:[ '-][\p{L}]+)*$/u, signUpText.lastName.invalid),

  email: z.string().trim().min(1, signUpText.email.required).email(signUpText.email.invalid),

  password: z
    .string()
    .min(1, signUpText.password.required)
    .min(8, signUpText.password.minLength)
    .regex(/[a-zA-Zа-яА-ЯёЁ]/, signUpText.password.letter)
    .regex(/\d/, signUpText.password.digit),
});

export type SignUpFormValues = z.infer<typeof signUpSchema>;
