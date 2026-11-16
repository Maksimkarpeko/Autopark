import type { FC } from "react";
import type { PropsWithChildren } from "react";

type TitlePageProps = {
  eyebrow: string;
  title: string;
  subTitle?: string;
};

export const TitlePage: FC<PropsWithChildren<TitlePageProps>> = ({ eyebrow, subTitle, title }) => {
  return (
    <div>
      <div className="text-xs uppercase tracking-wider font-semibold text-slate-500 mb-1">
        {eyebrow}
      </div>
      <h1 className="text-2xl font-bold text-slate-900">{title}</h1>
      <p className="text-sm text-slate-500">{subTitle}</p>
    </div>
  );
};
