"use client";
import { useState } from "react";

import { DashboardLessons } from "@/widgets/lessons";
import { DashboardStatistics } from "@/widgets/statistics";
import { lessons } from "@/entities/lessons";
import { stats } from "@/entities/statistics";
import { Card, CardContent, Container, TabsFilters, TitlePage } from "shared/components";

import { lessonPeriodFilters, lessonTypeFilters } from "../constants/schedule-filters";
import { schedulePageText } from "../constants/schedule-page-text";

export const UserSchedule = () => {
  const [activeTab, setActiveTab] = useState<string>("upcoming");
  const [activeFilter, setActiveFilter] = useState<string>("all");

  const filteredLessons = lessons.filter((lesson) => {
    const matchesType = activeFilter === "all" || lesson.type === activeFilter;

    const matchesTab =
      activeTab === "archive" ||
      (activeTab === "upcoming" && lesson.status === "scheduled") ||
      (activeTab === "past" && lesson.status === "completed");

    return matchesType && matchesTab;
  });

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <TitlePage eyebrow={schedulePageText.eyebrow} title={schedulePageText.title} />

        <DashboardStatistics stats={stats} />

        <Card>
          <CardContent className="flex flex-col justify-between gap-3 p-4 lg:flex-row lg:items-center">
            <TabsFilters
              activeItem={activeTab}
              items={lessonPeriodFilters}
              onChange={setActiveTab}
            />

            <div className="flex flex-wrap items-center gap-2">
              <span className="text-xs font-medium text-muted-foreground">
                {schedulePageText.typeFilterLabel}
              </span>

              <TabsFilters
                activeItem={activeFilter}
                items={lessonTypeFilters}
                onChange={setActiveFilter}
                variant="green"
              />
            </div>
          </CardContent>
        </Card>

        <DashboardLessons filteredLessons={filteredLessons} text={schedulePageText.lessons} />
      </div>
    </Container>
  );
};
