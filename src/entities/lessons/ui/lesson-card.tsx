import {
  CalendarDays,
  ClipboardCheck,
  Map,
  MessageSquare,
  Route,
  School,
  UserRound,
} from "lucide-react";

import { Badge, Card, CardContent, Button } from "@/shared/components";

import type { Lesson, LessonsText } from "../types/lesson-types";
import type { FC } from "react";

type LessonCardProps = {
  lesson: Lesson;
  text: LessonsText;
};

export const LessonCard: FC<LessonCardProps> = ({ lesson, text }) => {
  const isPractice = lesson.type === "practice";
  const isCompleted = lesson.status === "completed";

  return (
    <div key={lesson.id} className="space-y-2">
      <p className="border-b pb-2 text-xs font-medium uppercase tracking-wide text-muted-foreground w-100">
        {lesson.date}
      </p>

      <Card>
        <CardContent className="flex flex-col gap-4 p-4 lg:flex-row lg:items-center">
          <div className="flex shrink-0 items-center justify-center gap-2 rounded-md bg-muted px-4 py-3 text-center lg:w-28 lg:flex-col lg:gap-0">
            <span className="text-sm font-semibold">{lesson.time}</span>
            <span className="text-xs text-muted-foreground">{lesson.duration}</span>
          </div>

          <div className="min-w-0 flex-1 space-y-2">
            <div className="flex flex-wrap items-center gap-2">
              <Badge
                variant="secondary"
                className={
                  isPractice
                    ? "bg-indigo-100 text-indigo-800 hover:bg-indigo-100"
                    : "bg-emerald-100 text-emerald-800 hover:bg-emerald-100"
                }
              >
                {isPractice ? text.practice : text.theory}
              </Badge>

              <Badge
                variant="secondary"
                className={
                  isCompleted
                    ? "bg-emerald-100 text-emerald-800 hover:bg-emerald-100"
                    : "bg-blue-100 text-blue-800 hover:bg-blue-100"
                }
              >
                {isCompleted ? text.completed : text.scheduled}
              </Badge>
            </div>

            <h3 className="text-sm font-semibold">{lesson.title}</h3>

            <div className="space-y-1 text-xs text-muted-foreground">
              <div className="flex items-center gap-2">
                {isPractice ? <UserRound size={14} /> : <School size={14} />}
                <span>{lesson.teacher}</span>
              </div>

              <div className="flex items-center gap-2">
                {isPractice ? <Map size={14} /> : <CalendarDays size={14} />}
                <span>{lesson.location}</span>
              </div>
            </div>
          </div>

          <div className="flex shrink-0 flex-wrap items-center gap-2">
            <Button variant="secondary" size="sm">
              {isPractice ? <Route size={14} /> : <ClipboardCheck size={14} />}
              {lesson.action}
            </Button>

            {isCompleted ? (
              <Button variant="secondary" size="sm">
                <MessageSquare size={14} />
                {text.protocol}
              </Button>
            ) : (
              <Button size="sm">{text.details}</Button>
            )}
          </div>
        </CardContent>
      </Card>
    </div>
  );
};
