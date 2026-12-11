import { Info, Pencil, Save, UserRound } from "lucide-react";

import { Button, Card, CardContent, CardHeader, CardTitle, Input } from "@/shared/components";

import type { PersonalData } from "../constants/teacher-profile-data";

type PersonalDataCardProps = {
  data: PersonalData;
  text: {
    title: string;
    edit: string;
    save: string;
    fields: {
      fullName: string;
      position: string;
      department: string;
      workPhone: string;
      corporateEmail: string;
    };
    note: string;
  };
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
          <div
            key={field.name}
            className="flex flex-wrap items-center gap-x-6 gap-y-1 border-b border-slate-100 py-3 last:border-b-0"
          >
            <span className="w-60 shrink-0 text-xs text-slate-500">{field.label}</span>

            {isEditing ? (
              <Input defaultValue={field.value} className="max-w-xl" />
            ) : (
              <span className="text-sm text-slate-900">{field.value}</span>
            )}
          </div>
        ))}

        <div className="mt-2 flex items-start gap-2 rounded-lg border border-slate-200 bg-[#f4f4fc] px-4 py-3 text-xs leading-5 text-slate-600">
          <Info className="mt-0.5 size-4 shrink-0 text-emerald-700" />
          <span>{text.note}</span>
        </div>
      </CardContent>
    </Card>
  );
};
