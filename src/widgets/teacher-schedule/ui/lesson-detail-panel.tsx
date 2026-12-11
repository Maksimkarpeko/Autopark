import { cn } from "cn";
import { FileText, User, CheckCircle2 } from "lucide-react";

import { Badge, Button, Card, CardContent } from "@/shared/components";

import { teacherScheduleText } from "../constants/teacher-schedule-text";

type LessonDetailProps = {
  lesson: {
    date: string;
    time: string;
    duration: string;
    group: string;
    auditorium: string;
    students: string;
    format: string;
    topic: string;
    topicDescription: string;
    materials: Array<{ name: string; size: string }>;
    controlValue: string;
    studentsList: Array<{ name: string; present: boolean }>;
  };
  onExportJournal: () => void;
  onEditTheme: () => void;
  onTransfer: () => void;
};

export const LessonDetailPanel = ({
  lesson,
  onExportJournal,
  onEditTheme,
  onTransfer,
}: LessonDetailProps) => {
  return (
    <aside className="w-full max-w-[420px] space-y-5">
      <Card className="border-emerald-700">
        <CardContent className="flex items-start justify-between gap-3 p-4">
          <div>
            <Badge variant="secondary" className="uppercase tracking-wider text-[0.6rem]">
              {teacherScheduleText.detail.selectedBadge}
            </Badge>
            <h2 className="mt-1 text-sm font-semibold text-slate-900">
              {teacherScheduleText.detail.cardTitle}
            </h2>
          </div>

          <Badge variant="outline" className="text-[0.55rem] text-slate-500 border-slate-300">
            {teacherScheduleText.lessonTypes.theory}
          </Badge>
        </CardContent>

        <CardContent className="px-4 py-3">
          <div className="space-y-4">
            <div className="flex items-center justify-between gap-2 text-xs text-slate-500">
              <span>{teacherScheduleText.detail.dateTimeLabel}</span>
              <span className="font-medium text-slate-900">
                {lesson.date} {lesson.time}
              </span>
            </div>

            <div className="flex items-center justify-between gap-2 text-xs text-slate-500">
              <span>{teacherScheduleText.detail.groupLabel}</span>
              <span className="font-medium text-slate-900">{lesson.group}</span>
            </div>

            <div className="flex items-center justify-between gap-2 text-xs text-slate-500">
              <span>{teacherScheduleText.detail.auditoriumLabel}</span>
              <span className="font-medium text-slate-900">{lesson.auditorium}</span>
            </div>

            <div className="flex items-center justify-between gap-2 text-xs text-slate-500">
              <span>{teacherScheduleText.detail.formatLabel}</span>
              <span className="font-medium text-slate-900">{lesson.format}</span>
            </div>

            <div className="flex items-center justify-between gap-2 text-xs text-slate-500">
              <span>{teacherScheduleText.detail.studentsLabel}</span>
              <span className="font-medium text-slate-900">{lesson.students}</span>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card className="border-slate-200">
        <CardContent className="px-4 py-3">
          <div className="flex items-center gap-2 mb-3">
            <span className="text-xs font-semibold uppercase tracking-wide text-slate-500">
              учебная тема
            </span>
          </div>

          <h3 className="text-sm font-semibold text-slate-900 mb-1">{lesson.topic}</h3>
          <p className="text-xs text-slate-500 leading-relaxed">{lesson.topicDescription}</p>
        </CardContent>
      </Card>

      <Card className="border-slate-200">
        <CardContent className="px-4 py-3 space-y-4">
          <div className="flex items-center justify-between gap-2">
            <span className="text-xs font-semibold uppercase tracking-wide text-slate-500">
              методические материалы
            </span>
            <Badge variant="outline" className="text-[0.55rem] text-slate-500 border-slate-300">
              скачать
            </Badge>
          </div>

          <div className="space-y-2">
            {lesson.materials.map((material) => (
              <div
                key={material.name}
                className="flex items-center justify-between px-3 py-2 rounded-lg border border-slate-200 bg-slate-50 text-sm text-slate-700"
              >
                <div className="flex items-center gap-2">
                  <FileText size={14} className="text-slate-400" />
                  <span>{material.name}</span>
                </div>
                <span className="text-[0.6rem] text-slate-400 font-mono">{material.size}</span>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>

      <Card className="border-slate-200">
        <CardContent className="px-4 py-3 space-y-4">
          <div className="flex items-center justify-between gap-2">
            <span className="text-xs font-semibold uppercase tracking-wide text-slate-500">
              экспресс-контроль вакны
            </span>
            <span className="text-[0.6rem] font-semibold text-slate-900">
              {lesson.controlValue}
            </span>
          </div>

          <div className="space-y-2">
            {lesson.studentsList.map((student) => (
              <div
                key={student.name}
                className="flex items-center justify-between px-3 py-2 rounded-lg border border-slate-200 bg-white text-sm text-slate-700"
              >
                <div className="flex items-center gap-2">
                  <User size={14} className="text-slate-400" />
                  <span>{student.name}</span>
                </div>
                <span className="flex items-center gap-1">
                  <CheckCircle2
                    size={12}
                    className={cn("text-slate-400", student.present && "text-emerald-600")}
                  />
                  <span className="text-[0.6rem] text-slate-500 uppercase">
                    {student.present ? "присутствовал" : "отсутствовал"}
                  </span>
                </span>
              </div>
            ))}
          </div>
        </CardContent>
      </Card>

      <div className="flex flex-col gap-2">
        <Button
          type="button"
          size="sm"
          className="w-full bg-emerald-800 text-white hover:bg-emerald-900 gap-2"
          onClick={onExportJournal}
        >
          Открыть журнал посещаемости
        </Button>

        <div className="flex gap-2">
          <Button
            type="button"
            size="sm"
            variant="outline"
            className="flex-1"
            onClick={onEditTheme}
          >
            Изменить тему
          </Button>
          <Button type="button" size="sm" variant="outline" className="flex-1" onClick={onTransfer}>
            Перенести
          </Button>
        </div>
      </div>
    </aside>
  );
};
