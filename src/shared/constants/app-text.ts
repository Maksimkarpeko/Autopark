export const APP_TEXT = {
  header: {
    title: "Автошкола",
  },
  authActions: {
    signUp: "Зарегистрироваться на обучение",
    signIn: "Вход в личный кабинет",
  },
  errors: {
    getCookieItem: (name: string) => `Ошибка при получении значения из cookie по ключу "${name}":`,
  },
} as const;
