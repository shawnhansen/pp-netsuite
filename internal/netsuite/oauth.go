package netsuite

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Credentials struct {
	AccountID      string
	ConsumerKey    string
	ConsumerSecret string
	TokenID        string
	TokenSecret    string
}

func signRequest(req *http.Request, creds Credentials) error {
	oauthParams := map[string]string{
		"oauth_consumer_key":     creds.ConsumerKey,
		"oauth_token":            creds.TokenID,
		"oauth_signature_method": "HMAC-SHA256",
		"oauth_timestamp":        strconv.FormatInt(time.Now().Unix(), 10),
		"oauth_nonce":            nonce(),
		"oauth_version":          "1.0",
	}
	oauthParams["oauth_signature"] = signature(req, oauthParams, creds)

	headerParams := []string{`realm="` + oauthEscape(creds.AccountID) + `"`}
	keys := sortedKeys(oauthParams)
	for _, key := range keys {
		headerParams = append(headerParams, oauthEscape(key)+`="`+oauthEscape(oauthParams[key])+`"`)
	}
	req.Header.Set("Authorization", "OAuth "+strings.Join(headerParams, ", "))
	return nil
}

func signature(req *http.Request, oauthParams map[string]string, creds Credentials) string {
	var pairs []paramPair
	for key, values := range req.URL.Query() {
		for _, value := range values {
			pairs = append(pairs, paramPair{key: key, value: value})
		}
	}
	for key, value := range oauthParams {
		pairs = append(pairs, paramPair{key: key, value: value})
	}
	sort.Slice(pairs, func(i, j int) bool {
		leftKey, rightKey := oauthEscape(pairs[i].key), oauthEscape(pairs[j].key)
		if leftKey == rightKey {
			return oauthEscape(pairs[i].value) < oauthEscape(pairs[j].value)
		}
		return leftKey < rightKey
	})

	encodedPairs := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		encodedPairs = append(encodedPairs, oauthEscape(pair.key)+"="+oauthEscape(pair.value))
	}

	baseURL := req.URL.Scheme + "://" + req.URL.Host + req.URL.EscapedPath()
	baseParts := []string{
		strings.ToUpper(req.Method),
		oauthEscape(baseURL),
		oauthEscape(strings.Join(encodedPairs, "&")),
	}
	baseString := strings.Join(baseParts, "&")
	signingKey := oauthEscape(creds.ConsumerSecret) + "&" + oauthEscape(creds.TokenSecret)
	mac := hmac.New(sha256.New, []byte(signingKey))
	_, _ = mac.Write([]byte(baseString))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

type paramPair struct {
	key   string
	value string
}

func sortedKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func oauthEscape(value string) string {
	escaped := url.QueryEscape(value)
	escaped = strings.ReplaceAll(escaped, "+", "%20")
	escaped = strings.ReplaceAll(escaped, "%7E", "~")
	return escaped
}

func nonce() string {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(bytes[:])
}
