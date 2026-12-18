package githubapp

import (
	"io"
	"net/http"
	"testing"

	"github.com/runkora/kora/backend/internal/credentials"
	"github.com/runkora/kora/backend/internal/platform/logging"
)

// GitHub reads the head and base refs when it creates a pull request, so the
// token minted for POST /pulls must carry contents:read next to
// pull_requests:write, or the call fails with 422 "not all refs are readable".
func TestMint_PullRequestCreateCarriesContentsRead(t *testing.T) {
	c := open(t, New(nil, stubSecrets{}, logging.NewLoggerWithOutput(io.Discard)), validConn(t))
	req, err := http.NewRequest(http.MethodPost, "https://api.github.com/repos/orbital/kora/pulls", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	cls, err := c.Classify(req)
	if err != nil {
		t.Fatal(err)
	}
	got := mintedPermissions(t, credentials.CallerIdentity{
		Action: cls.Action, Qualifier: cls.Qualifier, AlsoAuthorized: cls.AlsoRequired, Permissions: cls.Permissions,
	})
	if got["pull_requests"] != "write" {
		t.Errorf("pull_requests = %q, want write (minted %v)", got["pull_requests"], got)
	}
	if got["contents"] != "read" {
		t.Errorf("contents = %q, want read (minted %v)", got["contents"], got)
	}
}
