package config

import "os"

func GetJWTSecret() string {
	s := os.Getenv("JWT_SECRET")
	if s == "" {
		s = "default_secret_change_me"
	}
	return s
}
