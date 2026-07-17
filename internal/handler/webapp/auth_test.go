package webapp

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// signedInitData builds a valid Telegram initData query string for the given
// bot token and auth_date, using the same HMAC scheme as ValidateInitData.
func signedInitData(botToken string, authDate int64) string {
	vals := map[string]string{
		"auth_date": strconv.FormatInt(authDate, 10),
		"user":      `{"id":42,"first_name":"T"}`,
		"query_id":  "abc",
	}

	var pairs []string
	for k, v := range vals {
		pairs = append(pairs, k+"="+v)
	}
	sort.Strings(pairs)

	secMac := hmac.New(sha256.New, []byte("WebAppData"))
	secMac.Write([]byte(botToken))
	secret := secMac.Sum(nil)

	h := hmac.New(sha256.New, secret)
	h.Write([]byte(strings.Join(pairs, "\n")))
	hash := hex.EncodeToString(h.Sum(nil))

	q := url.Values{}
	for k, v := range vals {
		q.Set(k, v)
	}
	q.Set("hash", hash)
	return q.Encode()
}

func withMaxAge(d time.Duration, fn func()) {
	prev := initDataMaxAge
	initDataMaxAge = d
	defer func() { initDataMaxAge = prev }()
	fn()
}

const testBotToken = "TESTBOTTOKEN"

func TestValidateInitData_DisabledAllowsOldAuthDate(t *testing.T) {
	withMaxAge(0, func() {
		old := time.Now().Add(-72 * time.Hour).Unix()
		if _, err := ValidateInitData(signedInitData(testBotToken, old), testBotToken); err != nil {
			t.Fatalf("expected old auth_date to pass when disabled, got: %v", err)
		}
	})
}

func TestValidateInitData_EnabledRejectsStale(t *testing.T) {
	withMaxAge(24*time.Hour, func() {
		old := time.Now().Add(-48 * time.Hour).Unix()
		if _, err := ValidateInitData(signedInitData(testBotToken, old), testBotToken); err == nil {
			t.Fatal("expected stale auth_date to be rejected when enabled")
		}
	})
}

func TestValidateInitData_EnabledAllowsFutureSkew(t *testing.T) {
	withMaxAge(24*time.Hour, func() {
		future := time.Now().Add(1 * time.Hour).Unix()
		if _, err := ValidateInitData(signedInitData(testBotToken, future), testBotToken); err != nil {
			t.Fatalf("expected future auth_date (clock skew) to pass, got: %v", err)
		}
	})
}

func TestValidateInitData_EnabledAllowsRecent(t *testing.T) {
	withMaxAge(24*time.Hour, func() {
		recent := time.Now().Add(-1 * time.Hour).Unix()
		if _, err := ValidateInitData(signedInitData(testBotToken, recent), testBotToken); err != nil {
			t.Fatalf("expected recent auth_date to pass, got: %v", err)
		}
	})
}

func TestValidateInitData_RejectsBadHash(t *testing.T) {
	withMaxAge(0, func() {
		data := signedInitData(testBotToken, time.Now().Unix())
		if _, err := ValidateInitData(data, "WRONGTOKEN"); err == nil {
			t.Fatal("expected invalid hash to be rejected")
		}
	})
}
