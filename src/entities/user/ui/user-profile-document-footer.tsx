import { Car, FolderArchive } from "lucide-react";

import { Card, CardContent } from "@/shared/components";

export type UserProfileDocumentFooterText = {
  areaLabel: string;
  archiveLabel: string;
  archiveNote: string;
};

type UserProfileDocumentFooterProps = {
  text: UserProfileDocumentFooterText;
};

export const UserProfileDocumentFooter = ({ text }: UserProfileDocumentFooterProps) => {
  return (
    <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
      <Card className="border-slate-200 h-full">
        <CardContent className="p-4 flex items-center gap-3">
          <div className="w-12 h-12 bg-slate-100 rounded flex items-center justify-center shrink-0">
            <Car className="w-6 h-6 text-slate-500" />
          </div>
          <div>
            <div className="text-xs uppercase font-semibold text-slate-400">{text.areaLabel}</div>
            <div className="font-bold text-sm text-slate-900">Автодром «Северный»</div>
            <div className="text-xs text-slate-500">г. Гомель, ул. Речицкий просп. 11</div>
          </div>
        </CardContent>
      </Card>

      <Card className="border-slate-200 h-full">
        <CardContent className="p-4 flex items-center gap-3">
          <div className="w-12 h-12 bg-slate-100 rounded flex items-center justify-center shrink-0">
            <FolderArchive className="w-6 h-6 text-slate-500" />
          </div>
          <div>
            <div className="text-xs uppercase font-semibold text-slate-400">
              {text.archiveLabel}
            </div>
            <div className="font-bold text-sm text-slate-900">Пакет документов № 842</div>
            <div className="text-xs text-slate-500">{text.archiveNote}</div>
          </div>
        </CardContent>
      </Card>
    </div>
  );
};
