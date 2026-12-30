package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type member struct {
	client *laraveltest.Client
	org    models.Organization
}

func signedIn(t *testing.T, client *laraveltest.Client) member {
	t.Helper()
	org := seededOrganization(t, client, smallPortfolio(t))
	user := client.Create(factories.User, factories.MemberOf(org))

	return member{client.ActingAs(&user), org}
}

func (m member) node(t *testing.T, table string) int64 {
	t.Helper()
	id, err := db.Table(table).WhereEq("org_id", m.org.ID).OrderBy("id").Value[int64](m.client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}

	return id
}

func TestGuestsCannotReachThePortfolio(t *testing.T) {
	client := tests.New(t)
	for _, path := range []string{"/tickets", "/graph/ticket/1", "/simulation"} {
		client.Get(path).AssertRedirectToRoute("login")
	}
	client.Post("/simulation", url.Values{"seed": {"9"}}).AssertRedirectToRoute("login")
}

func TestTheQueueListsTheRiskiestOpenTicketsFirst(t *testing.T) {
	m := signedIn(t, tests.New(t))

	type row struct {
		Risk struct {
			Value float64 `json:"value"`
		} `json:"risk"`
		ResolvedAt *string `json:"resolved_at"`
	}
	rows := m.client.Get("/tickets").AssertOK().AssertInertia("Tickets/Index").Prop[[]row]("tickets")
	if len(rows) == 0 {
		t.Fatal("the queue is empty")
	}
	for i, r := range rows {
		if r.ResolvedAt != nil || (i > 0 && r.Risk.Value > rows[i-1].Risk.Value) {
			t.Errorf("row %d is out of place: %+v", i, r)
		}
	}

	m.client.Get("/tickets?status=all").AssertProp("total", 60).AssertProp("pages", 3).AssertPropCount("tickets", 25)
	m.client.Get("/tickets?status=all&page=99").AssertProp("filters.page", 3).AssertPropCount("tickets", 10)
	m.client.Get("/tickets?search=nothing-matches").AssertOK().AssertPropCount("tickets", 0)
}

func TestReplayingHidesLaterTickets(t *testing.T) {
	m := signedIn(t, tests.New(t))

	m.client.Get("/tickets?status=all&as_of=2025-06-01").AssertProp("asOf", "2025-06-01").AssertProp("total", 0)
	m.client.Get("/tickets?status=all&as_of=2099-01-01").AssertProp("asOf", "2026-12-01").AssertProp("total", 60)

	ticket := m.node(t, "tickets")
	m.client.Get(fmt.Sprintf("/graph/ticket/%d?as_of=2025-06-01", ticket)).AssertNotFound()
}

func TestTheInspectorShowsATicketWithItsProofs(t *testing.T) {
	m := signedIn(t, tests.New(t))
	ticket := m.node(t, "tickets")

	m.client.Get(fmt.Sprintf("/graph/ticket/%d", ticket)).
		AssertOK().
		AssertInertia("Graph/Show").
		AssertProp("node.key", fmt.Sprintf("ticket:%d", ticket)).
		AssertProp("impact.reached.0.distance", 1).
		AssertPropCount("impact.reached.0.path.edges", 1).
		AssertProp("note", nil)

	m.client.Get(fmt.Sprintf("/graph/vendor/%d", m.node(t, "vendors"))).AssertOK().AssertProp("triage", nil)
}

func TestUnknownAndForeignNodesLookTheSame(t *testing.T) {
	client := tests.New(t)
	mine, theirs := signedIn(t, client), signedIn(t, client)
	foreign := theirs.node(t, "tickets")

	for _, path := range []string{fmt.Sprintf("/graph/ticket/%d", foreign), "/graph/ticket/0", "/graph/planet/1", "/graph/ticket/abc"} {
		mine.client.Get(path).AssertNotFound()
	}
	mine.client.Post(fmt.Sprintf("/tickets/%d/notes", foreign), nil).AssertNotFound()
	client.AssertDatabaseEmpty("triage_notes")
}

func TestReseedingReplacesOnlyThisPortfolio(t *testing.T) {
	client := tests.New(t)
	mine, theirs := signedIn(t, client), signedIn(t, client)
	kept := theirs.node(t, "tickets")

	mine.client.Post("/simulation", url.Values{"seed": {"99"}}).AssertRedirectToRoute("simulation.show")

	mine.client.Get("/simulation").AssertOK().AssertInertia("Simulation/Show").
		AssertProp("organization.seed", 99).
		AssertProp("stats.nodes.ticket", 60)
	theirs.client.Get(fmt.Sprintf("/graph/ticket/%d", kept)).AssertOK()
}

func TestReseedingNeedsAValidSeedAndASyntheticPortfolio(t *testing.T) {
	m := signedIn(t, tests.New(t))
	m.client.Post("/simulation", url.Values{"seed": {"0"}}).AssertInvalid("seed")

	if _, err := db.Table("organizations").WhereEq("id", m.org.ID).Update(m.client.Context(), db.Values{"is_synthetic": false}); err != nil {
		t.Fatal(err)
	}
	m.client.Post("/simulation", url.Values{"seed": {"9"}}).AssertForbidden()
	m.client.Get("/simulation").AssertProp("organization.seed", 42).AssertProp("canReseed", false)
}

func TestAnEmptyPortfolioStillHasPages(t *testing.T) {
	client := tests.New(t)
	org := client.Create(factories.Organization)
	user := client.Create(factories.User, factories.MemberOf(org))
	client = client.ActingAs(&user)

	client.Get("/tickets").AssertOK().AssertProp("total", 0)
	client.Get("/simulation").AssertOK().AssertPropCount("vendors", 0)
}
