"use client";
import { Download, SquarePen } from "lucide-react";
import { useState } from "react";

import { Button, Container, TabsFilters, TitlePage } from "@/shared/components";

import { teacherResultsData } from "../constants/teacher-results-data";
import { teacherResultsPageText } from "../constants/teacher-results-page-text";

import { ResultsFilters } from "./results-filters";
import { ResultsTable } from "./results-table";
import { RetakesTable } from "./retakes-table";
import { SummaryCards } from "./summary-cards";

type TeacherResultsProps = {
  initialTab?: string;
};

export const TeacherResults = ({ initialTab = "theory" }: TeacherResultsProps) => {
  const [activeTab, setActiveTab] = useState<string>(initialTab);
  const [search, setSearch] = useState<string>("");
  const [group, setGroup] = useState<string>(teacherResultsPageText.filters.allGroups);
  const [checkType, setCheckType] = useState<string>(teacherResultsPageText.filters.allChecks);

  const groups = [
    teacherResultsPageText.filters.allGroups,
    ...Array.from(new Set(teacherResultsData.results.map((result) => result.group))),
  ];

  const checkTypes = [
    teacherResultsPageText.filters.allChecks,
    ...Array.from(new Set(teacherResultsData.results.map((result) => result.checkType))),
  ];

  const filteredResults = teacherResultsData.results.filter((result) => {
    const query = search.trim().toLowerCase();
    const matchesSearch =
      query.length === 0 ||
      result.student.toLowerCase().includes(query) ||
      result.contract.toLowerCase().includes(query);
    const matchesGroup =
      group === teacherResultsPageText.filters.allGroups || result.group === group;
    const matchesCheck =
      checkType === teacherResultsPageText.filters.allChecks || result.checkType === checkType;

    return matchesSearch && matchesGroup && matchesCheck;
  });

  const tabs = [
    { id: "theory", label: teacherResultsPageText.tabs.theory },
    { id: "exams", label: teacherResultsPageText.tabs.exams },
    {
      id: "transfers",
      label: `${teacherResultsPageText.tabs.transfers} ${teacherResultsData.retakes.length}`,
    },
  ];

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <TitlePage
            eyebrow={teacherResultsPageText.eyebrow}
            title={teacherResultsPageText.title}
            subTitle={teacherResultsPageText.subtitle}
          />

          <div className="flex flex-wrap items-center gap-2">
            <Button type="button" variant="outline" size="sm" className="gap-2">
              <Download size={14} />
              {teacherResultsPageText.export}
            </Button>

            <Button
              type="button"
              size="sm"
              className="gap-2 bg-emerald-800 text-white hover:bg-emerald-900"
            >
              <SquarePen size={14} />
              {teacherResultsPageText.addResult}
            </Button>
          </div>
        </div>

        <TabsFilters activeItem={activeTab} items={tabs} onChange={setActiveTab} variant="white" />

        <SummaryCards />

        <ResultsFilters
          search={search}
          onSearchChange={setSearch}
          group={group}
          onGroupChange={setGroup}
          checkType={checkType}
          onCheckChange={setCheckType}
          groups={groups}
          checkTypes={checkTypes}
        />

        <ResultsTable results={filteredResults} />

        <RetakesTable retakes={teacherResultsData.retakes} />
      </div>
    </Container>
  );
};
