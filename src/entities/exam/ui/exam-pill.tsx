import { cn } from "cn";

import { Badge } from "@/shared/components";

import type { ExamPillTone } from "../types/exam-types";
import type { LucideIcon } from "lucide-react";

const pillToneClasses: Record<ExamPillTone, string> = {
  amber: "bg-amber-100 text-amber-800",
  blue: "bg-slate-100 text-slate-600",
  emerald: "bg-emerald-100 text-emerald-800",
  neutral: "border border-slate-200 bg-white text-slate-500",
};

type ExamPillMarker = "dot" | LucideIcon;

type ExamPillProps = {
  label: string;
  tone: ExamPillTone;
  marker?: ExamPillMarker;
};

export const ExamPill = ({ label, tone, marker }: ExamPillProps) => {
  const isDot = marker === "dot";
  const Icon = isDot ? null : marker;

  return (
    <Badge
      variant="secondary"
      className={cn(
        "h-auto px-2 py-1 font-semibold uppercase",
        isDot && "gap-1.5",
        pillToneClasses[tone],
      )}
    >
      {Icon ? <Icon /> : null}
      {isDot ? <span className="size-1.5 rounded-full bg-current" /> : null}
      {label}
    </Badge>
  );
};
