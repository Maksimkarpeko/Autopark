export const teacherExamsPageText = {
  breadcrumb: "Учебный отдел / Теоретическая подготовка",
  searchPlaceholder: "Поиск курсанта...",
  filter: "Фильтр",
  filterOptions: {
    all: "Все курсанты",
    passed: "Сдавшие",
    failed: "Не сдавшие",
    expected: "Ожидающие",
    absent: "Неявившиеся",
  },
  table: {
    title: "Ведомость аттестации",
    studentsCount: "курсантов",
    columns: {
      index: "№",
      student: "ФИО курсанта",
      ticket: "Билет",
      errors: "Ошибки",
      result: "Результат",
      comment: "Комментарий экзаменатора",
      gai: "Допуск ГИБДД",
    },
    ticketPrefix: "№",
    results: {
      passed: "СДАН",
      failed: "НЕ СДАН",
      expected: "ОЖИДАЕТСЯ",
      absent: "НЕ ЯВИЛСЯ",
    },
    gai: {
      admitted: "Допущен",
      retake: "Пересдача",
      inProgress: "В процессе",
      reserve: "Резервный день",
    },
    errorsLabel: "ошибок",
    errorOptions: ["0 ошибок", "1 ошибка", "2 ошибки", "3+ ошибок", "—"],
  },
  actions: {
    print: "Печать аттестационной ведомости (PDF)",
    sign: "Сохранить и подписать протокол ЭЦП",
  },
  summary: {
    performanceLabel: "Успеваемость группы",
    averageTimeLabel: "Среднее время ответа",
    difficultTopicLabel: "Сложные темы группы",
  },
};
