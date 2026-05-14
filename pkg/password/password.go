package password

import (
    "fmt"

    "golang.org/x/crypto/bcrypt"
)

// Hash hashing text menggunakan bcrypt
func Hash(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return "", fmt.Errorf("failed to hash password: %w", err)
    }
    return string(bytes), nil
}

// Check membandingkan password plain dengan hashed
func Check(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
