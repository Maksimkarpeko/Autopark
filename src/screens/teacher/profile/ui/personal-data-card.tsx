import { Info, Pencil, Save, UserRound } from "lucide-react";

import {
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  InfoNote,
  InfoRow,
  Input,
} from "@/shared/components";

import type { PersonalData, TeacherPersonalDataTypeText } from "../types/teacher-profile-types";

type PersonalDataCardProps = {
  data: PersonalData;
  text: TeacherPersonalDataTypeText;
  isEditing: boolean;
  onToggleEdit: () => void;
};

export const PersonalDataCard = ({
  data,
  isEditing,
  onToggleEdit,
  text,
}: PersonalDataCardProps) => {
  const fields = [
    { name: "fullName", label: text.fields.fullName, value: data.fullName },
    { name: "position", label: text.fields.position, value: data.position },
    { name: "department", label: text.fields.department, value: data.department },
    { name: "workPhone", label: text.fields.workPhone, value: data.workPhone },
    { name: "corporateEmail", label: text.fields.corporateEmail, value: data.corporateEmail },
  ] as const;

  return (
    <Card className="border-slate-200">
      <CardHeader className="flex flex-row items-center justify-between border-b border-slate-100 pb-3">
        <CardTitle className="flex items-center gap-2 text-base font-bold">
          <UserRound className="size-5 text-slate-600" />
          {text.title}
        </CardTitle>

        <Button type="button" variant="outline" size="sm" className="gap-2" onClick={onToggleEdit}>
          {isEditing ? <Save className="size-4" /> : <Pencil className="size-4" />}
          {isEditing ? text.save : text.edit}
        </Button>
      </CardHeader>

      <CardContent className="space-y-0 px-4 py-2">
        {fields.map((field) => (
          <InfoRow
            key={field.name}
            label={field.label}
            value={
              isEditing ? <Input defaultValue={field.value} className="max-w-xl" /> : field.value
            }
            className="[&>span:first-child]:w-60"
          />
        ))}

        <InfoNote icon={Info} tone="success" className="mt-2">
          {text.note}
        </InfoNote>
      </CardContent>
    </Card>
  );
};
