import { Card, CardContent, Progress } from "@/shared/components";

import type { StatsType } from "../types/statistics-type";
import type { FC } from "react";

export const StatisticCard: FC<StatsType> = ({
  description,
  footer,
  icon,
  title,
  value,
  progress,
}) => {
  const Icon = icon;
  return (
    <Card key={title} className="h-full">
      <CardContent className="space-y-3 p-4">
        <div className="flex items-center justify-between">
          <span className="text-xs font-medium uppercase tracking-wide text-muted-foreground">
            {title}
          </span>
          <Icon size={16} className="text-muted-foreground" />
        </div>

        <div className="flex items-center gap-2">
          <span className="text-2xl font-bold">{value}</span>
          <span className="text-xs text-muted-foreground">{description}</span>
        </div>

        {progress !== undefined ? (
          <div className="space-y-2">
            <div className="flex justify-between text-xs text-muted-foreground">
              <span>{footer}</span>
              <span>{progress}%</span>
            </div>
            <Progress value={progress} className="h-1.5" />
          </div>
        ) : (
          <p className="line-clamp-2 text-xs text-muted-foreground">{footer}</p>
        )}
      </CardContent>
    </Card>
  );
};
