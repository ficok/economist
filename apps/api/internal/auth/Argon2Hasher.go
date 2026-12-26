package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type Argon2Hasher struct{}

func NewArgon2Hasher() *Argon2Hasher {
	return &Argon2Hasher{}
}

func (h *Argon2Hasher) Hash(plain string) (string, error) {
	salt := make([]byte, 16)
	_, err := rand.Read(salt)

	if err != nil {
		fmt.Println("salt generation error")
		return "", err
	}

	var time uint32 = 2
	var memory uint32 = 19 * 1024
	var threads uint8 = 1
	var keyLen uint32 = 32

	key := argon2.IDKey([]byte(plain), salt, time, memory, threads, keyLen)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Key := base64.RawStdEncoding.EncodeToString(key)

	hashed := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, memory, time, threads, b64Salt, b64Key)

	return hashed, nil
}

func (h *Argon2Hasher) HashWithModel(plain string, passwordModel PasswordModel) (*PasswordModel, error) {
	key := argon2.IDKey(
		[]byte(plain),
		passwordModel.Salt,
		uint32(passwordModel.Time),
		uint32(passwordModel.Memory),
		uint8(passwordModel.Threads),
		uint32(passwordModel.KeyLen))

	newModel := passwordModel
	newModel.Key = key

	return &newModel, nil
}

func (h *Argon2Hasher) Decode(hashed string) (*PasswordModel, error) {
	// parts[0] = ""
	// parts[1] = "argon2id"
	// parts[2] = "v=19"
	// parts[3] = "m=19456,t=2,p=1"
	// parts[4] = base64 salt
	// parts[5] = base64 key
	parts := strings.Split(hashed, "$")
	var memory int
	var time int
	var threads int
	var version int

	if len(parts) != 6 {
		return nil, errors.New("malformed hash, doesn't have 6 parts")
	}
	if parts[1] != "argon2id" {
		return nil, errors.New("unsupported password hash algorithm")
	}

	parsed, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads)
	if err != nil {
		fmt.Println("parsing error")
		return nil, err
	}

	parsed, err = fmt.Sscanf(parts[2], "v=%d", &version)

	if err != nil {
		fmt.Println("parsing error")
		return nil, err
	}

	if parsed != 1 {
		return nil, errors.New("malformed argon2 version")
	}
	if version != argon2.Version {
		return nil, errors.New("unsupported argon2 version")
	}
	if memory < 1024 || memory > 1024*1024 || time < 1 || time > 10 || threads < 1 || threads > 16 {
		return nil, errors.New("invalid argon2 parameters")
	}

	salt, err := base64.RawStdEncoding.Strict().DecodeString(parts[4])
	if err != nil {
		fmt.Println(fmt.Errorf("base64 salt decoding error: %w", err))
		return nil, err
	}

	key, err := base64.RawStdEncoding.Strict().DecodeString(parts[5])
	if err != nil {
		fmt.Println(fmt.Errorf("base64 key decoding error: %w", err))
		return nil, err
	}

	passwordModel := &PasswordModel{
		Algorithm: parts[1],
		Version:   version,
		Memory:    memory,
		Time:      time,
		Threads:   threads,
		Salt:      salt,
		Key:       key,
		KeyLen:    len(key),
	}

	return passwordModel, nil
}

func (h *Argon2Hasher) Compare(candidate, hashed string) (bool, error) {
	passwordModel, err := h.Decode(hashed)
	if err != nil {
		return false, err
	}

	candidateModel, err := h.HashWithModel(candidate, *passwordModel)
	same := subtle.ConstantTimeCompare(passwordModel.Key, candidateModel.Key)
	if same == 1 {
		return true, nil
	} else {
		return false, nil
	}
}
