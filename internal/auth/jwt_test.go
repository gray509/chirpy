package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func Testjwt(t *testing.T) {
	userID1 := uuid.New()
	userID2 := uuid.New()
	secretkey1 := "secretkey1"
	secretkey2 := "secretkey2"
	if err != nil {
		t.Fatal(err)
	}
	jwt1, _ := MakeJWT(userID1, secretkey1, expireTime)
	jwt2, _ := MakeJWT(userID2, secretkey2, expireTime)

	test := []struct {
		name string
		id uuid.UUID
		key string
		expireTime time.Duration
	}{
		name: "Valid JWT",
		id : userID1,
		key: secretkey1,
		expireTime: expireTime,
	},
	{
		name: "Invalid JWT",
		id : userID1,
		key: secretkey1,
		expireTime: expireTime,
	}

}
