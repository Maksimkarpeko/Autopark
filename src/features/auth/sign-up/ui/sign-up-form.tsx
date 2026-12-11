"use client";
import { ArrowRight, LockKeyhole, Mail, User } from "lucide-react";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";

import { signUpText } from "@/features/auth";
import { Label, Button, Input } from "@/shared/components";

import type { SignUpFormValues } from "../schema/sign-up-schema";

import { mockAuth } from "../../api/mock-auth";

export const SignUpForm = () => {
  const route = useRouter();
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<SignUpFormValues>({
    mode: "onChange",
    defaultValues: {
      firstName: "",
      lastName: "",
      email: "",
      password: "",
    },
  });

  const onRegistrationSubmit = async (data: SignUpFormValues) => {
    console.log("Registration:", data);
    await mockAuth("User");
    route.push("/user-profile");
    // TODO: API request for registration
  };

  return (
    <form onSubmit={handleSubmit(onRegistrationSubmit)} noValidate className="space-y-5">
      <div className="space-y-2">
        <Label htmlFor="firstName">{signUpText.firstName.label}</Label>

        <div className="relative">
          <User className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />

          <Input
            id="firstName"
            placeholder={signUpText.firstName.prompt}
            autoComplete="given-name"
            aria-invalid={!!errors.firstName}
            className="pl-10"
            {...register("firstName", {
              required: signUpText.firstName.prompt,
              minLength: {
                value: 2,
                message: signUpText.firstName.minLength,
              },
            })}
          />
        </div>

        {errors.firstName && <p className="text-xs text-red-500">{errors.firstName.message}</p>}
      </div>

      <div className="space-y-2">
        <Label htmlFor="lastName">{signUpText.lastName.label}</Label>

        <div className="relative">
          <User className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />

          <Input
            id="lastName"
            placeholder={signUpText.lastName.prompt}
            autoComplete="family-name"
            aria-invalid={!!errors.lastName}
            className="pl-10"
            {...register("lastName", {
              required: signUpText.lastName.prompt,
              minLength: {
                value: 2,
                message: signUpText.lastName.minLength,
              },
            })}
          />
        </div>

        {errors.lastName && <p className="text-xs text-red-500">{errors.lastName.message}</p>}
      </div>

      <div className="space-y-2">
        <Label htmlFor="email">{signUpText.email.label}</Label>

        <div className="relative">
          <Mail className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />

          <Input
            id="email"
            type="email"
            placeholder={signUpText.email.placeholder}
            autoComplete="email"
            aria-invalid={!!errors.email}
            className="pl-10"
            {...register("email", {
              required: signUpText.email.required,
              pattern: {
                value: /^[^\s@]+@[^\s@]+\.[^\s@]+$/,
                message: signUpText.email.invalid,
              },
            })}
          />
        </div>

        {errors.email && <p className="text-xs text-red-500">{errors.email.message}</p>}
      </div>

      <div className="space-y-2">
        <Label htmlFor="password">{signUpText.password.label}</Label>

        <div className="relative">
          <LockKeyhole className="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400" />

          <Input
            id="password"
            type="password"
            placeholder={signUpText.password.placeholder}
            autoComplete="new-password"
            aria-invalid={!!errors.password}
            className="pl-10"
            {...register("password", {
              required: signUpText.password.required,
              minLength: {
                value: 8,
                message: signUpText.password.minLength,
              },
            })}
          />
        </div>

        {errors.password && <p className="text-xs text-red-500">{errors.password.message}</p>}

        <p className="text-xs text-slate-500">{signUpText.password.hint}</p>
      </div>

      <Button
        type="submit"
        disabled={isSubmitting}
        className="h-11 w-full bg-primary-800 text-white hover:bg-primary-900"
      >
        {isSubmitting ? signUpText.submit.pending : signUpText.submit.action}

        {!isSubmitting && <ArrowRight className="ml-2 h-4 w-4" />}
      </Button>
    </form>
  );
};
