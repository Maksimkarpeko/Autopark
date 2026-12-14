"use client";
import { useState } from "react";

import { Container, TitlePage } from "@/shared/components";

import type { Vehicle } from "../types/mechanic-autopark-types";

import { mechanicAutoparkData } from "../constants/mechanic-autopark-data";
import { mechanicAutoparkPageText } from "../constants/mechanic-autopark-page-text";

import { AutoparkFilters } from "./autopark-filters";
import { AutoparkRegistry } from "./autopark-registry";
import { AutoparkStats } from "./autopark-stats";
import { VehicleCard } from "./vehicle-card";

export const MechanicAutopark = () => {
  const text = mechanicAutoparkPageText;
  const [search, setSearch] = useState<string>("");
  const [status, setStatus] = useState<string>(text.allStatuses);
  const [transmission, setTransmission] = useState<string>(text.allTransmissions);
  const [selected, setSelected] = useState<Vehicle>(mechanicAutoparkData.vehicles[0]);

  const filtered = mechanicAutoparkData.vehicles.filter((vehicle) => {
    const query = search.trim().toLowerCase();
    const matchesSearch =
      query.length === 0 ||
      vehicle.model.toLowerCase().includes(query) ||
      vehicle.plate.toLowerCase().includes(query);
    const matchesStatus = status === text.allStatuses || vehicle.status === status;
    const matchesTransmission =
      transmission === text.allTransmissions || vehicle.transmission === transmission;

    return matchesSearch && matchesStatus && matchesTransmission;
  });

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <TitlePage eyebrow={text.eyebrow} title={text.registry.title} />

        <AutoparkStats />

        <AutoparkFilters
          search={search}
          onSearchChange={setSearch}
          status={status}
          onStatusChange={setStatus}
          transmission={transmission}
          onTransmissionChange={setTransmission}
        />

        <div className="grid gap-5 lg:grid-cols-[minmax(0,1.6fr)_minmax(300px,1fr)]">
          <AutoparkRegistry vehicles={filtered} onSelect={setSelected} />
          <VehicleCard vehicle={selected} />
        </div>
      </div>
    </Container>
  );
};
