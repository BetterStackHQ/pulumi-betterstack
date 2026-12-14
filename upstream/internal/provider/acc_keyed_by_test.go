package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// A team member is keyed by e-mail: the read and the delete send ?email=, the role change sends the
// e-mail in its path and the role in its body, and no request ever addresses a member by its u123 id,
// since the e-mail is the one key a member and a pending invitation to them share.

const teamMemberAddr = "betterstack_team_member.test"

// teamMemberMock serves two roles and, like the API, invites by default: a created team member is a
// pending invitation until accepted. A write sets role or role_id, and the other follows from the one
// it changed, as the API resolves a role name.
func teamMemberMock(t *testing.T) *MockAPI {
	mock := newMockAPI(t)
	for id, role := range map[string]string{"201": "responder", "202": "member"} {
		if err := mock.SeedRecord("role", map[string]string{}, id, map[string]interface{}{"name": role, "role": role}); err != nil {
			t.Fatal(err)
		}
	}
	mock.InjectOnCreate("team_member", map[string]interface{}{"invited_at": "2026-11-21T10:00:00.000Z"})
	var lastRole, lastRoleID interface{}
	mock.AfterWrite("team_member", func(attrs map[string]interface{}) {
		member := attrs["role"] == "member"
		if attrs["role"] == lastRole && attrs["role_id"] != lastRoleID {
			member = attrs["role_id"] == "202"
		}
		if member {
			attrs["role"], attrs["role_id"] = "member", "202"
		} else {
			attrs["role"], attrs["role_id"] = "responder", "201"
		}
		lastRole, lastRoleID = attrs["role"], attrs["role_id"]
	})
	return mock
}

func teamMemberConfig(url, role string, protected bool) string {
	return providerConfig(url) + fmt.Sprintf("resource \"betterstack_team_member\" \"test\" {\n email = \"alice@example.com\"\n role = %q\n deletion_protection = %t\n}\n", role, protected)
}

func acceptInvitation(t *testing.T, mock *MockAPI) {
	if mock.SetFields("team_member", "email", "alice@example.com", map[string]interface{}{
		"invited_at": nil, "first_name": "Alice", "last_name": "Smith", "created_at": "2026-11-21T11:00:00.000Z",
	}) != 1 {
		t.Fatal("no invitation to accept")
	}
}

// requestsWith returns the requests so far that start with this method and path.
func requestsWith(mock *MockAPI, prefix string) []string {
	var out []string
	for _, request := range mock.Requests() {
		if strings.HasPrefix(request, prefix) {
			out = append(out, request)
		}
	}
	return out
}

// roleChanges returns the role changes by e-mail so far, and fails unless the last one sent this body.
func roleChanges(mock *MockAPI, body string) ([]string, error) {
	got := requestsWith(mock, "POST /api/v4/team-members/alice@example.com/change-role")
	if sent := strings.TrimSpace(string(mock.LastRequestBody("team_member"))); len(got) > 0 && sent != body {
		return got, fmt.Errorf("expected the role change to send %s, sent %s", body, sent)
	}
	return got, nil
}

func noRequestByID(mock *MockAPI) error {
	for _, request := range mock.Requests() {
		if regexp.MustCompile(`/api/v4/team-members/u?[0-9]+`).MatchString(request) {
			return fmt.Errorf("a request addressed a team member by id: %s", request)
		}
	}
	return nil
}

// An accepted invitation reads back as the member with no diff, a role change on the member happens
// in place through the role change by e-mail with the role in its body, the import takes the e-mail, and the member is removed
// only once deletion_protection is off.
func TestAccTeamMemberAcceptedMemberChangesRoleInPlace(t *testing.T) {
	mock := teamMemberMock(t)
	removed := providerConfig(mock.URL()) + "removed {\n from = " + teamMemberAddr + "\n lifecycle {\n destroy = false\n }\n}\n"
	imported := providerConfig(mock.URL()) + "import {\n to = " + teamMemberAddr + "\n id = \"alice@example.com\"\n}\n" +
		"resource \"betterstack_team_member\" \"test\" {\n email = \"alice@example.com\"\n role = \"member\"\n}\n"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: teamMemberConfig(mock.URL(), "responder", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(teamMemberAddr, "id", "alice@example.com"),
					resource.TestCheckResourceAttr(teamMemberAddr, "invited_at", "2026-11-21T10:00:00.000Z"),
					resource.TestCheckResourceAttr(teamMemberAddr, "role_id", "201"),
				),
			},
			{
				PreConfig: func() { acceptInvitation(t, mock) },
				Config:    teamMemberConfig(mock.URL(), "responder", true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(teamMemberAddr, plancheck.ResourceActionNoop)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(teamMemberAddr, "first_name", "Alice"),
					resource.TestCheckNoResourceAttr(teamMemberAddr, "invited_at"),
				),
			},
			{
				Config: teamMemberConfig(mock.URL(), "member", true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(teamMemberAddr, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(teamMemberAddr, "id", "alice@example.com"),
					resource.TestCheckResourceAttr(teamMemberAddr, "role_id", "202"),
					func(*terraform.State) error {
						if got, err := roleChanges(mock, `{"role":"member"}`); err != nil || len(got) != 1 {
							return fmt.Errorf("expected one role change by e-mail, got %v: %v", mock.Requests(), err)
						}
						if got := requestsWith(mock, "DELETE "); len(got) != 0 {
							return fmt.Errorf("a role change removed someone: %v", got)
						}
						return nil
					},
				),
			},
			{Config: providerConfig(mock.URL()), ExpectError: regexp.MustCompile(`Deletion protection is on`)},
			{Config: removed},
			{
				Config: imported,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(teamMemberAddr, plancheck.ResourceActionNoop)},
				},
				Check: resource.TestCheckResourceAttr(teamMemberAddr, "deletion_protection", "true"),
			},
			{Config: teamMemberConfig(mock.URL(), "member", false)},
		},
		CheckDestroy: func(*terraform.State) error {
			deletes := requestsWith(mock, "DELETE ")
			if len(deletes) != 1 || deletes[0] != "DELETE /api/v4/team-members?email=alice%40example.com" {
				return fmt.Errorf("expected one delete by e-mail, got %v", deletes)
			}
			return noRequestByID(mock)
		},
	})
}

// A pending invitation's role changes in place through the same role change by e-mail, which gives the
// invitation the new role and e-mails it again: nothing is cancelled or created, and the plan warns that
// the invitation e-mail goes out again.
func TestAccTeamMemberInvitationRoleChangesInPlace(t *testing.T) {
	mock := teamMemberMock(t)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: teamMemberConfig(mock.URL(), "responder", true)},
			{
				Config: teamMemberConfig(mock.URL(), "member", true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(teamMemberAddr, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(teamMemberAddr, "id", "alice@example.com"),
					resource.TestCheckResourceAttr(teamMemberAddr, "role_id", "202"),
					resource.TestCheckResourceAttr(teamMemberAddr, "invited_at", "2026-11-21T10:00:00.000Z"),
					func(*terraform.State) error {
						if got, err := roleChanges(mock, `{"role":"member"}`); err != nil || len(got) != 1 {
							return fmt.Errorf("expected one role change by e-mail, got %v: %v", mock.Requests(), err)
						}
						if got := requestsWith(mock, "POST /api/v4/team-members"); len(got) != 2 {
							return fmt.Errorf("expected the invitation and the role change only, got %v", got)
						}
						if got := requestsWith(mock, "DELETE "); len(got) != 0 {
							return fmt.Errorf("a role change cancelled the invitation: %v", got)
						}
						return nil
					},
				),
			},
			{Config: teamMemberConfig(mock.URL(), "member", false)},
		},
		CheckDestroy: func(*terraform.State) error { return noRequestByID(mock) },
	})
}

// The API answers an invitation to someone already on the team with that member and changes
// nothing; the create refuses to take them into state and points to the import.
func TestAccTeamMemberRefusesToAdoptAnExistingMember(t *testing.T) {
	mock := teamMemberMock(t)
	mock.FailWrites("team_member", 200, `{"message":"User is already a member of the team","data":{"id":"7","type":"team_member","attributes":{"email":"alice@example.com","role":"admin"}}}`)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      teamMemberConfig(mock.URL(), "responder", true),
				ExpectError: regexp.MustCompile(`(?s)alice@example.com already exists, so nothing was created.*terraform import`),
			},
		},
	})
}

// Someone already in the organization joins the team at once: the create answers with no object,
// and the provider reads the member it made by e-mail.
func TestAccTeamMemberReadsAMemberTheCreateAddedAtOnce(t *testing.T) {
	mock := teamMemberMock(t)
	if err := mock.SeedRecord("team_member", map[string]string{}, "7", map[string]interface{}{"email": "alice@example.com", "role": "responder", "role_id": "201", "first_name": "Alice"}); err != nil {
		t.Fatal(err)
	}
	mock.FailWrites("team_member", 201, `{"message":"Invitation sent","data":null}`)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: teamMemberConfig(mock.URL(), "responder", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(teamMemberAddr, "id", "alice@example.com"),
					resource.TestCheckResourceAttr(teamMemberAddr, "first_name", "Alice"),
				),
			},
			{Config: providerConfig(mock.URL()) + "removed {\n from = " + teamMemberAddr + "\n lifecycle {\n destroy = false\n }\n}\n"},
		},
	})
}

// The API matches an e-mail without letter case: a change of case only updates the spelling in
// state and never replaces (removes) the member.
func TestAccTeamMemberEmailCaseChangeIsNoReplacement(t *testing.T) {
	mock := teamMemberMock(t)
	spelled := func(email string) string {
		return providerConfig(mock.URL()) + fmt.Sprintf("resource \"betterstack_team_member\" \"test\" {\n email = %q\n role = \"responder\"\n}\n", email)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: spelled("alice@example.com")},
			{
				Config: spelled("Alice@Example.com"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(teamMemberAddr, plancheck.ResourceActionUpdate)},
				},
			},
			{Config: spelled("Alice@Example.com"), PlanOnly: true},
			{Config: providerConfig(mock.URL()) + "removed {\n from = " + teamMemberAddr + "\n lifecycle {\n destroy = false\n }\n}\n"},
		},
		CheckDestroy: func(*terraform.State) error {
			if got := requestsWith(mock, "DELETE "); len(got) != 0 {
				return fmt.Errorf("a case change removed someone: %v", got)
			}
			return nil
		},
	})
}

// role and role_id that name different roles go to the API together, and its refusal fails the update
// instead of leaving state that disagrees with the server.
func TestAccTeamMemberRefusesRoleAndRoleIDThatDisagree(t *testing.T) {
	mock := teamMemberMock(t)
	both := func(role, roleID string) string {
		return providerConfig(mock.URL()) + fmt.Sprintf("resource \"betterstack_team_member\" \"test\" {\n email = \"alice@example.com\"\n role = %q\n role_id = %q\n deletion_protection = false\n}\n", role, roleID)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {},
				Config:    teamMemberConfig(mock.URL(), "responder", false),
			},
			{
				PreConfig: func() {
					acceptInvitation(t, mock)
					mock.FailRequest("POST", "/api/v4/team-members/alice@example.com/change-role", 422, `{"errors":"`+"`role` and `role_id` refer to different roles. Provide only one."+`"}`)
				},
				Config:      both("member", "201"),
				ExpectError: regexp.MustCompile(`role. and .role_id. refer to different roles`),
			},
		},
	})
}

// Turning deletion_protection off or on sends nothing, for a pending invitation and for an accepted
// member, whether the configuration names the role or leaves it to the API: a change to Terraform's
// own attribute never re-invites anyone or touches their role.
func TestAccTeamMemberDeletionProtectionAloneSendsNothing(t *testing.T) {
	for name, role := range map[string]string{"role set": "role = \"responder\"\n", "role unset": ""} {
		t.Run(name, func(t *testing.T) {
			mock := teamMemberMock(t)
			config := func(protected bool) string {
				return providerConfig(mock.URL()) + fmt.Sprintf("resource \"betterstack_team_member\" \"test\" {\n email = \"alice@example.com\"\n %sdeletion_protection = %t\n}\n", role, protected)
			}
			writes := func() int {
				n := 0
				for _, request := range mock.Requests() {
					if !strings.HasPrefix(request, "GET ") {
						n++
					}
				}
				return n
			}
			var created int
			sendsNothing := func(*terraform.State) error {
				if got := writes(); got != created {
					return fmt.Errorf("a deletion_protection change sent %d requests: %v", got-created, mock.Requests())
				}
				return nil
			}
			resource.Test(t, resource.TestCase{
				ProtoV6ProviderFactories: testProviderFactories,
				Steps: []resource.TestStep{
					{Config: config(true), Check: func(*terraform.State) error { created = writes(); return nil }},
					{
						Config: config(false),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttrSet(teamMemberAddr, "invited_at"),
							resource.TestCheckResourceAttr(teamMemberAddr, "role_id", "201"),
							resource.TestCheckResourceAttr(teamMemberAddr, "deletion_protection", "false"),
							sendsNothing,
						),
					},
					{Config: config(false), PlanOnly: true},
					{Config: config(true), Check: sendsNothing},
					{
						PreConfig: func() { acceptInvitation(t, mock) },
						Config:    config(false),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckNoResourceAttr(teamMemberAddr, "invited_at"),
							resource.TestCheckResourceAttr(teamMemberAddr, "role_id", "201"),
							resource.TestCheckResourceAttr(teamMemberAddr, "deletion_protection", "false"),
							sendsNothing,
						),
					},
					{Config: config(false), PlanOnly: true},
					// A role change in the same apply as a protection change still goes out.
					{Config: config(true), Check: sendsNothing},
					{
						Config: teamMemberConfig(mock.URL(), "member", false),
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr(teamMemberAddr, "role_id", "202"),
							func(*terraform.State) error {
								if got, err := roleChanges(mock, `{"role":"member"}`); err != nil || len(got) != 1 {
									return fmt.Errorf("expected one role change by e-mail, got %v: %v", mock.Requests(), err)
								}
								return nil
							},
						),
					},
				},
			})
		})
	}
}

// The read by e-mail is the team members list filtered to that address: one row is the member, and
// no row means nobody on the team has it any more, so the next plan invites them again. The data
// source reads the same way.
func TestAccTeamMemberReadsByEmailFromTheFilteredList(t *testing.T) {
	mock := teamMemberMock(t)
	if err := mock.SeedRecord("team_member", map[string]string{}, "7", map[string]interface{}{"email": "bob@example.com", "role": "member", "role_id": "202", "first_name": "Bob"}); err != nil {
		t.Fatal(err)
	}
	lookup := providerConfig(mock.URL()) + "data \"betterstack_team_member\" \"bob\" {\n id = \"BOB@example.com\"\n}\n"
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProviderFactories,
		Steps: []resource.TestStep{
			{Config: teamMemberConfig(mock.URL(), "responder", false)},
			{
				Config: teamMemberConfig(mock.URL(), "responder", false),
				Check: func(*terraform.State) error {
					if got := requestsWith(mock, "GET /api/v4/team-members?email=alice%40example.com"); len(got) == 0 {
						return fmt.Errorf("expected a read by e-mail on the list, got %v", mock.Requests())
					}
					return nil
				},
			},
			{
				PreConfig: func() {
					if mock.SetFields("team_member", "email", "alice@example.com", map[string]interface{}{"email": "someone.else@example.com"}) != 1 {
						t.Fatal("no team member to take away")
					}
				},
				Config:             teamMemberConfig(mock.URL(), "responder", false),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: lookup,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.betterstack_team_member.bob", "first_name", "Bob"),
					resource.TestCheckResourceAttr("data.betterstack_team_member.bob", "role_id", "202"),
				),
			},
		},
	})
}

// The read by e-mail goes to the list, which answers the usual paginated page: data is an array of the
// one member or invitation with that address, or empty when nobody on the team has it. The binding
// reads that shape, not a single object, so a lookup by e-mail finds the member, and no row is no member.
func TestTeamMemberReadByEmailTakesTheListShape(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v4/team-members" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		page := `"pagination":{"first":"x","last":"x","prev":null,"next":null}`
		if r.URL.Query().Get("email") == "alice@example.com" {
			fmt.Fprint(w, `{"data":[{"id":"u101","type":"team_member","attributes":{"email":"alice@example.com","first_name":"Alice","role":"responder","role_id":"201","team_id":"t123"}}],`+page+`}`)
			return
		}
		fmt.Fprint(w, `{"data":[],`+page+`}`)
	}))
	defer srv.Close()
	b := *teamMemberBinding
	b.BaseURL = srv.URL
	c := NewClient("token", srv.URL, map[string]string{"team_id": "t123"}, "test")
	out, found, err := c.Get(context.Background(), &b, map[string]string{"email": "alice@example.com"})
	if err != nil || !found || out["first_name"] != "Alice" || out["role_id"] != "201" {
		t.Fatalf("expected Alice from the filtered list, got %#v found=%v err=%v", out, found, err)
	}
	if out, found, err := c.Get(context.Background(), &b, map[string]string{"email": "nobody@example.com"}); err != nil || found {
		t.Fatalf("expected no member from an empty list, got %#v found=%v err=%v", out, found, err)
	}
}
