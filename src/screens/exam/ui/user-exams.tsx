"use client";
import { useState } from "react";

import { ExamResultsTable, ExamSessionsTable } from "@/widgets/exam";
import { examResults, examSessions, upcomingExam, UpcomingExamCard } from "@/entities/exam";
import { Container, TabsFilters, TitlePage } from "@/shared/components";

import type { ExamResultsSummary } from "@/entities/exam";

import { examPageText } from "../constants/exam-page-text";

export const UserExams = () => {
  const [activeFilter, setActiveFilter] = useState<string>("all");

  const filteredResults = examResults.filter(
    (result) => activeFilter === "all" || result.type === activeFilter,
  );

  const summary: ExamResultsSummary = {
    total: examResults.length,
    passed: examResults.filter((result) => result.status === "passed").length,
    pending: examResults.filter((result) => result.status === "expected").length,
  };

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <TitlePage eyebrow={examPageText.eyebrow} title={examPageText.title} />

          <div className="rounded-lg bg-emerald-50 px-3 py-2 text-xs text-emerald-900 ring-1 ring-emerald-100">
            {examPageText.accessLabel}{" "}
            <span className="font-semibold">{examPageText.accessValue}</span>
          </div>
        </div>

        <UpcomingExamCard exam={upcomingExam} />

        <ExamSessionsTable
          sessions={examSessions}
          title={examPageText.sessionsTitle}
          asideLabel={examPageText.sessionsAside}
          columnLabels={examPageText.sessionsTableColumns}
        />

        <ExamResultsTable
          results={filteredResults}
          summary={summary}
          summaryLabels={examPageText.resultsSummaryLabels}
          columnLabels={examPageText.resultsTableColumns}
          title={examPageText.resultsTitle}
          signatureNote={examPageText.resultsSignature}
          updatedAt={examPageText.resultsUpdatedAt}
        >
          <TabsFilters
            activeItem={activeFilter}
            items={examPageText.resultsFilters}
            onChange={setActiveFilter}
            variant="white"
          />
        </ExamResultsTable>
      </div>
    </Container>
  );
};
