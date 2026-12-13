import { CalendarDays, Car, CheckCircle2, MapPin, Phone, Route, UserRound } from "lucide-react";

import { Badge, Button, Card, CardContent, Progress } from "@/shared/components";

import type { ActiveLesson } from "../types/instructor-schedule-types";

import { instructorSchedulePageText } from "../constants/instructor-schedule-page-text";

type ActiveLessonCardProps = {
  lesson: ActiveLesson;
};

export const ActiveLessonCard = ({ lesson }: ActiveLessonCardProps) => {
  const text = instructorSchedulePageText;

  return (
    <Card className="border-emerald-700">
      <CardContent className="space-y-4 p-4">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <Badge variant="secondary" className="bg-emerald-800 text-white">
            {text.active.badge}
          </Badge>
          <span className="text-xs text-slate-500">Учётный ID: ИРР-88214</span>
        </div>

        <div>
          <h3 className="font-bold text-slate-900">{text.active.title}</h3>
          <p className="flex items-center gap-1 text-xs text-slate-600">
            <CalendarDays size={13} />
            {lesson.date}
          </p>
        </div>

        <div className="rounded-lg bg-slate-50 p-3 text-xs">
          <p className="flex items-center gap-2 font-semibold text-slate-900">
            <UserRound size={15} />
            {lesson.student}
          </p>
          <p className="mt-1 text-slate-500">
            {lesson.group} • Договор № {lesson.contract}
          </p>
          <p className="flex items-center gap-1 text-slate-500">
            <Phone size={12} />
            {text.labels.phone} {lesson.phone}
          </p>
          <div className="mt-3">
            <div className="flex justify-between text-[0.65rem] text-slate-500">
              <span>{lesson.progressDetail}</span>
              <span>{lesson.progress}%</span>
            </div>
            <Progress value={lesson.progress} className="mt-1 h-1.5" />
          </div>
          <div className="mt-2 flex justify-between text-xs text-slate-600">
            <span>{lesson.lessonNumber}</span>
            <span>{lesson.remaining}</span>
          </div>
        </div>

        <div className="space-y-2 text-xs text-slate-600">
          <p className="flex items-start gap-2">
            <Car size={13} className="mt-0.5 shrink-0" />
            {text.labels.car} {lesson.car}
          </p>
          <p className="flex items-start gap-2">
            <MapPin size={13} className="mt-0.5 shrink-0" />
            {text.labels.meetingPoint} {lesson.meetingPoint}
          </p>
          <p className="flex items-start gap-2">
            <Route size={13} className="mt-0.5 shrink-0" />
            {text.labels.route} {lesson.route}
          </p>
          <p className="text-slate-900">
            {lesson.program}: {lesson.topic}
          </p>
        </div>

        <div>
          <div className="mb-2 flex items-center justify-between">
            <span className="text-xs font-semibold text-slate-900">
              {text.active.attendanceTitle}
            </span>
            <Badge variant="outline" className="text-[0.6rem] text-rose-600">
              {text.active.attendanceRequired}
            </Badge>
          </div>
          <div className="grid grid-cols-3 gap-2">
            <Button type="button" variant="outline" className="text-xs">
              <CheckCircle2 size={13} />
              {text.active.present}
            </Button>
            <Button type="button" variant="outline" className="text-xs">
              {text.active.absent}
            </Button>
            <Button type="button" variant="outline" className="text-xs">
              {text.active.excuse}
            </Button>
          </div>
        </div>

        <p className="text-xs text-slate-500">
          {text.active.note}: {lesson.attendanceNote}
        </p>
        <p className="flex items-center gap-1 text-xs text-emerald-700">
          <CheckCircle2 size={13} />
          {text.active.saved}
        </p>

        <Button type="button" className="w-full bg-emerald-800 text-white hover:bg-emerald-900">
          {text.active.save}
        </Button>
        <div className="flex gap-2">
          <Button type="button" variant="outline" className="flex-1 text-xs">
            {text.active.addResult}
          </Button>
          <Button type="button" variant="outline" className="flex-1 text-xs">
            {text.active.waybill}
          </Button>
        </div>
      </CardContent>
    </Card>
  );
};
