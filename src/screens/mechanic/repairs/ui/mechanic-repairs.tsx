"use client";
import { Plus } from "lucide-react";
import { useState } from "react";

import { Button, Container, TabsFilters, TitlePage } from "@/shared/components";

import { mechanicRepairsData } from "../constants/mechanic-repairs-data";
import { mechanicRepairsPageText } from "../constants/mechanic-repairs-page-text";

import { PlannedServiceCard } from "./planned-service-card";
import { RepairRequestsTable } from "./repair-requests-table";
import { RepairsStats } from "./repairs-stats";

export const MechanicRepairs = () => {
  const text = mechanicRepairsPageText;
  const [tab, setTab] = useState<string>("requests");

  const tabs = [
    { id: "requests", label: `${text.tabs.requests} (${mechanicRepairsData.requests.length})` },
    { id: "schedule", label: text.tabs.schedule },
    { id: "journal", label: text.tabs.journal },
  ];

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <TitlePage eyebrow={text.eyebrow} title={text.title} subTitle={text.subtitle} />
          <Button type="button" className="gap-2 bg-emerald-800 text-white hover:bg-emerald-900">
            <Plus size={15} />
            {text.schedule}
          </Button>
        </div>

        <RepairsStats />

        <div className="flex flex-wrap items-center justify-between gap-3">
          <TabsFilters activeItem={tab} items={tabs} onChange={setTab} variant="white" />
          <span className="text-xs text-slate-500">{text.updated}</span>
        </div>

        <RepairRequestsTable requests={mechanicRepairsData.requests} />
        <PlannedServiceCard items={mechanicRepairsData.planned} />
      </div>
    </Container>
  );
};
