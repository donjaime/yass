package yass

import (
	"strings"
	"testing"
)

func TestAssetName(t *testing.T) {
	for _, tc := range []struct{ goos, goarch, want string }{
		{"darwin", "arm64", "yass_darwin_arm64.tar.gz"},
		{"darwin", "amd64", "yass_darwin_amd64.tar.gz"},
		{"linux", "amd64", "yass_linux_amd64.tar.gz"},
		{"linux", "arm64", "yass_linux_arm64.tar.gz"},
		{"windows", "amd64", "yass_windows_amd64.zip"},
		{"windows", "arm64", "yass_windows_arm64.zip"},
	} {
		if got := assetName(tc.goos, tc.goarch); got != tc.want {
			t.Errorf("assetName(%s, %s) = %s, want %s", tc.goos, tc.goarch, got, tc.want)
		}
	}
}

func TestPlanUpdate(t *testing.T) {
	mk := func(latest bool, version string) *args {
		return &args{b: map[string]bool{"latest": latest}, v: map[string]string{"version": version}}
	}
	const src = "v0.6.2-0.20261228030332-d8c218e1312b"
	for _, tc := range []struct {
		name, bin, repo, latest string
		a                       *args
		want, err               string
	}{
		{"repo ahead: match it", "v0.4.0", "v0.5.0", "v0.6.0", mk(false, ""), "v0.5.0", ""},
		{"repo behind: latest", "v0.5.0", "v0.4.0", "v0.6.0", mk(false, ""), "v0.6.0", ""},
		{"no repo: latest", "v0.4.0", "", "v0.6.0", mk(false, ""), "v0.6.0", ""},
		{"--latest over the repo", "v0.4.0", "v0.5.0", "v0.6.0", mk(true, ""), "v0.6.0", ""},
		{"--version", "v0.4.0", "v0.5.0", "v0.6.0", mk(false, "0.5.0"), "v0.5.0", ""},
		{"never downgrades", "v0.5.0", "", "v0.6.0", mk(false, "v0.4.0"), "", "never downgrades"},
		{"--version must be a version", "v0.4.0", "", "v0.6.0", mk(false, "newest"), "", "takes a release"},
		{"a source build behind the latest: latest", src, "", "v0.6.2", mk(false, ""), "v0.6.2", ""},
		{"a repo a source build stamped is never the target", "v0.6.1", src, "v0.6.1", mk(false, ""), "v0.6.1", ""},
		{"…and the latest is, when it's newer than the binary", "v0.6.0", src, "v0.6.1", mk(false, ""), "v0.6.1", ""},
		{"an older --version is refused for a source build too", src, "", "v0.6.1", mk(false, "v0.6.1"), "", "never downgrades"},
	} {
		p, err := planUpdate(tc.a, tc.bin, tc.repo, tc.latest)
		switch {
		case tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)):
			t.Errorf("%s: err = %v, want %q", tc.name, err, tc.err)
		case tc.err == "" && (err != nil || p.target != tc.want):
			t.Errorf("%s: target = %s, %v; want %s", tc.name, p.target, err, tc.want)
		}
	}
}

func TestNewerSource(t *testing.T) {
	defer func(v string) { binVersion = v }(binVersion)
	for v, want := range map[string]string{
		"v0.4.0":                               "go install github.com/donjaime/yass/cmd/yass@main",
		"v0.3.1-0.20261008201306-a4857ed4ea9a": "in your clone",
		"v0.3.1-0.20261008201306-a4857ed4ea9a+dirty": "in your clone",
		"dev": "in your clone",
	} {
		binVersion = v
		if got := newerSource(); !strings.Contains(got, want) {
			t.Errorf("newerSource with %s = %q, want it to say %q", v, got, want)
		}
	}
}

func TestSourceVersion(t *testing.T) {
	for v, want := range map[string]bool{
		"0.6.1":                               false,
		"v0.6.1":                              false,
		"0.2.0-rc.1":                          false, // a pre-release is still a release
		"0.6.2-0.20261228030332-d8c218e1312b": true,
		"v0.6.2-0.20261228030332-d8c218e1312b+dirty": true,
		"0.6.2-dev+d8c218e":                          true, // a GoReleaser snapshot
		"0.5.0-dev":                                  true,
		"":                                           false,
		"dev":                                        false, // not a version at all
	} {
		if got := sourceVersion(v); got != want {
			t.Errorf("sourceVersion(%q) = %v, want %v", v, got, want)
		}
	}
}

func TestFromSource(t *testing.T) {
	if got := fromSource("0.6.2-0.20261228030332-d8c218e1312b+dirty"); !strings.Contains(got, "at commit d8c218e1312b or later") {
		t.Errorf("fromSource names no commit for a pseudo-version: %q", got)
	}
	if got := fromSource("0.5.0-dev"); strings.Contains(got, "commit") {
		t.Errorf("fromSource names a commit a -dev stamp doesn't carry: %q", got)
	}
	if got := getNewer("0.7.0"); !strings.Contains(got, "`yass update` gets that version") {
		t.Errorf("getNewer for a release = %q", got)
	}
	if got := getNewer("0.7.1-0.20261228030332-d8c218e1312b"); strings.Contains(got, "yass update") {
		t.Errorf("getNewer for a source build points at yass update: %q", got)
	}
}

func TestPlanUpdateAhead(t *testing.T) {
	const src = "v0.6.2-0.20261228030332-d8c218e1312b"
	none := &args{b: map[string]bool{}, v: map[string]string{}}
	latest := &args{b: map[string]bool{"latest": true}, v: map[string]string{}}
	for _, a := range []*args{none, latest} {
		p, err := planUpdate(a, src, "", "v0.6.1")
		if err != nil || !p.ahead {
			t.Errorf("a source build past the latest release: ahead = %v, err = %v; want ahead and no error", p.ahead, err)
		}
	}
	if p, _ := planUpdate(none, src, "", "v0.6.2"); p.ahead {
		t.Error("a source build behind the latest release counts as ahead")
	}
	if p, _ := planUpdate(none, "v0.6.1", src, "v0.6.1"); !p.repoSource || p.ahead {
		t.Errorf("a release binary in a repo a newer source build stamped: repoSource = %v, ahead = %v", p.repoSource, p.ahead)
	}
	if p, _ := planUpdate(none, "v0.6.1", "v0.7.0", "v0.7.0"); p.repoSource {
		t.Error("a repo at a release counts as stamped by a source build")
	}
	if p, _ := planUpdate(none, src, "v0.6.1", "v0.6.1"); p.repoSource {
		t.Error("a repo behind the binary counts as stamped by a newer source build")
	}
}
