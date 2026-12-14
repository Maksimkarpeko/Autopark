"use client";
import { Download, Plus } from "lucide-react";
import { useState } from "react";

import { Button, Container, TitlePage } from "@/shared/components";

import { mechanicConsumablesData } from "../constants/mechanic-consumables-data";
import { mechanicConsumablesPageText } from "../constants/mechanic-consumables-page-text";

import { ConsumptionFilters } from "./consumption-filters";
import { ConsumptionJournal } from "./consumption-journal";
import { ConsumptionSummaryCards } from "./consumption-summary-cards";

export const MechanicConsumables = () => {
  const text = mechanicConsumablesPageText;
  const [search, setSearch] = useState<string>("");
  const [car, setCar] = useState<string>(text.allCars);
  const [category, setCategory] = useState<string>(text.allCategories);

  const entries = mechanicConsumablesData.entries.filter((entry) => {
    const query = search.trim().toLowerCase();
    const matchesSearch =
      query.length === 0 ||
      entry.material.toLowerCase().includes(query) ||
      entry.plate.toLowerCase().includes(query) ||
      entry.vehicle.toLowerCase().includes(query);
    const matchesCar = car === text.allCars || entry.vehicle === car;
    const matchesCategory = category === text.allCategories || entry.material.includes(category);

    return matchesSearch && matchesCar && matchesCategory;
  });

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <TitlePage eyebrow={text.eyebrow} title={text.title} subTitle={text.subtitle} />
          <div className="flex gap-2">
            <Button type="button" variant="outline" className="gap-2">
              <Download size={15} />
              {text.export}
            </Button>
            <Button type="button" className="gap-2 bg-emerald-800 text-white hover:bg-emerald-900">
              <Plus size={15} />
              {text.add}
            </Button>
          </div>
        </div>

        <ConsumptionSummaryCards items={mechanicConsumablesData.summary} />

        <ConsumptionFilters
          search={search}
          onSearchChange={setSearch}
          car={car}
          onCarChange={setCar}
          category={category}
          onCategoryChange={setCategory}
        />

        <ConsumptionJournal entries={entries} />
      </div>
    </Container>
  );
};
