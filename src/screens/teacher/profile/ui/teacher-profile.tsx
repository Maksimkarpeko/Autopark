"use client";
import { useState } from "react";

import { Container, TitlePage } from "@/shared/components";

import { teacherProfileData } from "../constants/teacher-profile-data";
import { teacherProfilePageText } from "../constants/teacher-profile-page-text";

import { PersonalDataCard } from "./personal-data-card";
import { QualificationCard } from "./qualification-card";

export const TeacherProfile = () => {
  const [isEditing, setIsEditing] = useState(false);

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <TitlePage
          eyebrow={teacherProfilePageText.eyebrow}
          title={teacherProfilePageText.title}
          subTitle={teacherProfilePageText.subtitle}
        />

        <PersonalDataCard
          data={teacherProfileData.personal}
          text={teacherProfilePageText.personal}
          isEditing={isEditing}
          onToggleEdit={() => setIsEditing((prev) => !prev)}
        />

        <QualificationCard
          data={teacherProfileData.qualification}
          text={teacherProfilePageText.qualification}
        />
      </div>
    </Container>
  );
};
