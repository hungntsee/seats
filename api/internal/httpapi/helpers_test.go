package httpapi_test

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

var codePattern = regexp.MustCompile(`\b(\d{6})\b`)

// extractCode pulls the six digits out of a mail body.
func extractCode(body string) string {
	m := codePattern.FindStringSubmatch(body)
	if m == nil {
		return ""
	}
	return m[1]
}

func decode(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return map[string]any{}
	}
	return body
}

// problemCode reads the machine-readable code out of a problem document, so
// tests assert on that rather than on wording.
func problemCode(t *testing.T, body map[string]any) string {
	t.Helper()
	code, _ := body["code"].(string)
	return code
}

// dumpMail is a debugging aid used while writing the tests.
func (a *app) dumpMail() string {
	out := ""
	for _, m := range a.mail.Messages() {
		out += "to=" + m.To + " subject=" + m.Subject + "\n"
	}
	return out
}

func stringReader(s string) *strings.Reader { return strings.NewReader(s) }
