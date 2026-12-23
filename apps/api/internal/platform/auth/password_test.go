package auth_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"museum-portal/api/internal/platform/auth"
)

func TestArgon2id_HashAndVerify(t *testing.T) {
	hasher := auth.NewArgon2idHasher()

	hash, err := hasher.Hash("correct-horse-battery-staple")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(hash, "$argon2id$v=19$"))

	ok, err := hasher.Verify("correct-horse-battery-staple", hash)
	require.NoError(t, err)
	assert.True(t, ok)

	ok, err = hasher.Verify("wrong-password", hash)
	require.NoError(t, err)
	assert.False(t, ok)
}

func TestArgon2id_HashUsesUniqueSalt(t *testing.T) {
	hasher := auth.NewArgon2idHasher()

	h1, err := hasher.Hash("same-password")
	require.NoError(t, err)
	h2, err := hasher.Hash("same-password")
	require.NoError(t, err)

	assert.NotEqual(t, h1, h2)
}

func TestArgon2id_VerifyMalformedHash(t *testing.T) {
	hasher := auth.NewArgon2idHasher()

	for _, malformed := range []string{
		"",
		"not-a-hash",
		"$bcrypt$v=19$m=65536,t=3,p=2$aaaa$bbbb",
		"$argon2id$v=18$m=65536,t=3,p=2$aaaa$bbbb",
		"$argon2id$v=19$badparams$aaaa$bbbb",
		"$argon2id$v=19$m=65536,t=3,p=2$%%%$bbbb",
		"$argon2id$v=19$m=65536,t=3,p=2$aaaa$%%%",
	} {
		ok, err := hasher.Verify("password", malformed)
		assert.False(t, ok, "expected false for %q", malformed)
		assert.Error(t, err, "expected error for %q", malformed)
	}
}

func TestArgon2id_VerifyDummy(t *testing.T) {
	hasher := auth.NewArgon2idHasher()

	assert.NoError(t, hasher.VerifyDummy("any-password"))
}
