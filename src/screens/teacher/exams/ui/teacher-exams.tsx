"use client";
import { useState } from "react";

import { Container, TitlePage } from "@/shared/components";

import type { ExamStudentStatus } from "../types/teacher-exams-types";

import { teacherExamsData } from "../constants/teacher-exams-data";
import { teacherExamsPageText } from "../constants/teacher-exams-page-text";

import { AttestationTable } from "./attestation-table";
import { ExamSessionCard } from "./exam-session-card";
import { ExamSummaryCards } from "./exam-summary-cards";

const filterStatus: Record<string, ExamStudentStatus | "all"> = {
  [teacherExamsPageText.filterOptions.all]: "all",
  [teacherExamsPageText.filterOptions.passed]: "passed",
  [teacherExamsPageText.filterOptions.failed]: "failed",
  [teacherExamsPageText.filterOptions.expected]: "expected",
  [teacherExamsPageText.filterOptions.absent]: "absent",
};

export const TeacherExams = () => {
  const [search, setSearch] = useState<string>("");
  const [filter, setFilter] = useState<string>(teacherExamsPageText.filterOptions.all);

  const filteredStudents = teacherExamsData.students.filter((student) => {
    const query = search.trim().toLowerCase();
    const matchesSearch = query.length === 0 || student.name.toLowerCase().includes(query);
    const status = filterStatus[filter];
    const matchesFilter = status === "all" || student.result === status;

    return matchesSearch && matchesFilter;
  });

  const { session } = teacherExamsData;

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <TitlePage eyebrow={session.eyebrow} title={session.title} subTitle={session.subtitle} />

        <div>
          <p className="mb-2 text-[0.65rem] font-semibold uppercase tracking-wide text-slate-500">
            {session.sessionsLabel}
          </p>
          <ExamSessionCard />
        </div>

        <AttestationTable
          students={filteredStudents}
          search={search}
          onSearchChange={setSearch}
          filter={filter}
          onFilterChange={setFilter}
        />

        <ExamSummaryCards />
      </div>
    </Container>
  );
};
