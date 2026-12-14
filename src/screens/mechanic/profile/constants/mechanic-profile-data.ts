import type { MechanicProfileData } from "../types/mechanic-profile-types";

export const mechanicProfileData: MechanicProfileData = {
  name: "Волков Игорь Петрович",
  initials: "ВИ",
  position: "Главный механик",
  department: "Технический отдел / Автодром «Северный»",
  phone: "+7 (495) 821-44-18",
  email: "i.volkov@autodrive-school.ru",
  note: "Служебное примечание: изменение персональных и квалификационных сведений осуществляется через отдел кадров автошколы на основании подтверждающих документов.",
  qualification: {
    status: "ДЕЙСТВИТЕЛЬНО",
    document: "Удостоверение контролёра технического состояния ТС",
    number: "№ 048291",
    validUntil: "до 14.08.2027",
    note: "Право подписи путевых листов и актов ТО подтверждено.",
  },
};
