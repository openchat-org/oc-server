package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	algorithm = "argon2id"
	version   = argon2.Version

	defaultMemory      uint32 = 64 * 1024
	defaultIterations  uint32 = 3
	defaultParallelism uint8  = 2
	defaultSaltLength         = 16
	defaultKeyLength          = 32

	maxMemory      uint32 = 256 * 1024
	maxIterations  uint32 = 10
	maxParallelism uint32 = 8
)

var (
	ErrEmptyPassword = errors.New("empty password")
	ErrInvalidHash   = errors.New("invalid hash")
)

type params struct {
	Memory      uint32
	Iterations  uint32
	Parallelism uint8
	SaltLength  uint32
	KeyLength   uint32
}

func Hash(password string) (string, error) {
	if password == "" {
		return "", ErrEmptyPassword
	}

	p := params{
		Memory:      defaultMemory,
		Iterations:  defaultIterations,
		Parallelism: defaultParallelism,
		SaltLength:  defaultSaltLength,
		KeyLength:   defaultKeyLength,
	}

	salt := make([]byte, p.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	key := argon2.IDKey(
		[]byte(password),
		salt,
		p.Iterations,
		p.Memory,
		p.Parallelism,
		p.KeyLength,
	)

	b64 := base64.RawStdEncoding

	return fmt.Sprintf(
		"$%s$v=%d$m=%d,t=%d,p=%d$%s$%s",
		algorithm,
		version,
		p.Memory,
		p.Iterations,
		p.Parallelism,
		b64.EncodeToString(salt),
		b64.EncodeToString(key),
	), nil
}

func NeedsRehash(encodedHash string) (bool, error) {
	p, _, _, err := decodeHash(encodedHash)
	if err != nil {
		return false, err
	}

	return p.Memory < defaultMemory ||
		p.Iterations < defaultIterations ||
		p.Parallelism < defaultParallelism ||
		p.SaltLength < defaultSaltLength ||
		p.KeyLength < defaultKeyLength, nil
}

func Verify(password, encodedHash string) (bool, error) {
	if password == "" {
		return false, ErrEmptyPassword
	}

	p, salt, expectedKey, err := decodeHash(encodedHash)
	if err != nil {
		return false, err
	}

	actualKey := argon2.IDKey(
		[]byte(password),
		salt,
		p.Iterations,
		p.Memory,
		p.Parallelism,
		p.KeyLength,
	)

	return subtle.ConstantTimeCompare(actualKey, expectedKey) == 1, nil
}

func decodeHash(encodedHash string) (params, []byte, []byte, error) {
	var zero params

	if len(encodedHash) == 0 || len(encodedHash) > 512 {
		return zero, nil, nil, ErrInvalidHash
	}

	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 ||
		parts[0] != "" ||
		parts[1] != algorithm {
		return zero, nil, nil, ErrInvalidHash
	}

	if parts[2] != fmt.Sprintf("v=%d", version) {
		return zero, nil, nil, ErrInvalidHash
	}

	p, err := parseParams(parts[3])
	if err != nil {
		return zero, nil, nil, err
	}

	b64 := base64.RawStdEncoding

	salt, err := b64.DecodeString(parts[4])
	if err != nil || len(salt) != int(p.SaltLength) {
		return zero, nil, nil, ErrInvalidHash
	}

	key, err := b64.DecodeString(parts[5])
	if err != nil || len(key) != int(p.KeyLength) {
		return zero, nil, nil, ErrInvalidHash
	}

	return p, salt, key, nil
}

func parseParams(value string) (params, error) {
	var p params

	items := strings.Split(value, ",")
	if len(items) != 3 {
		return p, ErrInvalidHash
	}

	values := make(map[string]uint32, 3)

	for _, item := range items {
		key, value, ok := strings.Cut(item, "=")
		if !ok {
			return p, ErrInvalidHash
		}

		if _, exists := values[key]; exists {
			return p, ErrInvalidHash
		}

		n, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return p, ErrInvalidHash
		}

		values[key] = uint32(n)
	}

	if len(values) != 3 {
		return p, ErrInvalidHash
	}

	memory, okM := values["m"]
	iterations, okT := values["t"]
	parallelism, okP := values["p"]

	if !okM || !okT || !okP ||
		iterations == 0 ||
		iterations > maxIterations ||
		memory < 8*parallelism ||
		memory > maxMemory ||
		parallelism == 0 ||
		parallelism > maxParallelism {
		return p, ErrInvalidHash
	}

	p.Memory = memory
	p.Iterations = iterations
	p.Parallelism = uint8(parallelism)

	return p, nil
}
