package internal

import "testing"

func TestIsRepoNotFound(t *testing.T) {
	cases := []struct {
		out  string
		want bool
	}{
		{"ERROR: TF401019: The Git repository with name or identifier api does not exist or you do not have permissions for the operation you are attempting.", true},
		{"ERROR: The repository api does not exist.", true},
		{"ERROR: Please run 'az login' to setup account.", false},
		{"ERROR: TF400813: The user is not authorized to access this resource.", false},
		{"ERROR: VS800075: The project with id 'x' does not exist, or you do not have permission to access it.", false},
		{"", false},
	}
	for _, c := range cases {
		if got := isRepoNotFound(c.out); got != c.want {
			t.Errorf("isRepoNotFound(%q) = %v, want %v", c.out, got, c.want)
		}
	}
}

func TestExtractOrgName(t *testing.T) {
	cases := map[string]string{
		"https://dev.azure.com/contoso":           "contoso",
		"https://dev.azure.com/contoso/":          "contoso",
		"https://dev.azure.com/contoso/MyProject": "contoso",
		"https://vssps.dev.azure.com/contoso":     "contoso",
		"  http://dev.azure.com/contoso/  ":       "contoso",
		"https://contoso.visualstudio.com":        "contoso",
		"https://contoso.visualstudio.com/Proj":   "contoso",
	}
	for in, want := range cases {
		got, err := ExtractOrgName(in)
		if err != nil || got != want {
			t.Errorf("ExtractOrgName(%q) = (%q, %v), want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"https://dev.azure.com/", "https://dev.azure.com", "https://example.com/contoso", ""} {
		if got, err := ExtractOrgName(bad); err == nil {
			t.Errorf("ExtractOrgName(%q) = %q, want error", bad, got)
		}
	}
}
