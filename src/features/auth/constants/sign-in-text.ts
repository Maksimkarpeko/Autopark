import { authText } from "./auth-text";

export const signInText = {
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
  },
  remember: "Запомнить меня",
  forgotPassword: "Забыли пароль?",
  submit: {
    pending: authText.pending,
    action: authText.signIn,
  },
} as const;
