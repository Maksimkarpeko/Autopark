"use client";

import { cn } from "cn";
import { GraduationCap, LockKeyhole } from "lucide-react";
import { useRouter } from "next/navigation";

import type { FC } from "react";

import { APP_TEXT } from "../../constants/app-text";

import { Button } from "./button";

type AuthActionsProps = {
  classname?: string;
};

export const AuthActions: FC<AuthActionsProps> = ({ classname }) => {
  const route = useRouter();

  const onClickSignIn = () => {
    route.push("/login");
  };

  const onClickSignUp = () => {
    route.push("/registration");
  };
  return (
    <div className={cn("flex flex-col gap-5 lg:flex-row", classname)}>
      <Button onClick={onClickSignUp} className="bg-primary-800 text-white hover:bg-primary-900">
        <GraduationCap className="mr-2 h-4 w-4" />
        {APP_TEXT.authActions.signUp}
      </Button>

      <Button onClick={onClickSignIn} variant="secondary" className="bg-[#eceeff]">
        <LockKeyhole className="mr-2 h-4 w-4" />
        {APP_TEXT.authActions.signIn}
      </Button>
    </div>
  );
};
