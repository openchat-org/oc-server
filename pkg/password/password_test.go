
package password

import (
	"errors"
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	rawPassword := "StrongPassword@123"

	hash, err := Hash(rawPassword)
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}

	if hash == "" {
		t.Fatal("Hash() returned empty hash")
	}

	ok, err := Verify(rawPassword, hash)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}

	if !ok {
		t.Fatal("Verify() expected true")
	}

	ok, err = Verify("WrongPassword@123", hash)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}

	if ok {
		t.Fatal("Verify() expected false")
	}
}

func TestHashGeneratesDifferentSalt(t *testing.T) {
	password := "StrongPassword@123"

	hash1, err := Hash(password)
	if err != nil {
		t.Fatal(err)
	}

	hash2, err := Hash(password)
	if err != nil {
		t.Fatal(err)
	}

	if hash1 == hash2 {
		t.Fatal("expected different hashes for the same password")
	}
}

func TestEmptyPassword(t *testing.T) {
	_, err := Hash("")
	if !errors.Is(err, ErrEmptyPassword) {
		t.Fatalf("expected ErrEmptyPassword, got %v", err)
	}

	_, err = Verify("", "$invalid$")
	if !errors.Is(err, ErrEmptyPassword) {
		t.Fatalf("expected ErrEmptyPassword, got %v", err)
	}
}

func TestInvalidHash(t *testing.T) {
	tests := []string{
		"",
		"$invalid$",
		"$argon2i$v=19$m=65536,t=3,p=2$salt$hash",
		"$argon2id$v=19$m=999999999,t=3,p=2$salt$hash",
		"$argon2id$v=19$m=65536,t=999,p=2$salt$hash",
		"$argon2id$v=19$m=65536,t=3,p=999$salt$hash",
		"$argon2id$v=19$m=65536,t=3,p=2$invalid$invalid",
	}

	for _, hash := range tests {
		t.Run(hash, func(t *testing.T) {
			_, err := Verify("password", hash)
			if !errors.Is(err, ErrInvalidHash) {
				t.Fatalf("expected ErrInvalidHash, got %v", err)
			}
		})
	}
}

func TestNeedsRehash(t *testing.T) {
	hash, err := Hash("StrongPassword@123")
	if err != nil {
		t.Fatal(err)
	}

	needsRehash, err := NeedsRehash(hash)
	if err != nil {
		t.Fatal(err)
	}

	if needsRehash {
		t.Fatal("current hash should not need rehash")
	}

	oldHash := "$argon2id$v=19$m=32768,t=2,p=1$c2FsdHNhbHQ$" +
		"MTIzNDU2Nzg5MDEyMzQ1Njc4OTAxMjM0NTY3ODkwMTI"

	needsRehash, err = NeedsRehash(oldHash)
	if err != nil {
		t.Fatal(err)
	}

	if !needsRehash {
		t.Fatal("old hash should need rehash")
	}
}
