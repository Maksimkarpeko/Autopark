export type DocumentType = "passport" | "medical" | "other";

export type DocumentRequest = {
  type: DocumentType;
  number: string;
  issuedAt: string;
  issuedBy: string;
  validUntil: string;
};

export type DocumentResponse = {
  id: number;
  type: DocumentType;
  number: string;
  issuedAt: string | null;
  issuedBy: string | null;
  validUntil: string | null;
};
