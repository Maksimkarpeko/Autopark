"use client";
import { cn } from "cn";

import { Tabs, TabsList, TabsTrigger } from "./tabs";

export type TabsFilterItem = {
  id: string;
  label: string;
};

export type TabsFiltersVariant = "default" | "green" | "white";

const listVariantClasses: Record<TabsFiltersVariant, string> = {
  default: "",
  green: "bg-transparent p-0 gap-2",
  white: "bg-transparent p-0 gap-1",
};

const activeVariantClasses: Record<TabsFiltersVariant, string> = {
  default: "",
  green: "bg-primary-800! text-white! hover:bg-primary-800! hover:text-white!",
  white: "border border-slate-200 bg-white text-slate-900 shadow-sm",
};

const inactiveVariantClasses: Record<TabsFiltersVariant, string> = {
  default: "",
  green: "bg-secondary text-secondary-foreground hover:bg-secondary/70",
  white: "text-slate-500",
};

type TabsFiltersProps = {
  items: TabsFilterItem[];
  activeItem: string;
  onChange: (id: string) => void;
  variant?: TabsFiltersVariant;
};

export const TabsFilters = ({
  activeItem,
  items,
  onChange,
  variant = "default",
}: TabsFiltersProps) => {
  return (
    <Tabs value={activeItem} onValueChange={onChange}>
      <TabsList className={cn("h-auto flex-wrap", listVariantClasses[variant])}>
        {items.map((item) => {
          const isActive = activeItem === item.id;

          return (
            <TabsTrigger
              key={item.id}
              value={item.id}
              className={cn(
                isActive ? activeVariantClasses[variant] : inactiveVariantClasses[variant],
              )}
            >
              {item.label}
            </TabsTrigger>
          );
        })}
      </TabsList>
    </Tabs>
  );
};
