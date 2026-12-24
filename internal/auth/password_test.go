package auth

import "testing"

func TestPassword(t *testing.T) {
	h := HashPassword("senha de teste")
	if !CheckPassword(h, "senha de teste") {
		t.Fatal("right password rejected")
	}
	if CheckPassword(h, "senha de testE") || CheckPassword("", "x") || CheckPassword("$argon2id$v=19$m=1$x$y", "x") {
		t.Fatal("wrong password or malformed hash accepted")
	}
	if h == HashPassword("senha de teste") {
		t.Fatal("salt is not random")
	}
}
