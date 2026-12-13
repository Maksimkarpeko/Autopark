import { CheckCircle2, ClipboardList } from "lucide-react";

import {
  Badge,
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Input,
} from "@/shared/components";

import { instructorConsumablesData } from "../constants/instructor-consumables-data";
import { instructorConsumablesPageText } from "../constants/instructor-consumables-page-text";

export const ConsumableEntryForm = () => {
  const text = instructorConsumablesPageText.form;

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between border-b border-slate-100 pb-3">
        <CardTitle className="flex items-center gap-2 text-sm font-semibold text-slate-900">
          <ClipboardList size={16} className="text-emerald-700" />
          {text.title}
        </CardTitle>
        <Badge variant="secondary" className="bg-slate-100 text-slate-600">
          {text.formNumber}
        </Badge>
      </CardHeader>

      <CardContent className="space-y-4 pt-4">
        <p className="rounded-lg bg-slate-50 p-3 text-xs leading-5 text-slate-500">{text.note}</p>

        <div className="space-y-1">
          <span className="text-xs font-medium text-slate-600">{text.materialLabel}</span>
          <Input defaultValue="Бензин АИ-95" />
          <span className="text-[0.65rem] text-slate-400">Справочник</span>
        </div>

        <div className="grid grid-cols-2 gap-3">
          <div className="space-y-1">
            <span className="text-xs font-medium text-slate-600">{text.amountLabel}</span>
            <Input defaultValue="40,00" />
            <span className="flex items-center gap-1 text-[0.65rem] text-emerald-700">
              <CheckCircle2 size={12} />
              {text.valid}
            </span>
          </div>
          <div className="space-y-1">
            <span className="text-xs font-medium text-slate-600">{text.unitLabel}</span>
            <Input defaultValue="литры (л)" />
          </div>
        </div>

        <div className="grid grid-cols-2 gap-3">
          <div className="space-y-1">
            <span className="text-xs font-medium text-slate-600">{text.dateLabel}</span>
            <Input defaultValue="21.05.2024" />
          </div>
          <div className="space-y-1">
            <span className="text-xs font-medium text-slate-600">{text.vehicleLabel}</span>
            <Input readOnly value={instructorConsumablesData.vehicle} />
          </div>
        </div>

        <div className="space-y-1">
          <span className="text-xs font-medium text-slate-600">{text.commentLabel}</span>
          <textarea
            className="min-h-24 w-full rounded-lg border border-input bg-transparent p-2.5 text-sm"
            defaultValue={text.commentDefault}
          />
          <span className="text-right text-[0.65rem] text-slate-400">{text.hint}</span>
        </div>

        <div className="flex gap-2">
          <Button type="button" className="flex-1 bg-emerald-800 text-white hover:bg-emerald-900">
            <CheckCircle2 size={14} />
            {text.save}
          </Button>
          <Button type="button" variant="outline" className="flex-1">
            {text.cancel}
          </Button>
        </div>
      </CardContent>
    </Card>
  );
};
