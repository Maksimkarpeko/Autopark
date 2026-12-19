export type ContractStatus = "active" | "completed" | "terminated";

export type ContractRequest = {
  number: string;
  signedAt: string;
  price: number;
  status: ContractStatus;
  note: string;
  archiveNumber: string;
  pdnConsentReceived: boolean;
};

export type ContractResponse = {
  id: number;
  studentId: number;
  number: string;
  signedAt: string;
  price: number;
  status: ContractStatus;
  note: string | null;
  archiveNumber: string | null;
  pdnConsentReceived: boolean;
};
