import { StatisticCard } from "entities/statistics";

import type { StatsType } from "entities/statistics";
import type { FC } from "react";

type DashboardStatisticsProps = {
  stats: StatsType[];
};

export const DashboardStatistics: FC<DashboardStatisticsProps> = ({ stats }) => {
  return (
    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
      {stats.map((stat) => {
        const Icon = stat.icon;

        return (
          <StatisticCard
            key={stat.title}
            title={stat.title}
            value={stat.value}
            description={stat.description}
            icon={Icon}
            footer={stat.footer}
            progress={stat.progress}
          />
        );
      })}
    </div>
  );
};
