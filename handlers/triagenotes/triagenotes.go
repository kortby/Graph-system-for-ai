package triagenotes

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/graph"
	"app/jobs"
	"app/models"
	"app/replay"
)

func Store(r *web.Request) *web.Response {
	ticketID, err := r.PathInt("ticket")
	if err != nil {
		return web.Fail(err)
	}
	moment, err := replay.Open(r)
	if err != nil {
		return web.Fail(err)
	}
	if _, ok := moment.View.Node(graph.NodeKey{Kind: graph.Ticket, ID: ticketID}); !ok {
		return replay.Fail(graph.ErrNodeNotFound)
	}

	pending, err := model.Query[models.TriageNote]().
		WhereEq("org_id", moment.Organization.ID).
		WhereEq("ticket_id", ticketID).
		WhereEq("as_of", moment.AsOf).
		WhereEq("status", models.NotePending).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if pending {
		return web.Back()
	}

	note := models.TriageNote{
		OrgID: moment.Organization.ID, TicketID: ticketID, AsOf: moment.AsOf,
		GraphVersion: moment.View.Version(), Status: models.NotePending,
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &note); err != nil {
			return err
		}
		_, err := queue.Dispatch(ctx, jobs.GenerateTriageNote{NoteID: note.ID})

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
