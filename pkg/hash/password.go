package hash

import "golang.org/x/crypto/bcrypt"

// Password превращает пароль в необратимый хеш. Соль bcrypt добавляет сам.
func Password(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(b), err
}

// Check сверяет введённый пароль с хешем из базы.
func Check(hashed, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashed), []byte(plain)) == nil
}
