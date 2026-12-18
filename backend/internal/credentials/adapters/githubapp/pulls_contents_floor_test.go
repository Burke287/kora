package githubapp

import (
	"io"
	"maps"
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

// An installation without a contents permission cannot be asked for one:
// GitHub would refuse the whole mint, so the floor is left out.
func TestMint_ContentsFloorCappedByInstallation(t *testing.T) {
	exact := map[string]map[string]string{"pulls:write": {"pull_requests": "write"}}
	cases := []struct {
		name      string
		installed map[string]string
		ceiling   map[string]string
		want      map[string]string
	}{
		{"installation holds contents", map[string]string{"contents": "read", "pull_requests": "write"}, nil,
			map[string]string{"pull_requests": "write", "contents": "read", "metadata": "read"}},
		{"installation lacks contents", map[string]string{"pull_requests": "write"}, nil,
			map[string]string{"pull_requests": "write", "metadata": "read"}},
		{"ceiling lacks contents", nil, map[string]string{"pull_requests": "write"},
			map[string]string{"pull_requests": "write", "metadata": "read"}},
		{"installation unknown", nil, nil,
			map[string]string{"pull_requests": "write", "contents": "read", "metadata": "read"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := mintPermissions("pulls:write", exact, tc.ceiling, tc.installed); !maps.Equal(got, tc.want) {
				t.Errorf("minted %v, want %v", got, tc.want)
			}
		})
	}
}

// The floor applies to every exact action holding pull_requests:write, not
// only POST /pulls (comment edits, reactions, PATCH /pulls/{n}); read-only
// pull request actions are unchanged.
func TestMint_ContentsFloorOnlyForPullRequestWrite(t *testing.T) {
	exact := map[string]map[string]string{"pulls:read": {"pull_requests": "read"}}
	want := map[string]string{"pull_requests": "read", "metadata": "read"}
	if got := mintPermissions("pulls:read", exact, nil, nil); !maps.Equal(got, want) {
		t.Errorf("minted %v, want %v", got, want)
	}
}
