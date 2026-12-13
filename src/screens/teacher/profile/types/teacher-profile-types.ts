export type PersonalData = {
  fullName: string;
  position: string;
  department: string;
  workPhone: string;
  corporateEmail: string;
};

export type QualificationData = {
  status: string;
  document: string;
  validUntil: string;
  signature: string;
};

export type TeacherProfileData = {
  personal: PersonalData;
  qualification: QualificationData;
};

export type TeacherQualificationTypeText = {
  title: string;
  statusLabel: string;
  documentLabel: string;
  validUntilLabel: string;
  signatureLabel: string;
  note: string;
};

export type TeacherPersonalDataTypeText = {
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
