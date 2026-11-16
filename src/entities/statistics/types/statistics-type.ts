import type { LucideIcon } from "lucide-react";

export type StatsType = {
  title: string;
  value: string;
  description: string;
  icon: LucideIcon;
  footer: string;
  progress?: number;
};
