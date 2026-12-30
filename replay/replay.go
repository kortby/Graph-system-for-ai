// Package replay opens the signed-in user's graph at the moment a request asks
// for.
package replay

import (
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/graph"
	"app/models"
	"app/services"
)

type Moment struct {
	Organization models.Organization
	AsOf         time.Time
	View         graph.View
}

type query struct {
	AsOf *date.Date `json:"as_of"`
}

// Open reads ?as_of, which can't pass the organization's own clock.
func Open(r *web.Request) (Moment, error) {
	org, err := models.CurrentOrganization(r)
	if err != nil {
		return Moment{}, err
	}
	q, err := r.Query[query]()
	if err != nil {
		return Moment{}, err
	}

	asOf := org.ClockAt.UTC()
	if q.AsOf != nil {
		if requested := q.AsOf.In(time.UTC); requested.Before(asOf) {
			asOf = requested
		}
	}

	snapshot, err := services.From(r).Graph.Snapshot(r, org.ID)
	if err != nil {
		return Moment{}, err
	}

	return Moment{Organization: org, AsOf: asOf, View: snapshot.At(asOf)}, nil
}

// Props returns what every replayable page needs, along with props.
func (m Moment) Props(props inertia.Props) inertia.Props {
	props["organization"] = m.Organization
	props["asOf"] = date.Of(m.AsOf)
	props["clock"] = date.Of(m.Organization.ClockAt.UTC())

	return props
}

// Fail turns a missing node into a 404, so another organization's node looks
// the same as one that doesn't exist.
func Fail(err error) *web.Response {
	if errors.Is(err, graph.ErrNodeNotFound) {
		return web.Abort(404)
	}

	return web.Fail(err)
}
