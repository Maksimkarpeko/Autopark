import { authText } from "./auth-text";

const nameMinLengthMessage = "Минимум 2 символа";

export const signUpText = {
  firstName: {
    label: "Имя",
    prompt: "Введите имя",
    minLength: nameMinLengthMessage,
    minLengthDetailed: "Имя должно содержать минимум 2 символа",
    invalid: "Имя содержит недопустимые символы",
  },
  lastName: {
    label: "Фамилия",
    prompt: "Введите фамилию",
    minLength: nameMinLengthMessage,
    minLengthDetailed: "Фамилия должна содержать минимум 2 символа",
    invalid: "Фамилия содержит недопустимые символы",
  },
  email: {
    label: authText.emailLabel,
    placeholder: authText.emailPlaceholder,
    required: authText.emailRequired,
    invalid: authText.emailInvalid,
  },
  password: {
    label: authText.passwordLabel,
    placeholder: authText.passwordPrompt,
    required: authText.passwordPrompt,
    minLength: "Пароль должен содержать минимум 8 символов",
    hint: "Используйте не менее 8 символов.",
    letter: "Пароль должен содержать хотя бы одну букву",
    digit: "Пароль должен содержать хотя бы одну цифру",
  },
  submit: {
    pending: authText.pending,
    action: authText.signUp,
  },
} as const;
