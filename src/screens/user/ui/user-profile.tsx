"use client";
import { Pencil, Save } from "lucide-react";
import { useState } from "react";

import { EditUserProfile } from "@/features/edit-user-profile";
import {
  UserProfileDetails,
  UserProfileDocument,
  UserProfileDocumentFooter,
} from "@/entities/user";
import { Button, Container } from "@/shared/components";

import { userProfilePageData, userProfilePageText } from "../constants/user-profile-page-text";

export const UserProfile = () => {
  const [isEditing, setIsEditing] = useState(false);

  return (
    <Container className="max-w-6xl">
      <div className="space-y-5">
        <UserProfileDetails data={userProfilePageData.details} text={userProfilePageText.details} />
        <EditUserProfile
          data={userProfilePageData.edit}
          isEditing={isEditing}
          setIsEditing={setIsEditing}
          text={userProfilePageText.edit}
        />
        <UserProfileDocument
          data={userProfilePageData.document}
          text={userProfilePageText.document}
        />
        <UserProfileDocumentFooter
          data={userProfilePageData.documentFooter}
          text={userProfilePageText.documentFooter}
        />

        <div className="flex justify-end pt-2">
          {isEditing ? (
            <Button
              type="submit"
              className="gap-2 bg-emerald-600 hover:bg-emerald-700 text-white"
              onClick={() => setIsEditing(false)}
            >
              <Save className="w-4 h-4" />
              {userProfilePageText.actions.save}
            </Button>
          ) : (
            <Button
              type="button"
              onClick={() => setIsEditing(true)}
              className="gap-2 bg-slate-900 hover:bg-slate-800 text-white"
            >
              <Pencil className="w-4 h-4" />
              {userProfilePageText.actions.edit}
            </Button>
          )}
        </div>
      </div>
    </Container>
  );
};
