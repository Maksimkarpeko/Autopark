import { CheckCircle2, User } from "lucide-react";

import { Badge, Card, CardContent, Progress, TitlePage } from "@/shared/components";

import type { UserProfileDetailsData } from "../constants/user-profile-data";
import type { UserProfileDetailsText } from "../constants/user-profile-text";

type UserProfileDetailsProps = {
  text: UserProfileDetailsText;
  data: UserProfileDetailsData;
};

export const UserProfileDetails = ({ data, text }: UserProfileDetailsProps) => {
  return (
    <>
      <TitlePage eyebrow={text.eyebrow} title={text.title} subTitle={text.subtitle} />

      <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
        <Card className="md:col-span-2 border-slate-200 h-full">
          <CardContent className="p-4 flex items-center gap-4">
            <div className="relative">
              <div className="w-16 h-16 rounded-lg bg-slate-200 flex items-center justify-center overflow-hidden">
                <User className="w-10 h-10 text-slate-500" />
              </div>
              <CheckCircle2 className="w-5 h-5 text-emerald-600 absolute -bottom-1 -right-1 bg-white rounded-full" />
            </div>
            <div>
              <h2 className="text-lg font-bold text-slate-900">{data.fullName}</h2>
              <p className="text-xs text-slate-500">{data.courseInfo}</p>
              <div className="flex gap-2 mt-2">
                <Badge variant="secondary" className="text-xs bg-slate-100 text-slate-700">
                  {data.group}
                </Badge>
                <Badge variant="secondary" className="text-xs bg-slate-100 text-slate-700">
                  {data.transmission}
                </Badge>
              </div>
            </div>
            <div className="ml-auto text-right hidden sm:block">
              <div className="text-xs text-slate-400 uppercase font-semibold">
                {text.statusLabel}
              </div>
              <div className="text-sm font-bold text-emerald-600">{text.statusValue}</div>
              <div className="text-xs text-slate-500">{data.validUntil}</div>
            </div>
          </CardContent>
        </Card>

        <Card className="bg-emerald-950 text-white border-none h-full">
          <CardContent className="p-4 space-y-3">
            <div className="flex justify-between items-center text-xs font-medium">
              <span className="uppercase tracking-wider">{text.progressTitle}</span>
              <span className="text-lg font-bold text-emerald-400">{data.progressPercent}%</span>
            </div>
            <Progress value={data.progressPercent} className="h-2 bg-emerald-900" />
            <div className="flex justify-between text-xs text-emerald-200 pt-1 border-t border-emerald-900">
              <span>{data.theory}</span>
              <span>{data.driving}</span>
            </div>
          </CardContent>
        </Card>
      </div>
    </>
  );
};
