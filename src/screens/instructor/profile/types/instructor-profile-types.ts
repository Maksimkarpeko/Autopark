export type InstructorProfileData = {
  name: string;
  initials: string;
  position: string;
  categoryLabel: string;
  status: string;
  experience: string;
  experienceSince: string;
  drivingExperience: string;
  drivingNote: string;
  personal: {
    tabularNumber: string;
    phone: string;
    email: string;
    license: string;
    certificate: string;
    baseAutodrome: string;
  };
  vehicle: {
    model: string;
    plate: string;
    type: string;
    transmission: string;
    status: string;
    sts: string;
    equipment: string;
    gaiMark: string;
    maintenance: string;
  };
  note: string;
};
