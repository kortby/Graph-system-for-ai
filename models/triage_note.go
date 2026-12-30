package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type NoteStatus string

const (
	NotePending NoteStatus = "pending"
	NoteReady   NoteStatus = "ready"
	NoteFailed  NoteStatus = "failed"
)

type NoteSource string

const (
	NoteFromAI    NoteSource = "ai"
	NoteFromRules NoteSource = "rules"
)

type TriageNote struct {
	model.Model

	ID             int64                  `json:"id"`
	OrgID          int64                  `json:"-"`
	TicketID       int64                  `json:"ticket_id"`
	AsOf           time.Time              `json:"as_of"`
	GraphVersion   int64                  `json:"graph_version"`
	Status         NoteStatus             `json:"status"`
	Source         *NoteSource            `json:"source"`
	Body           *db.JSON[TriageAdvice] `json:"body"`
	AIModel        *string                `json:"model" db:"model"`
	FallbackReason *string                `json:"fallback_reason"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

type TriageAdvice struct {
	Summary   string   `json:"summary" description:"What is wrong and why it matters, in at most three short sentences." ai:"min_len=20,max_len=1200"`
	Actions   []string `json:"actions" description:"Next steps for the property manager." ai:"min_len=1,max_len=5"`
	VendorRef string   `json:"vendor_ref" description:"The ref of one listed vendor, or an empty string when none is listed."`
	Evidence  []string `json:"evidence" description:"Refs from the context that support the summary, such as K-00012." ai:"min_len=1,max_len=12"`
}
