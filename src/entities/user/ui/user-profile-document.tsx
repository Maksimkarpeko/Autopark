import { Award, Calendar, Car, FileText, GraduationCap, Users } from "lucide-react";

import { Badge, Card, CardContent, CardHeader, CardTitle } from "@/shared/components";

import type { UserProfileDocumentData } from "../constants/user-profile-data";
import type { UserProfileDocumentText } from "../constants/user-profile-text";

type UserProfileDocumentProps = {
  text: UserProfileDocumentText;
  data: UserProfileDocumentData;
};

export const UserProfileDocument = ({ data, text }: UserProfileDocumentProps) => {
  return (
    <Card className="border-slate-200">
      <CardHeader className="flex flex-row items-center justify-between pb-2 border-b border-slate-100">
        <div className="flex items-center gap-2">
          <FileText className="w-5 h-5 text-slate-600" />
          <CardTitle className="text-base font-bold">{text.blockTitle}</CardTitle>
        </div>
        <span className="text-xs font-semibold text-slate-500">{text.branch}</span>
      </CardHeader>
      <CardContent className="pt-4 space-y-4">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
          <div className="p-3 bg-slate-50 rounded-lg border border-slate-100">
            <div className="text-xs text-slate-500">{text.contractLabel}</div>
            <div className="font-semibold text-sm text-slate-900 mt-1 flex items-center justify-between">
              <span>{data.contract}</span>
              <FileText className="w-4 h-4 text-slate-400" />
            </div>
          </div>

          <div className="p-3 bg-slate-50 rounded-lg border border-slate-100">
            <div className="text-xs text-slate-500">{text.groupLabel}</div>
            <div className="font-semibold text-sm text-slate-900 mt-1 flex items-center justify-between">
              <span>{data.group}</span>
              <Users className="w-4 h-4 text-slate-400" />
            </div>
          </div>

          <div className="p-3 bg-slate-50 rounded-lg border border-slate-100">
            <div className="text-xs text-slate-500">{text.categoryLabel}</div>
            <div className="font-semibold text-sm text-slate-900 mt-1 flex items-center justify-between">
              <span>{data.category}</span>
              <Car className="w-4 h-4 text-slate-400" />
            </div>
          </div>

          <div className="p-3 bg-slate-50 rounded-lg border border-slate-100">
            <div className="text-xs text-slate-500">{text.completionLabel}</div>
            <div className="font-semibold text-sm text-slate-900 mt-1 flex items-center justify-between">
              <span>{data.completion}</span>
              <Calendar className="w-4 h-4 text-slate-400" />
            </div>
          </div>

          <div className="p-3 bg-slate-50 rounded-lg border border-slate-100">
            <div className="text-xs text-slate-500">{text.theoryTeacherLabel}</div>
            <div className="font-semibold text-sm text-slate-900 mt-1 flex items-center justify-between">
              <span className="flex items-center gap-1">
                <GraduationCap className="w-4 h-4 text-slate-400" /> {data.theoryTeacher}
              </span>
              <span className="text-xs text-slate-400">{data.classroom}</span>
            </div>
          </div>

          <div className="p-3 bg-slate-50 rounded-lg border border-slate-100">
            <div className="text-xs text-slate-500">{text.instructorLabel}</div>
            <div className="font-semibold text-sm text-slate-900 mt-1 flex items-center justify-between">
              <span className="flex items-center gap-1">
                <Award className="w-4 h-4 text-slate-400" /> {data.instructor}
              </span>
              <span className="text-xs text-slate-400">{data.experience}</span>
            </div>
          </div>
        </div>

        <div className="p-3 bg-slate-50 rounded-lg border border-slate-100 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="p-2 bg-white rounded border border-slate-200">
              <Car className="w-5 h-5 text-slate-600" />
            </div>
            <div>
              <div className="font-bold text-sm text-slate-900">{data.carModel}</div>
              <div className="text-xs text-slate-500">{text.carNote}</div>
            </div>
          </div>
          <Badge variant="outline" className="font-mono bg-white text-slate-800 border-slate-300">
            {data.carPlate}
          </Badge>
        </div>
      </CardContent>
    </Card>
  );
};
