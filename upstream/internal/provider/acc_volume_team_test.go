package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// volumeTeamMock serves one server and the volume created on it, which Cloud puts in the server's team
// whatever the create names. It records each create's team_id, and each delete.
func volumeTeamMock(t *testing.T, serverTeam string) (string, func() string) {
	var mu sync.Mutex
	var volume map[string]interface{}
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/v1/servers/s1":
			json.NewEncoder(w).Encode(map[string]interface{}{"id": "s1", "team_id": serverTeam, "status": "running"})
			return
		case r.URL.Path == "/v1/servers/s3":
			json.NewEncoder(w).Encode(map[string]interface{}{"id": "s3", "team_id": "t789", "status": "running"})
			return
		case r.Method == http.MethodPost && r.URL.Path == "/v1/volumes":
			var body map[string]interface{}
			json.NewDecoder(r.Body).Decode(&body)
			calls = append(calls, fmt.Sprintf("create in %v", body["team_id"]))
			volume = map[string]interface{}{"id": "v1", "team_id": serverTeam, "name": body["name"], "status": "attached", "volume_type": "nvme", "size_gb": body["size_gb"], "server_id": body["server_id"],
				"format": nil, "auto_mount": false, "mount_path": nil, "device_path": nil, "failure_reason": nil, "metadata": map[string]interface{}{}, "lock": nil, "created_at": "2026-01-01T00:00:00Z", "updated_at": "2026-01-01T00:00:00Z"}
			w.WriteHeader(http.StatusAccepted)
		case volume == nil || !strings.HasPrefix(r.URL.Path, "/v1/volumes/v1"):
			http.Error(w, `{"error":{"code":"not_found"}}`, http.StatusNotFound)
			return
		case strings.HasSuffix(r.URL.Path, "/attach") && r.Method == http.MethodPost:
			var body map[string]interface{}
			json.NewDecoder(r.Body).Decode(&body)
			volume["server_id"], volume["status"] = body["server_id"], "attached"
		case strings.HasSuffix(r.URL.Path, "/attach"):
			volume["server_id"], volume["status"] = nil, "available"
		case r.Method == http.MethodDelete:
			calls = append(calls, "delete")
			volume["status"] = "destroyed"
		}
		json.NewEncoder(w).Encode(volume)
	}))
	t.Cleanup(srv.Close)
	return srv.URL, func() string {
		mu.Lock()
		defer mu.Unlock()
		return strings.Join(calls, ", ")
	}
}

func volumeTeamConfig(url, provider, volume, server string) string {
	team := func(id string) string {
		if id == "" {
			return ""
		}
		return fmt.Sprintf("  team_id = %q\n", id)
	}
	return fmt.Sprintf("provider \"betterstack\" {\n  api_token = \"test-token\"\n  endpoint = %q\n%s}\n", url, team(provider)) +
		fmt.Sprintf("resource \"betterstack_volume\" \"v\" {\n  name = \"data\"\n  size_gb = 10\n  server_id = %q\n  deletion_protection = false\n%s}\n", server, team(volume))
}

// A volume's create names its server's team, whatever the provider's team is, and the next plan is
// clean. Another team is then refused, never a replacement that deletes the volume's data.
func TestAccAVolumeCreateSendsItsServersTeam(t *testing.T) {
	for name, c := range map[string]struct{ provider, volume, server string }{
		"no team anywhere":                {"", "", "t123"},
		"the provider's team":             {"t123", "", "t123"},
		"a server in another team":        {"t123", "", "t456"},
		"a server in another team, named": {"t123", "t456", "t456"},
	} {
		t.Run(name, func(t *testing.T) {
			url, calls := volumeTeamMock(t, c.server)
			config := volumeTeamConfig(url, c.provider, c.volume, "s1")
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testProviderFactories,
				Steps: []resource.TestStep{
					{Config: config, Check: resource.ComposeTestCheckFunc(
						resource.TestCheckResourceAttr("betterstack_volume.v", "team_id", c.server),
						func(*terraform.State) error {
							if got, want := calls(), "create in "+c.server; got != want {
								return fmt.Errorf("calls: %s, want %s", got, want)
							}
							return nil
						},
					)},
					{Config: config, PlanOnly: true},
					{Config: volumeTeamConfig(url, c.provider, "t789", "s1"), PlanOnly: true,
						ExpectError: regexp.MustCompile(`(?s)The team can't be changed.*in team ` + c.server)},
				},
			})
		})
	}
}

// A create that names another team than its server's, or a server that isn't there, makes no volume.
func TestAccAVolumeOutsideItsServersTeamIsNotCreated(t *testing.T) {
	url, calls := volumeTeamMock(t, "t456")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: volumeTeamConfig(url, "t123", "t123", "s1"), ExpectError: regexp.MustCompile(`(?s)The server is in another team.*Set\s+it\s+to\s+"t456"`)},
			{Config: volumeTeamConfig(url, "t123", "", "s2"), ExpectError: regexp.MustCompile("The server wasn't found")},
		},
	})
	if got := calls(); got != "" {
		t.Fatalf("calls: %s, want none", got)
	}
}

// A volume attached to a server in another team keeps its own. Replacing it there with its own team named
// would delete it and then refuse the create, so the plan refuses it first.
func TestAccAMovedVolumeIsNotReplacedOutOfItsTeam(t *testing.T) {
	url, calls := volumeTeamMock(t, "t456")
	moved := volumeTeamConfig(url, "", "t456", "s3")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: volumeTeamConfig(url, "", "t456", "s1")},
			{Config: moved},
			{Config: moved, PlanOnly: true},
			{Config: strings.Replace(moved, "size_gb = 10", "size_gb = 10\n  format = \"xfs\"", 1),
				ExpectError: regexp.MustCompile(`(?s)The server is in another team.*in\s+team\s+t789`)},
			{Config: moved, PlanOnly: true},
		},
		CheckDestroy: func(*terraform.State) error {
			if got := calls(); got != "create in t456, delete" {
				return fmt.Errorf("calls: %s, want one create in t456 and the final delete", got)
			}
			return nil
		},
	})
}
