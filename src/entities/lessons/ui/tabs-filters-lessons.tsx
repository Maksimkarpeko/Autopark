import { Button, Card, CardContent, Tabs, TabsList, TabsTrigger } from "@/shared/components";

type TabsFiltersLessonsProps = {
  activeTab: string;
  setActiveTab: (tab: string) => void;
  activeFilter: string;
  setActiveFilter: (filter: string) => void;
};

export const TabsFiltersLessons = ({
  activeTab,
  setActiveTab,
  activeFilter,
  setActiveFilter,
}: TabsFiltersLessonsProps) => {
  return (
    <Card>
      <CardContent className="flex flex-col justify-between gap-3 p-3 lg:flex-row lg:items-center">
        <Tabs value={activeTab} onValueChange={setActiveTab}>
          <TabsList className="h-auto flex-wrap">
            <TabsTrigger value="upcoming">Ближайшие занятия</TabsTrigger>
            <TabsTrigger value="past">Прошедшие занятия</TabsTrigger>
            <TabsTrigger value="archive">Полный архив</TabsTrigger>
          </TabsList>
        </Tabs>

        <div className="flex flex-wrap lg:items-center gap-2 flex-col lg:flex-row ">
          <span className="text-xs font-medium text-muted-foreground">Фильтр типа:</span>

          {[
            { id: "all", label: "Все типы" },
            { id: "theory", label: "Теория" },
            { id: "practice", label: "Практика" },
          ].map((filter) => (
            <Button
              key={filter.id}
              size="sm"
              variant={activeFilter === filter.id ? "default" : "outline"}
              onClick={() => setActiveFilter(filter.id)}
            >
              {filter.label}
            </Button>
          ))}
        </div>
      </CardContent>
    </Card>
  );
};
