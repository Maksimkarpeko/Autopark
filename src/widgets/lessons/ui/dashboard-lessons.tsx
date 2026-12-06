import { EmptyLesson, LessonCard } from "@/entities/lessons";

import type { Lesson, LessonsText } from "@/entities/lessons";
import type { FC } from "react";

type DashboardLessonsProps = {
  filteredLessons: Lesson[];
  text: LessonsText;
};

export const DashboardLessons: FC<DashboardLessonsProps> = ({ filteredLessons, text }) => {
  return (
    <div className="space-y-4">
      {filteredLessons.length > 0 ? (
        filteredLessons.map((lesson) => {
          return <LessonCard key={lesson.id} lesson={lesson} text={text} />;
        })
      ) : (
        <EmptyLesson text={text} />
      )}
    </div>
  );
};
