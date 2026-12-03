package internal

import "testing"

const buildDefFixture = `{
  "name": "api-ci",
  "variableGroups": [
    {"id": 10, "name": "shared-vars"},
    11,
    {"id": 99, "name": "unknown-in-source"}
  ],
  "process": {
    "phases": [
      {
        "steps": [
          {
            "task": {"id": "AAAA-TG-SRC", "versionSpec": "1.*"},
            "inputs": {}
          },
          {
            "task": {"id": "e28912f1-0114-4464-802a-a3a35437fd16", "versionSpec": "2.*"},
            "inputs": {
              "azureSubscription": "EP-SRC-1",
              "ConnectedServiceNameARM": "ep-src-2",
              "scriptPath": "EP-SRC-1",
              "endpoint": "not-a-known-endpoint"
            }
          }
        ]
      }
    ]
  }
}`

func TestRemapBuildDefinitionRefsByName(t *testing.T) {
	def := mustJSON(t, buildDefFixture)

	RemapBuildDefinitionRefsByName(
		def,
		// endpoints: source maps are keyed by lowercase id
		map[string]string{"ep-src-1": "Prod ARM", "ep-src-2": "Dev ARM"},
		map[string]string{"Prod ARM": "ep-tgt-1", "Dev ARM": "ep-tgt-2"},
		// variable groups: target map is keyed by lowercase name
		map[int]string{10: "Shared-Vars", 11: "Secrets"},
		map[string]int{"shared-vars": 210, "secrets": 211},
		// task groups: source keyed by lowercase id, target by exact name
		map[string]string{"aaaa-tg-src": "Deploy TG"},
		map[string]string{"Deploy TG": "tg-tgt"},
	)

	if got, want := toJSON(t, def["variableGroups"]), `[{"id":210},{"id":211},{"id":99}]`; got != want {
		t.Errorf("variableGroups = %s, want %s (unmapped ids must be kept)", got, want)
	}

	steps := def["process"].(map[string]any)["phases"].([]any)[0].(map[string]any)["steps"].([]any)

	tg := steps[0].(map[string]any)["task"].(map[string]any)
	if tg["id"] != "tg-tgt" {
		t.Errorf("task group id = %v, want tg-tgt", tg["id"])
	}

	builtin := steps[1].(map[string]any)["task"].(map[string]any)
	if builtin["id"] != "e28912f1-0114-4464-802a-a3a35437fd16" {
		t.Errorf("built-in task id changed to %v", builtin["id"])
	}

	inputs := steps[1].(map[string]any)["inputs"].(map[string]any)
	cases := map[string]string{
		"azureSubscription":       "ep-tgt-1",             // endpoint key, id matched case-insensitively
		"ConnectedServiceNameARM": "ep-tgt-2",             // mixed-case key name
		"scriptPath":              "EP-SRC-1",             // not an endpoint key: must not be touched
		"endpoint":                "not-a-known-endpoint", // endpoint key but unknown id: kept
	}
	for k, want := range cases {
		if inputs[k] != want {
			t.Errorf("inputs[%s] = %v, want %s", k, inputs[k], want)
		}
	}
}

func TestRemapBuildDefinitionRefsByName_NoProcessOrGroups(t *testing.T) {
	def := mustJSON(t, `{"name": "empty"}`)
	RemapBuildDefinitionRefsByName(def, nil, nil, nil, nil, nil, nil)
	if _, ok := def["variableGroups"]; ok {
		t.Error("variableGroups should not be added when absent")
	}
}

func TestReadVarGroupID(t *testing.T) {
	cases := []struct {
		in   any
		want int
	}{
		{float64(15), 15},
		{16, 16},
		{map[string]any{"id": float64(17)}, 17},
		{map[string]any{"id": 18}, 18},
		{map[string]any{"name": "no id"}, 0},
		{"15", 0},
		{nil, 0},
	}
	for _, c := range cases {
		if got := readVarGroupID(c.in); got != c.want {
			t.Errorf("readVarGroupID(%#v) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestIsEndpointKey(t *testing.T) {
	for _, k := range []string{"azureSubscription", "CONNECTEDSERVICENAME", "kubernetesServiceEndpoint"} {
		if !IsEndpointKey(k) {
			t.Errorf("IsEndpointKey(%q) = false, want true", k)
		}
	}
	for _, k := range []string{"scriptPath", "arguments", ""} {
		if IsEndpointKey(k) {
			t.Errorf("IsEndpointKey(%q) = true, want false", k)
		}
	}
}
