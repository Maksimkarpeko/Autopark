"use client";
import { Plus } from "lucide-react";
import { useState } from "react";

import { Button, Container, TitlePage } from "@/shared/components";

import { instructorConsumablesData } from "../constants/instructor-consumables-data";
import { instructorConsumablesPageText } from "../constants/instructor-consumables-page-text";

import { ConsumableEntryForm } from "./consumable-entry-form";
import { ConsumableSummaryCards } from "./consumable-summary-cards";
import { ConsumablesFilters } from "./consumables-filters";
import { ConsumablesHistoryTable } from "./consumables-history-table";

export const InstructorConsumables = () => {
  const text = instructorConsumablesPageText;
  const [search, setSearch] = useState<string>("");
  const [material, setMaterial] = useState<string>(text.allMaterials);

  const materials = [
    text.allMaterials,
    ...Array.from(new Set(instructorConsumablesData.records.map((record) => record.material))),
  ];

  const filteredRecords = instructorConsumablesData.records.filter((record) => {
    const query = search.trim().toLowerCase();
    const matchesSearch =
      query.length === 0 ||
      record.material.toLowerCase().includes(query) ||
      record.detail.toLowerCase().includes(query);
    const matchesMaterial = material === text.allMaterials || record.material === material;

    return matchesSearch && matchesMaterial;
  });

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <TitlePage
            eyebrow={text.eyebrow}
            title={text.title}
            subTitle={`Журнал списания и внесения расходных материалов по учебному автомобилю ${instructorConsumablesData.vehicle}`}
          />
          <Button type="button" className="gap-2 bg-emerald-800 text-white hover:bg-emerald-900">
            <Plus size={15} />
            {text.addEntry}
          </Button>
        </div>

        <ConsumableSummaryCards items={instructorConsumablesData.summary} />

        <ConsumablesFilters
          search={search}
          onSearchChange={setSearch}
          material={material}
          onMaterialChange={setMaterial}
          materials={materials}
        />

        <div className="grid gap-5 lg:grid-cols-[minmax(0,1.5fr)_minmax(320px,1fr)]">
          <ConsumablesHistoryTable records={filteredRecords} />
          <ConsumableEntryForm />
        </div>
      </div>
    </Container>
  );
};
