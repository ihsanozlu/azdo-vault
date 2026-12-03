package internal

import (
	"sort"
	"strings"
	"testing"
)

const policyFixture = `{
  "id": 42,
  "revision": 3,
  "url": "https://dev.azure.com/src/_apis/policy/configurations/42",
  "_links": {"self": {}},
  "createdBy": {"id": "u1"},
  "createdDate": "2024-01-01T00:00:00Z",
  "isEnterpriseManaged": false,
  "isEnabled": true,
  "isBlocking": true,
  "type": {"id": "fa4e907d-c16b-4a4c-9dfa-4906e5d171dd", "displayName": "Minimum number of reviewers"},
  "settings": {
    "minimumApproverCount": 2,
    "creatorVoteCounts": false,
    "requiredReviewerIds": ["rev-a", "rev-b", "rev-a"],
    "requiredReviewers": [{"id": "rev-c"}, {"displayName": "no id"}],
    "buildDefinitionId": 7,
    "scope": [
      {"repositoryId": "REPO-SRC-1", "refName": "refs/heads/main", "matchKind": "Exact"},
      {"repositoryId": null, "refName": "refs/heads/release", "matchKind": "Prefix"}
    ]
  }
}`

func TestSanitizePolicyForCreate(t *testing.T) {
	full := mustJSON(t, policyFixture)
	out := SanitizePolicyForCreate(full)

	for _, k := range []string{"id", "revision", "url", "_links", "createdBy", "createdDate", "isEnterpriseManaged"} {
		if _, ok := out[k]; ok {
			t.Errorf("server-managed field %q was not removed", k)
		}
	}
	for _, k := range []string{"isEnabled", "isBlocking", "type", "settings"} {
		if _, ok := out[k]; !ok {
			t.Errorf("field %q should be kept", k)
		}
	}

	// must be a deep copy: editing the payload must not change the backup
	out["settings"].(map[string]any)["minimumApproverCount"] = float64(5)
	if full["id"] == nil || full["settings"].(map[string]any)["minimumApproverCount"] != float64(2) {
		t.Error("SanitizePolicyForCreate mutated its input")
	}
}

func TestPolicyHitsAnyRepo(t *testing.T) {
	scoped := mustJSON(t, `{"settings": {"scope": [{"repositoryId": "Repo-A"}]}}`)
	projectWide := mustJSON(t, `{"settings": {"scope": [{"repositoryId": null}]}}`)
	noSettings := mustJSON(t, `{}`)

	cases := []struct {
		name   string
		raw    map[string]any
		filter map[string]bool
		want   bool
	}{
		{"no filter matches everything", scoped, nil, true},
		{"matching repo, case-insensitive", scoped, map[string]bool{"repo-a": true}, true},
		{"other repo", scoped, map[string]bool{"repo-b": true}, false},
		{"project-wide policy hits any filter", projectWide, map[string]bool{"repo-b": true}, true},
		{"no settings with filter", noSettings, map[string]bool{"repo-b": true}, false},
	}
	for _, c := range cases {
		if got := PolicyHitsAnyRepo(c.raw, c.filter); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestPolicySignature(t *testing.T) {
	a := mustJSON(t, policyFixture)
	b := mustJSON(t, policyFixture)
	b["id"] = float64(999) // ids differ between orgs; signature must not depend on them
	if PolicySignature(a) != PolicySignature(b) {
		t.Error("same policy with different id produced different signatures")
	}

	sig := PolicySignature(a)
	for _, part := range []string{"Minimum number of reviewers", "repo-src-1|refs/heads/main|Exact", "null|refs/heads/release|Prefix", "min=2", "creator=false"} {
		if !strings.Contains(sig, part) {
			t.Errorf("signature %q missing %q", sig, part)
		}
	}

	c := mustJSON(t, policyFixture)
	c["settings"].(map[string]any)["minimumApproverCount"] = float64(3)
	if PolicySignature(a) == PolicySignature(c) {
		t.Error("different minimumApproverCount should produce different signatures")
	}
}

func TestRemapPolicyScopeRepoIDs(t *testing.T) {
	srcNames := map[string]string{"repo-src-1": "Api"}
	tgtIDs := map[string]string{"api": "REPO-TGT-1"}

	p := mustJSON(t, policyFixture)
	if err := RemapPolicyScopeRepoIDs(p, "", "src-proj", srcNames, tgtIDs, ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	scope := p["settings"].(map[string]any)["scope"].([]any)
	if got := scope[0].(map[string]any)["repositoryId"]; got != "REPO-TGT-1" {
		t.Errorf("repo scope = %v, want REPO-TGT-1", got)
	}
	if got := scope[1].(map[string]any)["repositoryId"]; got != nil {
		t.Errorf("project-wide scope should stay null, got %v", got)
	}

	missingSrc := mustJSON(t, policyFixture)
	if err := RemapPolicyScopeRepoIDs(missingSrc, "", "src-proj", map[string]string{}, tgtIDs, ""); err == nil {
		t.Error("expected error when source repo id is unknown")
	}

	missingTgt := mustJSON(t, policyFixture)
	if err := RemapPolicyScopeRepoIDs(missingTgt, "", "src-proj", srcNames, map[string]string{}, ""); err == nil {
		t.Error("expected error when target repo is missing")
	}
}

func TestExtractIdentityIDs(t *testing.T) {
	got := ExtractIdentityIDs(mustJSON(t, policyFixture))
	sort.Strings(got)
	if want := "rev-a,rev-b,rev-c"; strings.Join(got, ",") != want {
		t.Errorf("ExtractIdentityIDs = %v, want %s (deduplicated)", got, want)
	}
	if ids := ExtractIdentityIDs(mustJSON(t, `{}`)); len(ids) != 0 {
		t.Errorf("expected no ids, got %v", ids)
	}
}

func TestExtractBuildDefinitionId(t *testing.T) {
	if id, ok := ExtractBuildDefinitionId(mustJSON(t, policyFixture)); !ok || id != 7 {
		t.Errorf("got (%d, %v), want (7, true)", id, ok)
	}
	if _, ok := ExtractBuildDefinitionId(mustJSON(t, `{"settings": {}}`)); ok {
		t.Error("expected ok=false without buildDefinitionId")
	}
}

func TestPolicyFilename(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{`{"id": 42, "type": {"displayName": "Minimum number of reviewers"}}`, "42_Minimum_number_of_reviewers.json"},
		{`{"id": 5, "type": {"displayName": "Build: CI/CD <main>"}}`, "5_Build-_CI-CD_-main-.json"},
		{`{"type": {"displayName": "Comment requirements"}}`, "new_Comment_requirements.json"},
		{`{"id": 9}`, "9_policy.json"},
	}
	for _, c := range cases {
		if got := policyFilename(mustJSON(t, c.raw)); got != c.want {
			t.Errorf("policyFilename(%s) = %q, want %q", c.raw, got, c.want)
		}
	}
}
