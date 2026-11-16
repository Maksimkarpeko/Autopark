import { EmptyLesson, LessonCard, type Lesson } from "@/entities/lessons";

import type { FC } from "react";

type DashboardLessonsProps = {
  filteredLessons: Lesson[];
};

export const DashboardLessons: FC<DashboardLessonsProps> = ({ filteredLessons }) => {
  return (
    <div className="space-y-4">
      {filteredLessons.length > 0 ? (
        filteredLessons.map((lesson) => {
          return <LessonCard key={lesson.id} lesson={lesson} />;
        })
      ) : (
        <EmptyLesson />
      )}
    </div>
  );
};
