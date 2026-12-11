import { ChevronLeft, ChevronRight } from "lucide-react";

import { Badge, Button, Container, TitlePage } from "@/shared/components";

import { teacherScheduleText } from "../constants/teacher-schedule-text";
import { CardWithFilters } from "./teacher-card-with-filters";
import { TeacherLessonCard } from "./teacher-lesson-card";

type TeacherLessonCardProps = {
  id: string;
  date: string;
  weekday: string;
  group: string;
  time: string;
  duration: string;
  theme: string;
  auditorium: string;
  attendance: string;
  status: "conducted" | "planned" | "today";
  isFocused?: boolean;
  onClick?: () => void;
};

type TeacherScheduleListProps = {
  lessons: TeacherLessonCardProps[];
  activeTab: string;
  setActiveTab: (value: string) => void;
  activeFilter: string;
  setActiveFilter: (value: string) => void;
  onSelectLesson: (lesson: TeacherLessonCardProps) => void;
  selectedLessonId?: string | null;
};

export const TeacherScheduleList = ({
  lessons,
  activeTab,
  setActiveTab,
  activeFilter,
  setActiveFilter,
  onSelectLesson,
  selectedLessonId: _selectedLessonId,
}: TeacherScheduleListProps) => {
  const filteredLessons = lessons.filter((lesson) => {
    const matchesType = activeFilter === "all" || lesson.group.includes(activeFilter);
    const matchesTab = activeTab === "current";
    return matchesType && matchesTab;
  });

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <TitlePage eyebrow={teacherScheduleText.eyebrow} title={teacherScheduleText.title} />

          <div className="flex flex-wrap items-center gap-2">
            <Button type="button" variant="outline" size="sm" className="gap-2">
              <ChevronLeft size={14} />
              {teacherScheduleText.currentWeek}
            </Button>

            <Button type="button" variant="outline" size="sm" className="gap-2">
              {teacherScheduleText.nextWeek}
              <ChevronRight size={14} />
            </Button>

            <Button
              type="button"
              size="sm"
              className="gap-2 bg-emerald-800 text-white hover:bg-emerald-900"
            >
              {teacherScheduleText.addLesson}
            </Button>
          </div>
        </div>

        <div className="flex items-start justify-between gap-3 text-xs text-slate-500">
          <div className="flex items-center gap-1">
            <Badge variant="secondary" className="uppercase tracking-wider">
              {teacherScheduleText.weeklyHeader}
            </Badge>
            <span>{teacherScheduleText.lessonsCount}</span>
          </div>

          <div className="flex items-end gap-2">
            <span className="font-semibold text-slate-900">{teacherScheduleText.workedHours}</span>
            <span className="text-slate-400">{teacherScheduleText.workedHoursLabel}</span>
          </div>
        </div>

        <CardWithFilters
          activeTab={activeTab}
          setActiveTab={setActiveTab}
          activeFilter={activeFilter}
          setActiveFilter={setActiveFilter}
        />

        <div className="space-y-3">
          {filteredLessons.map((lesson) => (
            <TeacherLessonCard
              key={`${lesson.date}-${lesson.time}`}
              {...lesson}
              isFocused={lesson.group.includes(activeFilter) || lesson.group.includes("24-В")}
              onClick={() => onSelectLesson(lesson)}
            />
          ))}
        </div>
      </div>
    </Container>
  );
};
