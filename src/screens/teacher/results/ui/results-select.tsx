import { FilterSelect } from "@/shared/components";

type ResultsSelectProps = {
  value: string;
  options: string[];
  onChange: (value: string) => void;
};

export const ResultsSelect = ({ onChange, options, value }: ResultsSelectProps) => {
  return <FilterSelect value={value} options={options} onChange={onChange} className="w-full" />;
};
