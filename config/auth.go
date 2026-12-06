package config

import (
	"fmt"
	"regexp"

	"golang.org/x/crypto/bcrypt"
)

type auth struct {
	Authentication bool
	Username       string
	Password       string
}

func (a *auth) isBcryptHash() bool {
	// A bcrypt hash starts with $2a$ followed by the cost and the hash body
	pattern := `^\$2a\$[0-9]{1,2}\$[A-Za-z0-9./]{53}$`
	matched, err := regexp.MatchString(pattern, a.Password)
	if err != nil {
		fmt.Println("Error matching regex:", err)
		return false
	}
	return matched
}

func (a *auth) encodePassword() string {
	hash, _ := bcrypt.GenerateFromPassword([]byte(a.Password), bcrypt.DefaultCost) // encode the password
	encodePWD := string(hash)                                                      // password stored in the config; each hash differs, but only one is needed
	return encodePWD
}

func (a *auth) AuthUser(u string, p string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(a.Password), []byte(p))
	if u == Cfg.Auth.Username && err == nil {
		return true
	}
	return false
}

func (a *auth) RequireAuth() bool {
	return a.Authentication && a.Username != "" && a.Password != ""
}
