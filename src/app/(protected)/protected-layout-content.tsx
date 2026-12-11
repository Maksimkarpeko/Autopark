import { cookies } from "next/headers";

import { Header, HeaderSideBar } from "@/widgets/header";

import type { UserRole } from "@/shared/config";
import type { FC, PropsWithChildren } from "react";

export const ProtectedLayoutContent: FC<PropsWithChildren> = async ({ children }) => {
  const cookiesStore = await cookies();
  const role = cookiesStore.get("token")?.value as UserRole;
  return (
    <>
      <Header />

      <div className="flex flex-1 min-h-0 overflow-hidden">
        <HeaderSideBar role={role} />

        <main className="flex-1 min-w-0 min-h-0 overflow-y-auto bg-[#f3f5fc]">{children}</main>
      </div>
    </>
  );
};
