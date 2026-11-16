"use client";
import { useState } from "react";

import { DashboardLessons } from "@/widgets/lessons";
import { DashboardStatistics } from "@/widgets/statistics";
import { lessons, TabsFiltersLessons } from "@/entities/lessons";
import { stats } from "@/entities/statistics/data/stats";
import { Container, TitlePage } from "shared/components";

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
    <Container>
      <div className="mx-auto max-w-350 space-y-5">
        <TitlePage eyebrow="Учётная карточка • Категория B" title="Расписание занятий" />

        <DashboardStatistics stats={stats} />

        <TabsFiltersLessons
          activeTab={activeTab}
          setActiveTab={setActiveTab}
          activeFilter={activeFilter}
          setActiveFilter={setActiveFilter}
        />

        <DashboardLessons filteredLessons={filteredLessons} />
      </div>
    </Container>
  );
};
