package encryption

import (
	"crypto/rand"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAesECB(t *testing.T) {
	// create a random key
	key := make([]byte, 16)
	_, err := rand.Read(key)
	require.NoError(t, err)

	t.Run("Encode/Decode", func(t *testing.T) {
		cipher, err := NewAesECB(key)
		require.NoError(t, err)

		cipherText, err := cipher.Encrypt([]byte("1234567890123456"))

		require.NoError(t, err)
		require.Len(t, cipherText, 16)

		plainText, err := cipher.Decrypt(cipherText)

		require.NoError(t, err)
		require.Equal(t, "1234567890123456", string(plainText))
	})

	t.Run("Encrypt/Decrypt with wrong value", func(t *testing.T) {
		cipher, err := NewAesECB(key)
		require.NoError(t, err)

		// encrypt

		// longer than 16 bytes
		_, err = cipher.Encrypt([]byte("12345678901234561234567890123456"))
		require.EqualError(t, err, "plain text length must be 16 bytes")

		// shorter than 16 bytes
		_, err = cipher.Encrypt([]byte("123456789012345"))
		require.EqualError(t, err, "plain text length must be 16 bytes")

		// decrypt

		// longer than 16 bytes
		_, err = cipher.Decrypt([]byte("12345678901234561234567890123456"))
		require.EqualError(t, err, "cipher text length must be 16 bytes")

		// shorter than 16 bytes
		_, err = cipher.Decrypt([]byte("123456789012345"))
		require.EqualError(t, err, "cipher text length must be 16 bytes")
	})
}

func TestNewAesECB_KeyLength(t *testing.T) {
	for _, size := range []int{16, 24, 32} {
		cipher, err := NewAesECB(make([]byte, size))
		require.NoError(t, err, "key of %d bytes", size)
		require.NotNil(t, cipher)
	}

	for _, size := range []int{0, 8, 15, 17, 31, 33} {
		cipher, err := NewAesECB(make([]byte, size))
		require.ErrorContains(t, err, "creating cipher", "key of %d bytes", size)
		require.ErrorContains(t, err, "invalid key size", "key of %d bytes", size)
		require.Nil(t, cipher)
	}
}
