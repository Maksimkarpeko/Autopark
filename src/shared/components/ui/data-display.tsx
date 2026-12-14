import { cn } from "cn";
import { Calendar, ChevronDown, Search } from "lucide-react";

import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

import { Badge } from "./badge";
import { Button } from "./button";
import { Card, CardContent } from "./card";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "./dropdown-menu";
import { Input } from "./input";
import { Progress } from "./progress";

export type StatusTone = "default" | "success" | "warning" | "danger" | "info" | "primary";

const statValueTone: Record<StatusTone, string> = {
  default: "text-slate-900",
  success: "text-emerald-700",
  warning: "text-amber-700",
  danger: "text-rose-700",
  info: "text-blue-700",
  primary: "text-emerald-800",
};

const statIconTone: Record<StatusTone, string> = {
  default: "text-slate-400",
  success: "text-emerald-600",
  warning: "text-amber-600",
  danger: "text-rose-600",
  info: "text-blue-600",
  primary: "text-emerald-700",
};

export type StatCardProps = {
  label: string;
  value: ReactNode;
  note?: string;
  title?: ReactNode;
  icon?: LucideIcon;
  tone?: StatusTone;
  change?: string;
  progress?: number;
  className?: string;
};

export function StatCard({
  change,
  className,
  icon,
  label,
  note,
  progress,
  title,
  tone = "default",
  value,
}: StatCardProps) {
  const Icon = icon;
  return (
    <Card className={cn("border-slate-200", className)}>
      <CardContent className="flex items-start justify-between gap-3 p-4">
        <div className="min-w-0">
          <p className="text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
            {label}
          </p>
          {title ? <p className="mt-1 text-sm font-semibold text-slate-900">{title}</p> : null}
          <div className="mt-2 flex flex-wrap items-end gap-2">
            <span className={cn("text-2xl font-bold", statValueTone[tone])}>{value}</span>
            {change ? (
              <span className="mb-1 text-xs font-semibold text-emerald-700">{change}</span>
            ) : null}
          </div>
          {note ? <p className="text-xs text-slate-500">{note}</p> : null}
          {progress !== undefined ? <Progress value={progress} className="mt-2 h-1.5" /> : null}
        </div>
        {Icon ? <Icon size={17} className={cn("shrink-0", statIconTone[tone])} /> : null}
      </CardContent>
    </Card>
  );
}

export type FilterSelectProps = {
  value: string;
  options: string[];
  onChange: (value: string) => void;
  icon?: LucideIcon;
  align?: "start" | "end";
  className?: string;
};

export function FilterSelect({
  align = "start",
  className,
  icon,
  onChange,
  options,
  value,
}: FilterSelectProps) {
  const Icon = icon;
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            type="button"
            variant="outline"
            size="sm"
            className={cn("justify-between gap-2", className)}
          />
        }
      >
        {Icon ? <Icon size={14} /> : null}
        {value}
        <ChevronDown size={14} />
      </DropdownMenuTrigger>

      <DropdownMenuContent align={align} className="w-56">
        {options.map((option) => (
          <DropdownMenuItem key={option} onClick={() => onChange(option)}>
            {option}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

export type SearchFieldProps = {
  value: string;
  onChange: (value: string) => void;
  placeholder: string;
  className?: string;
};

export function SearchField({ className, onChange, placeholder, value }: SearchFieldProps) {
  return (
    <div className={cn("relative", className)}>
      <Search size={15} className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
      <Input
        value={value}
        onChange={(event) => onChange(event.target.value)}
        placeholder={placeholder}
        className="pl-9"
      />
    </div>
  );
}

export type DateFieldProps = {
  value: string;
  className?: string;
};

export function DateField({ className, value }: DateFieldProps) {
  return (
    <div className={cn("relative", className)}>
      <Calendar size={15} className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" />
      <Input readOnly value={value} className="pl-9" />
    </div>
  );
}

export type InfoRowProps = {
  label: ReactNode;
  value: ReactNode;
  trailing?: ReactNode;
  accent?: boolean;
  className?: string;
};

export function InfoRow({ accent, className, label, trailing, value }: InfoRowProps) {
  return (
    <div
      className={cn(
        "flex flex-wrap items-center gap-x-6 gap-y-1 border-b border-slate-100 py-3 last:border-b-0",
        className,
      )}
    >
      <span className="w-56 shrink-0 text-xs text-slate-500">{label}</span>
      <span className={cn("text-sm text-slate-900", accent && "text-emerald-700")}>{value}</span>
      {trailing ? <span className="ml-auto text-slate-400">{trailing}</span> : null}
    </div>
  );
}

export type InfoNoteProps = {
  children: ReactNode;
  icon?: LucideIcon;
  title?: string;
  tone?: StatusTone;
  className?: string;
};

export function InfoNote({ children, className, icon, title, tone = "default" }: InfoNoteProps) {
  const Icon = icon;
  return (
    <div
      className={cn(
        "flex items-start gap-2 rounded-lg border border-slate-200 bg-[#f4f4fc] px-4 py-3 text-xs leading-5 text-slate-600",
        className,
      )}
    >
      {Icon ? <Icon size={15} className={cn("mt-0.5 shrink-0", statIconTone[tone])} /> : null}
      <div>
        {title ? <p className="font-semibold text-slate-900">{title}</p> : null}
        {children}
      </div>
    </div>
  );
}

const badgeToneClasses: Record<StatusTone, string> = {
  default: "bg-slate-100 text-slate-600",
  success: "bg-emerald-100 text-emerald-800",
  warning: "bg-amber-100 text-amber-800",
  danger: "bg-rose-100 text-rose-700",
  info: "bg-blue-100 text-blue-800",
  primary: "bg-emerald-800 text-white",
};

export type StatusBadgeProps = {
  children: ReactNode;
  tone?: StatusTone;
  dot?: boolean;
  className?: string;
};

export function StatusBadge({
  children,
  className,
  dot = false,
  tone = "default",
}: StatusBadgeProps) {
  return (
    <Badge
      variant="secondary"
      className={cn("h-auto gap-1.5 px-2 py-1 font-semibold", badgeToneClasses[tone], className)}
    >
      {dot ? <span className="size-1.5 rounded-full bg-current" /> : null}
      {children}
    </Badge>
  );
}

export function TableHeadCell({ children }: { children: ReactNode }) {
  return (
    <th className="px-4 py-2.5 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
      {children}
    </th>
  );
}
