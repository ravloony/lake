package argocdprobe

import (
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestReachability(t *testing.T) {
	client := &http.Client{Timeout: 30 * time.Second}
	urls := []string{
		"https://argocd.malbeclabs.com/api/version",
		"https://argocd.malbeclabs.com/api/v1/settings",
		"https://argocd.malbeclabs.com/api/v1/session/userinfo",
		"https://argocd.malbeclabs.com/api/v1/applications",
		"https://argocd.malbeclabs.com/api/v1/repositories",
	}
	for _, u := range urls {
		fmt.Println("=== GET", u, "===")
		resp, err := client.Get(u)
		if err != nil {
			t.Errorf("GET %s error: %v", u, err)
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 200000))
		resp.Body.Close()
		fmt.Println("STATUS:", resp.StatusCode)
		fmt.Println(string(body))
		t.Errorf("PROBE %s status=%d body=%s", u, resp.StatusCode, string(body))
	}
}
