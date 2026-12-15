package githubapi

import "testing"

func TestRepositoryURL(t *testing.T) {
	owner, repo, ok := ParseRepository("https://github.com/kerman-devs/community.git")
	if !ok || owner != "kerman-devs" || repo != "community" {
		t.Fatal("valid URL rejected")
	}
	for _, v := range []string{"http://github.com/a/b", "https://github.com.evil.example/a/b", "https://github.com@evil.example/a/b", "https://github.com/a/b/issues", "https://github.com/a/../", "https://github.com:123/a/b"} {
		if _, _, ok := ParseRepository(v); ok {
			t.Fatalf("invalid URL accepted: %s", v)
		}
	}
}
