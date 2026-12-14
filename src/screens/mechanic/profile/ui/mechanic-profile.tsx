import { Container, TitlePage } from "@/shared/components";

import { mechanicProfileData } from "../constants/mechanic-profile-data";
import { mechanicProfilePageText } from "../constants/mechanic-profile-page-text";

import { MechanicPersonalCard } from "./mechanic-personal-card";
import { MechanicQualificationCard } from "./mechanic-qualification-card";

export const MechanicProfile = () => {
  const text = mechanicProfilePageText;

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <TitlePage eyebrow={text.eyebrow} title={text.title} subTitle={text.subtitle} />

        <div className="grid gap-5 lg:grid-cols-2">
          <MechanicPersonalCard data={mechanicProfileData} />
          <MechanicQualificationCard
            data={mechanicProfileData.qualification}
            note={mechanicProfileData.note}
          />
        </div>
      </div>
    </Container>
  );
};
