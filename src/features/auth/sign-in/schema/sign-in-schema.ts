import { z } from "zod";

import { signInText } from "@/features/auth";

export const signInSchema = z.object({
  email: z.string().trim().min(1, signInText.email.required).email(signInText.email.invalid),

  password: z.string().min(1, signInText.password.required),

  remember: z.boolean(),
});

export type SignInFormValues = z.infer<typeof signInSchema>;
