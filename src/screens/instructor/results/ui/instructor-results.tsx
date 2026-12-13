"use client";
import { useState } from "react";

import { Container, TabsFilters, TitlePage } from "@/shared/components";

import { instructorResultsData } from "../constants/instructor-results-data";
import { instructorResultsPageText } from "../constants/instructor-results-page-text";

import { DrivingResultsTable } from "./driving-results-table";
import { ExamRegistryTable } from "./exam-registry-table";
import { InstructorResultsFilters } from "./instructor-results-filters";
import { InstructorResultsStats } from "./instructor-results-stats";

export const InstructorResults = () => {
  const text = instructorResultsPageText;
  const [search, setSearch] = useState<string>("");
  const [group, setGroup] = useState<string>(text.filters.allGroups);
  const [result, setResult] = useState<string>(text.filters.allResults);

  const tabs = [
    { id: "practice", label: `${text.tabs.practice} 48` },
    { id: "exam", label: `${text.tabs.exam} 2` },
  ];
  const [activeTab, setActiveTab] = useState<string>("practice");

  const filteredResults = instructorResultsData.drivingResults.filter((row) => {
    const query = search.trim().toLowerCase();
    const matchesSearch =
      query.length === 0 ||
      row.student.toLowerCase().includes(query) ||
      row.contract.toLowerCase().includes(query);
    const matchesGroup =
      group === text.filters.allGroups || row.group.includes(group.replace("Группа ", ""));
    const matchesResult =
      result === text.filters.allResults ||
      (result === "ЗАЧЁТ" && ["passed", "completed"].includes(row.status)) ||
      (result === "ТРЕБУЕТСЯ ДОРАБОТКА" && row.status === "needsWork") ||
      (result === "РЕЗУЛЬТАТ НЕ ВНЕСЁН" && row.status === "pending");

    return matchesSearch && matchesGroup && matchesResult;
  });

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <TitlePage eyebrow={text.eyebrow} title={text.title} />
          <TabsFilters
            activeItem={activeTab}
            items={tabs}
            onChange={setActiveTab}
            variant="white"
          />
        </div>

        <InstructorResultsStats />

        <InstructorResultsFilters
          search={search}
          onSearchChange={setSearch}
          group={group}
          onGroupChange={setGroup}
          result={result}
          onResultChange={setResult}
        />

        <DrivingResultsTable results={filteredResults} />
        <ExamRegistryTable rows={instructorResultsData.exams} />
      </div>
    </Container>
  );
};
