package tricount

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthenticateSendsSupportedAppVersion(t *testing.T) {
	agent := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/session-registry-installation" {
			http.NotFound(w, r)
			return
		}
		select {
		case agent <- r.UserAgent():
		default:
			t.Error("duplicate session registration request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"Response":[{"Token":{"token":"test-session"}},{"UserPerson":{"id":7}}]}`))
	}))
	defer server.Close()

	client := New(Credentials{})
	client.baseURL = server.URL
	if _, err := client.Authenticate(t.Context()); err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	select {
	case got := <-agent:
		const want = "com.bunq.tricount.android:RELEASE:14.10.1:4160:ANDROID:13:C"
		if got != want {
			t.Fatalf("registration User-Agent = %q, want %q", got, want)
		}
	default:
		t.Fatal("no session registration request received")
	}
}
