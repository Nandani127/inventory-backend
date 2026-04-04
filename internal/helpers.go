package internal

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// ── Timezone ──────────────────────────────────────────────────────────────────

var IST = time.FixedZone("IST", 5*60*60+30*60)

func FormatTime(t pgtype.Timestamptz) *string {
	if !t.Valid {
		return nil
	}
	s := t.Time.In(IST).Format("2006-01-02T15:04:05Z07:00")
	return &s
}

// ── Password ──────────────────────────────────────────────────────────────────

func aesKey() string {
	k := os.Getenv("AES_SECRET_KEY")
	if k == "" {
		k = "DJhtnmW1w3GUGMguf6qj2e0kTwnM1kpc"
	}
	return k
}

func EncryptPassword(password string) (string, error) {
	key := aesKey()
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return "", errors.New("invalid AES key length")
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}
	ct := make([]byte, aes.BlockSize+len(password))
	iv := ct[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}
	cipher.NewCFBEncrypter(block, iv).XORKeyStream(ct[aes.BlockSize:], []byte(password))
	return base64.URLEncoding.EncodeToString(ct), nil
}

func DecryptPassword(encrypted string) (string, error) {
	key := aesKey()
	ct, err := base64.URLEncoding.DecodeString(encrypted)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}
	if len(ct) < aes.BlockSize {
		return "", errors.New("ciphertext too short")
	}
	iv := ct[:aes.BlockSize]
	ct = ct[aes.BlockSize:]
	cipher.NewCFBDecrypter(block, iv).XORKeyStream(ct, ct)
	return string(ct), nil
}

// ── JWT ───────────────────────────────────────────────────────────────────────

func JWTSecret() []byte {
	s := os.Getenv("JWT_SECRET")
	if s == "" {
		s = "DJhtnmW1w3GUGMguf6qj2e0kTwnM1kpcL1BGnsn0S7I="
	}
	return []byte(s)
}

// ── Barcode ───────────────────────────────────────────────────────────────────

// GenerateRollBarcode produces a deterministic barcode for a (productID, standardLength) pair.
// Format: ROL-<12 hex chars uppercase>
func GenerateRollBarcode(productID int32, standardLength pgtype.Numeric) string {
	identity := fmt.Sprintf("%d|%s", productID, NormalizeNumeric(standardLength))
	hash := sha1.Sum([]byte(identity))
	return "ROL-" + strings.ToUpper(hex.EncodeToString(hash[:6]))
}

// GenerateUniqueRollBarcode produces a unique barcode for an individual physical roll.
// Format: ROL-<4 hex product prefix><8 random hex uppercase>
func GenerateUniqueRollBarcode(productID int32, standardLength pgtype.Numeric) (string, error) {
	identity := fmt.Sprintf("%d|%s", productID, NormalizeNumeric(standardLength))
	hash := sha1.Sum([]byte(identity))
	prefix := strings.ToUpper(hex.EncodeToString(hash[:2]))
	rb := make([]byte, 4)
	if _, err := rand.Read(rb); err != nil {
		return "", err
	}
	return "ROL-" + prefix + strings.ToUpper(hex.EncodeToString(rb)), nil
}

// ── Numeric helpers ───────────────────────────────────────────────────────────

func NormalizeNumeric(v pgtype.Numeric) string {
	if !v.Valid || v.Int == nil {
		return "0"
	}
	neg := v.Int.Sign() < 0
	abs := new(big.Int).Abs(v.Int)
	text := abs.String()

	if v.Exp == 0 {
		if neg {
			return "-" + text
		}
		return text
	}
	if v.Exp > 0 {
		text += strings.Repeat("0", int(v.Exp))
		if neg {
			return "-" + text
		}
		return text
	}
	scale := int(-v.Exp)
	if len(text) <= scale {
		text = strings.Repeat("0", scale-len(text)+1) + text
	}
	dec := len(text) - scale
	intPart := text[:dec]
	fracPart := strings.TrimRight(text[dec:], "0")
	if fracPart == "" {
		if neg {
			return "-" + intPart
		}
		return intPart
	}
	r := intPart + "." + fracPart
	if neg {
		return "-" + r
	}
	return r
}

// MultiplyNumericByFloat multiplies a pgtype.Numeric by a raw float64 length value.
// Used to compute total_length when adding initial stock.
func MultiplyNumericByInt32(value pgtype.Numeric, multiplier int32) pgtype.Numeric {
	if !value.Valid || value.Int == nil {
		return pgtype.Numeric{}
	}
	result := new(big.Int).Mul(value.Int, big.NewInt(int64(multiplier)))
	return pgtype.Numeric{Int: result, Exp: value.Exp, Valid: true}
}
