import { CalendarRange } from "lucide-react";

import { Card, CardContent } from "@/shared/components";

import type { LessonsText } from "../types/lesson-types";

type EmptyLessonProps = {
  text: Pick<LessonsText, "emptyTitle" | "emptyHint">;
};

export const EmptyLesson = ({ text }: EmptyLessonProps) => {
  return (
    <Card>
      <CardContent className="flex flex-col items-center justify-center gap-2 py-12 text-center">
        <CalendarRange size={32} className="text-muted-foreground" />
        <p className="font-medium">{text.emptyTitle}</p>
        <p className="text-sm text-muted-foreground">{text.emptyHint}</p>
      </CardContent>
    </Card>
  );
};
