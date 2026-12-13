"use client";
import { CalendarDays, ChevronLeft, ChevronRight } from "lucide-react";
import { useState } from "react";

import { Button, Container, TitlePage } from "@/shared/components";

import { instructorScheduleData } from "../constants/instructor-schedule-data";
import { instructorSchedulePageText } from "../constants/instructor-schedule-page-text";

import { ActiveLessonCard } from "./active-lesson-card";
import { InstructorLessonList } from "./instructor-lesson-list";
import { ScheduleFilters } from "./schedule-filters";
import { ScheduleStats } from "./schedule-stats";

export const InstructorSchedule = () => {
  const text = instructorSchedulePageText;
  const [search, setSearch] = useState<string>("");
  const [status, setStatus] = useState<string>(text.allStatuses);
  const [location, setLocation] = useState<string>(text.allLocations);

  const filteredLessons = instructorScheduleData.lessons.filter((lesson) => {
    const query = search.trim().toLowerCase();
    const matchesSearch =
      query.length === 0 ||
      lesson.student.toLowerCase().includes(query) ||
      lesson.contract.toLowerCase().includes(query);
    const matchesStatus = status === text.allStatuses || lesson.status === status;
    const matchesLocation = location === text.allLocations || lesson.location.includes(location);

    return matchesSearch && matchesStatus && matchesLocation;
  });

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <TitlePage eyebrow={text.eyebrow} title={text.title} subTitle={text.subtitle} />

          <div className="flex flex-wrap items-center gap-2">
            <Button
              type="button"
              size="sm"
              className="gap-2 bg-emerald-800 text-white hover:bg-emerald-900"
            >
              {text.currentWeek}
            </Button>
            <Button type="button" size="sm" variant="outline" className="gap-2">
              {text.nextWeek}
            </Button>
            <Button type="button" size="sm" variant="outline">
              <ChevronLeft size={14} />
            </Button>
            <Button type="button" size="sm" variant="outline">
              <ChevronRight size={14} />
            </Button>
            <Button type="button" size="sm" variant="outline" className="gap-2">
              <CalendarDays size={14} />
              {text.calendar}
            </Button>
          </div>
        </div>

        <ScheduleFilters
          search={search}
          onSearchChange={setSearch}
          status={status}
          onStatusChange={setStatus}
          location={location}
          onLocationChange={setLocation}
        />

        <ScheduleStats />

        <div className="grid gap-5 lg:grid-cols-[minmax(0,1.5fr)_minmax(320px,1fr)]">
          <InstructorLessonList lessons={filteredLessons} />
          <ActiveLessonCard lesson={instructorScheduleData.activeLesson} />
        </div>
      </div>
    </Container>
  );
};
