import type { ExamResultType } from "@/entities/exam";

export const examPageText = {
  eyebrow: "Академическая ведомость • Аттестационный протокол",
  title: "Экзамены и квалификационные испытания",
  accessLabel: "Текущий допуск к аттестации:",
  accessValue: "Подтверждён учебной частью",
  sessionsTitle: "График экзаменационных сессий",
  sessionsAside: "Сессия № 05-24 • Этап: допуск и госаккредитация",
  sessionsTableColumns: {
    dateTime: "Дата и время",
    title: "Наименование испытания",
    location: "Локация / база",
    status: "Статус допуска",
  },
  resultsTitle: "Результаты обучения и промежуточных зачётов",
  resultsTableColumns: {
    date: "Дата",
    type: "Тип",
    title: "Название / тема",
    result: "Результат",
    comment: "Комментарий / балл",
  },
  resultsSummaryLabels: {
    total: "Всего зачётов",
    passed: "Успешно",
    pending: "В процессе",
  },
  resultsFilters: [
    { id: "all", label: "Все результаты" },
    { id: "theory", label: "Теоретические занятия" },
    { id: "practice", label: "Практические занятия" },
    { id: "exam", label: "Экзамены" },
  ] satisfies { id: ExamResultType | "all"; label: string }[],
  resultsSignature:
    "Все результаты подтверждены электронной подписью старшего преподавателя автошколы.",
  resultsUpdatedAt: "Обновлено: 20.05.2024, 18:30 (МСК)",
};
