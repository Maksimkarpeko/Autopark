"use client";
import { LogOut, UserRound } from "lucide-react";
import { useRouter } from "next/navigation";

import { Avatar, AvatarFallback, AvatarImage } from "@/shared/components/ui/avatar";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/shared/components/ui/dropdown-menu";
import { logOut } from "@/shared/utils/log-out";

import { userBadgeText } from "../constants/user-badge-text";

type UserBadgeProps = {
  name: string;
  role: string;
  avatarUrl?: string;
  profileHref?: string;
};

export const UserBadge = ({
  name,
  role,
  avatarUrl,
  profileHref = "/user-profile",
}: UserBadgeProps) => {
  const navigate = useRouter();

  const HandelLogOut = async () => {
    await logOut();
    return navigate.push("/");
  };

  return (
    <div className="flex items-center gap-3">
      <div className="flex flex-col items-end">
        <span className="text-lg font-semibold text-slate-900">{name}</span>

        <span className="text-sm text-muted-foreground">{role}</span>
      </div>
      <DropdownMenu>
        <DropdownMenuTrigger>
          <Avatar className="size-12 border-primary cursor-pointer border-2 ">
            <AvatarImage src={avatarUrl} alt={name} />
            <AvatarFallback>
              {name
                .split(" ")
                .map((part) => part[0])
                .slice(0, 2)
                .join("")}
            </AvatarFallback>
          </Avatar>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-44">
          <DropdownMenuItem onClick={() => navigate.push(profileHref)} className={"cursor-pointer"}>
            <div className={"flex gap-1.5"}>
              <div>
                <UserRound className="mr-2 size-4" />
              </div>
              <p className="block">{userBadgeText.profile}</p>
            </div>
          </DropdownMenuItem>

          <DropdownMenuItem className="cursor-pointer" onClick={HandelLogOut}>
            <LogOut className="mr-2 size-4" />
            {userBadgeText.logout}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  );
};
