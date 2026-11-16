import { cn } from "cn";

import type { FC, PropsWithChildren } from "react";

type ContainerProps = {
  className?: string;
};

export const Container: FC<PropsWithChildren<ContainerProps>> = ({ children, className }) => {
  return (
    <div
      className={cn(
        "max-w-5xl mx-auto p-6 space-y-6 min-h-screen text-slate-800",
        className,
      )}
    >
      {children}
    </div>
  );
};
