"use client";
import { ChevronDown, Info } from "lucide-react";
import { useState } from "react";

import { Card, CardContent, Container, TitlePage } from "@/shared/components";

import { instructorProfileData } from "../constants/instructor-profile-data";
import { instructorProfilePageText } from "../constants/instructor-profile-page-text";

import { InstructorPersonalData } from "./instructor-personal-data";
import { InstructorProfileHeader } from "./instructor-profile-header";
import { InstructorVehicleCard } from "./instructor-vehicle-card";

export const InstructorProfile = () => {
  const [openSection, setOpenSection] = useState<string>("personal");
  const text = instructorProfilePageText;

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <TitlePage eyebrow={text.eyebrow} title={text.title} subTitle={text.subtitle} />

        <InstructorProfileHeader data={instructorProfileData} />

        <Card className="border-slate-200">
          <CardContent className="px-0 py-2">
            <button
              type="button"
              onClick={() => setOpenSection("personal")}
              className="flex w-full items-center justify-between px-4 py-3 text-sm font-semibold text-slate-900"
            >
              {text.tabs.personal}
              <ChevronDown size={15} className={openSection === "personal" ? "rotate-180" : ""} />
            </button>
            {openSection === "personal" ? (
              <InstructorPersonalData data={instructorProfileData.personal} />
            ) : null}

            <button
              type="button"
              onClick={() => setOpenSection("vehicle")}
              className="flex w-full items-center justify-between border-t border-slate-100 px-4 py-3 text-sm font-semibold text-slate-900"
            >
              {text.tabs.vehicle}
              <ChevronDown size={15} className={openSection === "vehicle" ? "rotate-180" : ""} />
            </button>
            {openSection === "vehicle" ? (
              <InstructorVehicleCard data={instructorProfileData.vehicle} />
            ) : null}
          </CardContent>
        </Card>

        <Card className="border-slate-200">
          <CardContent className="flex items-start gap-2 p-4 text-xs leading-5 text-slate-600">
            <Info size={15} className="mt-0.5 shrink-0 text-emerald-700" />
            <div>
              <p className="font-semibold text-slate-900">{text.labels.note}</p>
              <p>{instructorProfileData.note}</p>
            </div>
          </CardContent>
        </Card>
      </div>
    </Container>
  );
};
