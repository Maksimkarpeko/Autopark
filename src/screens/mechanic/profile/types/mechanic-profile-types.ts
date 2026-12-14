export type MechanicProfileData = {
  name: string;
  initials: string;
  position: string;
  department: string;
  phone: string;
  email: string;
  note: string;
  qualification: {
    status: string;
    document: string;
    number: string;
    validUntil: string;
    note: string;
  };
};
