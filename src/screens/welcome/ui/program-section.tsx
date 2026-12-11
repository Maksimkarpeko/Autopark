import { ProgramCard, PROGRAMS } from "@/entities/program";

import { welcomePageText } from "../constants/welcome-page-text";

export const ProgramSection = () => {
  return (
    <section id="programs">
      <div className="mb-5 flex flex-wrap items-end justify-between gap-4">
        <div>
          <p className="text-[10px] font-semibold uppercase tracking-widest text-emerald-800">
            {welcomePageText.program.eyebrow}
          </p>
          <h2 className="mt-1 text-xl font-semibold tracking-tight">
            {welcomePageText.program.title}
          </h2>
        </div>

        <p className="max-w-md text-xs leading-5 text-slate-500">
          {welcomePageText.program.description}
        </p>
      </div>

      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {PROGRAMS.map((program) => {
          return <ProgramCard program={program} key={program.title} />;
        })}
      </div>
    </section>
  );
};
