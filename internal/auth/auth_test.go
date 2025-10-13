package auth

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCreateHash(t *testing.T) {
	hashRX, err := regexp.Compile(`^\$argon2id\$v=19\$m=65536,t=1,p=[0-9]{1,4}\$[A-Za-z0-9+/]{22}\$[A-Za-z0-9+/]{43}$`)
	if err != nil {
		t.Fatal(err)
	}

	hash1, err := HashPassword("pa$$word")
	if err != nil {
		t.Fatal(err)
	}

	if !hashRX.MatchString(hash1) {
		t.Errorf("hash %q not in correct format", hash1)
	}

	hash2, err := HashPassword("pa$$word")
	if err != nil {
		t.Fatal(err)
	}

	if strings.Compare(hash1, hash2) == 0 {
		t.Error("hashes must be unique")
	}
}
func TestComparePasswordAndHash(t *testing.T) {
	hash, err := HashPassword("pa$$word")
	if err != nil {
		t.Fatal(err)
	}

	match, err := CheckPasswordHash("pa$$word", hash)
	if err != nil {
		t.Fatal(err)
	}

	if !match {
		t.Error("expected password and hash to match")
	}

	match, err = CheckPasswordHash("otherPa$$word", hash)
	if err != nil {
		t.Fatal(err)
	}

	if match {
		t.Error("expected password and hash to not match")
	}
}

func TestJwt(t *testing.T) {
	userID1 := uuid.New()
	secretkey1 := "secretkey1"
	secretkey2 := "secretkey2"
	duration1, _ := time.ParseDuration("3000ms")
	duration2, _ := time.ParseDuration("3ms")
	sleep, _ := time.ParseDuration("100ms")

	token300ms, err := MakeJWT(userID1, secretkey1, duration1)
	if err != nil {
		t.Fatal(err)
	}
	token3ms, err := MakeJWT(userID1, secretkey1, duration2)
	if err != nil {
		t.Fatal(err)
	}

	if err != nil {
		t.Fatal(err)
	}
	test := []struct {
		name    string
		id      uuid.UUID
		key     string
		token   string
		wantErr bool
	}{{
		name:    "Valid JWT",
		id:      userID1,
		key:     secretkey1,
		token:   token300ms,
		wantErr: false,
	},
		{
			name:    "Invalid JWT",
			id:      userID1,
			key:     secretkey2,
			token:   token300ms,
			wantErr: true,
		},
		{
			name:    "Expired JWT",
			id:      userID1,
			key:     secretkey1,
			token:   token3ms,
			wantErr: true,
		},
	}

	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			time.Sleep(sleep)
			_, err := ValidateJWT(tt.token, tt.key)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateJWT() error = %v, wantErr %v or Id does not match", err, tt.wantErr)
			}

		})
	}
}
