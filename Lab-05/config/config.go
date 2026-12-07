package config

import "os"

// Getenv повертає значення змінної середовища або значення за замовчуванням.
func Getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
