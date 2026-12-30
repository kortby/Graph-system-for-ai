package jobs

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/agents"
	"app/graph"
	"app/models"
	"app/services"
)

const contextNodes = 60

type GenerateTriageNote struct {
	NoteID int64
}

func (GenerateTriageNote) JobOptions() queue.Options {
	return queue.Options{Timeout: 4 * time.Minute}
}

func (j GenerateTriageNote) Handle(ctx context.Context) error {
	note, err := model.Find[models.TriageNote](ctx, j.NoteID)
	if err != nil {
		return err
	}

	snapshot, err := services.From(ctx).Graph.Snapshot(ctx, note.OrgID)
	if err != nil {
		return err
	}
	analysis, err := snapshot.At(note.AsOf).Analyze(ctx)
	if err != nil {
		return err
	}
	triage, err := analysis.TriageContext(graph.NodeKey{Kind: graph.Ticket, ID: note.TicketID}, contextNodes)
	if err != nil {
		return err
	}

	source, advice := models.NoteFromAI, models.TriageAdvice{}
	res, err := agents.Triage.Prompt(triage.Text).Run(ctx)
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	if err != nil {
		slog.WarnContext(ctx, "Triage model failed", "note_id", note.ID, "error", err)
		note.FallbackReason = new("The model did not return a usable note.")
	} else if err := agents.CheckGrounding(res.Output, triage); err != nil {
		slog.WarnContext(ctx, "Triage note was not grounded", "note_id", note.ID, "error", err)
		note.FallbackReason = new("The model's note cited something outside the graph context.")
	} else {
		advice, note.AIModel = res.Output, &res.Model
	}
	if note.FallbackReason != nil {
		source, advice = models.NoteFromRules, agents.RuleBasedAdvice(triage)
	}

	note.Status, note.Source, note.GraphVersion = models.NoteReady, &source, snapshot.Version
	note.Body = new(db.NewJSON(advice))

	return model.Save(ctx, &note)
}

func (j GenerateTriageNote) Failed(ctx context.Context, _ error) error {
	_, err := model.Query[models.TriageNote]().WhereEq("id", j.NoteID).Update(ctx, db.Values{"status": models.NoteFailed})

	return err
}
