import { authText } from "@/features/auth";

export const authorizationPageText = {
  brand: {
    title: "АВТОШКОЛА",
    subtitle: "Система управления обучением",
  },
  badge: "Личный кабинет",
  title: {
    registration: "Регистрация в системе",
    login: "Вход в систему",
  },
  subtitle: {
    registration: "Создайте учетную запись для доступа к возможностям автошколы.",
    login: "Войдите в личный кабинет, чтобы продолжить работу с системой.",
  },
  switchPrompt: {
    registration: "Уже есть учетная запись?",
    login: "Еще нет учетной записи?",
  },
  switchAction: {
    registration: "Войти в личный кабинет",
    login: authText.signUp,
  },
  footer: {
    system: "Государственная система обучения",
    school: "Автошкола",
  },
} as const;
