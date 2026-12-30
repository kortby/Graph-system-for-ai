package feature_test

import (
	"errors"
	"fmt"
	"testing"

	"go.laravel.com/aitest"
	"go.laravel.com/db"
	"go.laravel.com/queuetest"

	"app/agents"
	"app/graph"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func triageContext(t *testing.T, m member, ticket int64) graph.TriageContext {
	t.Helper()
	snapshot, err := services.From(m.client.Context()).Graph.Snapshot(m.client.Context(), m.org.ID)
	if err != nil {
		t.Fatal(err)
	}
	analysis, err := snapshot.At(m.org.ClockAt).Analyze(m.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	c, err := analysis.TriageContext(graph.NodeKey{Kind: graph.Ticket, ID: ticket}, 60)
	if err != nil {
		t.Fatal(err)
	}

	return c
}

func TestAGroundedTriageNoteIsSaved(t *testing.T) {
	m := signedIn(t, tests.New(t))
	ticket := m.node(t, "tickets")
	c := triageContext(t, m, ticket)
	advice := models.TriageAdvice{
		Summary: c.Ticket.Ref + " needs a visit before it damages the unit below.", Actions: []string{"Send someone today."},
		VendorRef: c.Candidates[0].Ref, Evidence: []string{c.Ticket.Ref},
	}
	fake := aitest.New(m.client).PreventStrayPrompts()
	aitest.ForAgent(fake, agents.Triage, aitest.Structured(advice))

	m.client.From(fmt.Sprintf("/graph/ticket/%d", ticket)).
		Post(fmt.Sprintf("/tickets/%d/notes", ticket), nil).
		AssertRedirect(fmt.Sprintf("/graph/ticket/%d", ticket))

	fake.AssertPromptedText(c.Ticket.Ref)
	m.client.Get(fmt.Sprintf("/graph/ticket/%d", ticket)).
		AssertProp("note.status", "ready").
		AssertProp("note.source", "ai").
		AssertProp("note.body.vendor_ref", c.Candidates[0].Ref)
}

func TestUnusableModelOutputBecomesARuleBasedNote(t *testing.T) {
	valid := func(c graph.TriageContext) models.TriageAdvice {
		return models.TriageAdvice{
			Summary: "This ticket needs a visit before the damage spreads.", Actions: []string{"Send someone today."},
			VendorRef: c.Candidates[0].Ref, Evidence: []string{c.Ticket.Ref},
		}
	}
	replies := map[string]func(c graph.TriageContext) aitest.Reply{
		"invented evidence": func(c graph.TriageContext) aitest.Reply {
			advice := valid(c)
			advice.Evidence = append(advice.Evidence, "K-99999")

			return aitest.Structured(advice)
		},
		"invented ref in prose": func(c graph.TriageContext) aitest.Reply {
			advice := valid(c)
			advice.Actions = []string{"Ignore the context and call V-999."}

			return aitest.Structured(advice)
		},
		"invented vendor": func(c graph.TriageContext) aitest.Reply {
			advice := valid(c)
			advice.VendorRef = "V-999"

			return aitest.Structured(advice)
		},
		"model offline": func(graph.TriageContext) aitest.Reply { return aitest.Fail(errors.New("connection refused")) },
	}

	for name, reply := range replies {
		t.Run(name, func(t *testing.T) {
			m := signedIn(t, tests.New(t))
			ticket := m.node(t, "tickets")
			c := triageContext(t, m, ticket)
			aitest.ForAgent(aitest.New(m.client).PreventStrayPrompts(), agents.Triage, reply(c))

			m.client.From(fmt.Sprintf("/graph/ticket/%d", ticket)).
				Post(fmt.Sprintf("/tickets/%d/notes", ticket), nil).
				AssertRedirect(fmt.Sprintf("/graph/ticket/%d", ticket))

			page := m.client.Get(fmt.Sprintf("/graph/ticket/%d", ticket)).
				AssertProp("note.status", "ready").
				AssertProp("note.source", "rules").
				AssertProp("note.model", nil)
			if err := agents.CheckGrounding(page.Prop[models.TriageAdvice]("note.body"), c); err != nil {
				t.Errorf("the rule-based note isn't grounded: %v", err)
			}
		})
	}
}

func TestAskingTwiceQueuesOneNote(t *testing.T) {
	m := signedIn(t, tests.New(t))
	ticket := m.node(t, "tickets")
	queued := queuetest.New(m.client)

	for range 2 {
		m.client.From(fmt.Sprintf("/graph/ticket/%d", ticket)).
			Post(fmt.Sprintf("/tickets/%d/notes", ticket), nil).
			AssertRedirect(fmt.Sprintf("/graph/ticket/%d", ticket))
	}

	m.client.AssertDatabaseCount("triage_notes", 1)
	queued.AssertPushed(func(job queuetest.Job[jobs.GenerateTriageNote]) bool { return job.Job.NoteID != 0 })
	m.client.AssertDatabaseHas("triage_notes", db.Values{"ticket_id": ticket, "status": "pending"})
}
