import { Car, MapPin } from "lucide-react";

import { Badge, Card, CardContent } from "@/shared/components";

import type { InstructorLesson } from "../types/instructor-schedule-types";

const statusClasses: Record<InstructorLesson["status"], string> = {
  Завершен: "bg-slate-100 text-slate-600",
  ПРОВЕДЕНО: "bg-emerald-100 text-emerald-800",
  ЗАПЛАНИРОВАНО: "bg-amber-100 text-amber-800",
  ОТМЕНЕНО: "bg-rose-100 text-rose-700",
};

type InstructorLessonListProps = {
  lessons: InstructorLesson[];
};

export const InstructorLessonList = ({ lessons }: InstructorLessonListProps) => {
  const days = Array.from(new Set(lessons.map((lesson) => lesson.day)));

  return (
    <div className="space-y-4">
      {days.map((day) => (
        <Card key={day} className="border-slate-200">
          <CardContent className="space-y-3 p-3">
            <div className="flex items-center justify-between text-xs font-semibold text-slate-700">
              <span>{day}</span>
              <Badge variant="secondary" className="bg-slate-100 text-slate-600">
                {lessons.filter((lesson) => lesson.day === day).length} занятия
              </Badge>
            </div>

            {lessons
              .filter((lesson) => lesson.day === day)
              .map((lesson) => (
                <div
                  key={lesson.id}
                  className="rounded-lg border border-slate-200 bg-white p-3 text-xs"
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="font-semibold text-slate-900">
                      {lesson.time} <span className="text-slate-400">({lesson.duration})</span>
                    </span>
                    <Badge variant="secondary" className={statusClasses[lesson.status]}>
                      {lesson.status}
                    </Badge>
                  </div>
                  <p className="mt-2 font-semibold text-slate-900">{lesson.student}</p>
                  <p className="text-slate-500">
                    {lesson.contract} • {lesson.group}
                  </p>
                  <div className="mt-2 flex flex-wrap gap-4 text-slate-500">
                    <span className="flex items-center gap-1">
                      <Car size={12} />
                      {lesson.car}
                    </span>
                    <span className="flex items-center gap-1">
                      <MapPin size={12} />
                      {lesson.location}
                    </span>
                  </div>
                  <p className="mt-2 text-slate-700">Тема: {lesson.topic}</p>
                  {lesson.note ? <p className="mt-1 text-rose-600">{lesson.note}</p> : null}
                </div>
              ))}
          </CardContent>
        </Card>
      ))}
    </div>
  );
};
