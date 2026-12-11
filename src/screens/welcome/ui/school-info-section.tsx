import { Card, CardContent } from "@/shared/components";

import { welcomePageText } from "../constants/welcome-page-text";

export const SchoolInfoSection = () => {
  return (
    <div className="grid gap-3 sm:grid-cols-3 lg:grid-cols-1">
      <Card className="gap-2 border-[#eceaf8] bg-white py-4 shadow-none">
        <CardContent>
          <div className="flex items-center justify-between text-xs text-slate-500">
            {welcomePageText.schoolInfo.aboutLabel}
            <span className="rounded bg-[#eceeff] px-2 py-1 text-[10px] text-slate-700">
              {welcomePageText.schoolInfo.country}
            </span>
          </div>

          <p className="mt-3 text-sm text-slate-600">
            {welcomePageText.schoolInfo.directionsLabel}
          </p>
          <p className="text-2xl font-semibold tracking-tight">
            {welcomePageText.schoolInfo.directionsValue}
          </p>
          <p className="text-xs leading-5 text-slate-500">
            {welcomePageText.schoolInfo.directionsDescription}
          </p>
        </CardContent>
      </Card>

      <Card className="gap-2 border-[#eceaf8] bg-white py-4 shadow-none">
        <CardContent>
          <p className="text-xs text-slate-500">{welcomePageText.schoolInfo.formatLabel}</p>
          <p className="mt-3 text-2xl font-semibold tracking-tight">
            {welcomePageText.schoolInfo.formatValue}
          </p>
          <p className="text-xs leading-5 text-slate-500">
            {welcomePageText.schoolInfo.formatDescription}
          </p>
        </CardContent>
      </Card>

      <Card className="gap-2 border-[#eceaf8] bg-white py-4 shadow-none">
        <CardContent>
          <p className="text-xs text-slate-500">{welcomePageText.schoolInfo.documentsLabel}</p>
          <p className="mt-3 text-2xl font-semibold tracking-tight">
            {welcomePageText.schoolInfo.documentsValue}
          </p>
          <p className="text-xs leading-5 text-slate-500">
            {welcomePageText.schoolInfo.documentsDescription}
          </p>
        </CardContent>
      </Card>

      <p className="px-1 text-xs text-slate-500 sm:col-span-3 lg:col-span-1">
        {welcomePageText.schoolInfo.note}
      </p>
    </div>
  );
};
