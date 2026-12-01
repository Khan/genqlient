package generate

import "testing"

func TestApplyCasingGoInitialisms(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"id", "ID"},
		{"user_id", "UserID"},
		{"xml_http_request", "XMLHTTPRequest"},
		{"api_url", "APIURL"},
		{"name", "Name"},
	}
	for _, tc := range cases {
		got := ApplyCasing(tc.in, CasingGoInitialisms, true)
		if got != tc.want {
			t.Errorf("ApplyCasing(%q, CasingGoInitialisms, true) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
