package password

import "golang.org/x/crypto/bcrypt"

// Hash turns a plain password into a bcrypt hash that is safe to store in the
// database. The raw password should never be saved.
func Hash(plain string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// Verify compares a stored bcrypt hash with a login password.
func Verify(hash string, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
