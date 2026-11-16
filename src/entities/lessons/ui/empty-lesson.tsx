import { CalendarRange } from "lucide-react";

import { Card, CardContent } from "@/shared/components";

export const EmptyLesson = () => {
  return (
    <Card>
      <CardContent className="flex flex-col items-center justify-center gap-2 py-12 text-center">
        <CalendarRange size={32} className="text-muted-foreground" />
        <p className="font-medium">Занятий не найдено</p>
        <p className="text-sm text-muted-foreground">Попробуйте изменить фильтр.</p>
      </CardContent>
    </Card>
  );
};
