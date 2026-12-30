# Graph Props

Graph Props is a learning project that models a rental portfolio as a graph and uses it to triage maintenance tickets. It ranks open tickets by risk, finds problems that keep coming back, recommends vendors, and asks a local AI model to write notes that cite the graph.

All of its data is synthetic. It runs as one [Laravel for Go](https://laravel.com/go/docs) application with PostgreSQL, Vue 3, Inertia, and shadcn-vue.

## Getting started

You need Go 1.27, Node.js 22.18 or later, PostgreSQL, and the `laravel` CLI. [Ollama](https://ollama.com) is optional.

```shell
createdb graph_props
cp .env.example .env          # then set DATABASE_URL to your PostgreSQL user
laravel key:generate
npm install
laravel migrate:fresh --seed  # drops every table in the database DATABASE_URL names
laravel dev
```

Open http://localhost:8000 and log in as `admin@test.com` with the password `Password1234`. Every `laravel db:seed` creates this user or resets its password, and refuses to run in production.

To see that organizations can't reach each other's data, log in as `southside@test.com` with the same password.

## Why a graph?

A ticket says "dead outlet in the bedroom". The useful questions are about what surrounds it:

- Has this unit had the same trouble before, under the same lease?
- Are other units in the building reporting it too?
- Who lives there, and what else could it affect?
- Which vendor under contract for this building finishes this kind of work?

Each answer means following relationships. A graph makes those relationships the data, so each question becomes a short walk.

## The model

There are six kinds of node and six kinds of directed edge:

```mermaid
graph LR
    Tenant -- SIGNS --> Lease
    Lease -- FOR --> Unit
    Ticket -- ON --> Unit
    Unit -- PART_OF --> Property
    Vendor -- RESOLVED --> Ticket
    Vendor -- SERVES --> Property
```

Every edge records when it began (`occurred_at`). Leases and vendor contracts also record when they end (`ended_at`). Every node and edge belongs to one organization.

A ticket's category and its assigned vendor are fields on the ticket, not nodes or edges. `RESOLVED` exists only for finished work, so the assigned vendor is what shows which jobs a vendor never finished.

## How data flows

```mermaid
graph TD
    G[portfolio.Generate] --> D[(Domain tables)]
    D -->|graph.Project, same transaction| P[(graph_nodes, graph_edges, graph_versions)]
    P -->|graph.Load| S[Snapshot in memory]
    S -->|At a date| V[View]
    V --> A[Analysis: ranking, patterns, risk]
    V --> B[Blast radius and proof paths]
    A --> C[Triage context]
    C --> M[AI model]
    M -->|grounding check| N[(triage_notes)]
    A --> UI[Vue pages]
    B --> UI
    N --> UI
```

1. **PostgreSQL is the source of truth.** The graph tables are a projection of the ordinary tables. Only `graph.Project` writes them, in the same transaction as the change.
2. **The database guards the graph.** Composite foreign keys that include `org_id` refuse edges to missing nodes and to another organization's nodes. A check constraint refuses edges between the wrong kinds.
3. **Each process keeps a snapshot in memory.** A snapshot never changes once built, so requests read it without locks.
4. **Every read checks the version.** Each projection takes a new number from a sequence. If the number in PostgreSQL differs from the snapshot's, the snapshot is rebuilt. The web server and queue worker stay in step without messaging each other.

## Looking at the past

`snapshot.At(date)` returns a `View` that hides everything after that date: tickets not yet opened, repairs not yet made, and lease endings nobody could know about yet. The algorithms exist only on views, so none of them can see the future by accident.

Add `?as_of=2026-06-01` to a page, or drag the slider on the Simulation page, to replay a day.

## What the graph computes

| Result | How it works | Code |
| --- | --- | --- |
| **Blast radius** | A breadth-first search from any node, with the shortest path that proves each result. It skips vendors, who would connect every building to every other. | `graph/traverse.go` |
| **Recurring pattern** | Three or more tickets of one category on one unit, under one lease, within 45 days. | `graph/motif.go` |
| **Cluster pattern** | One category in four or more units of a property within 14 days. | `graph/motif.go` |
| **Vendor score** | 55% completion rate, 30% speed, 15% centrality. | `graph/rank.go` |
| **Ticket risk** | 40% severity, 25% recent tickets on the unit, 20% patterns, 10% people and leases affected, 5% age. | `graph/analysis.go` |

- **Centrality is PageRank with the edges reversed.** Vendors have only outgoing edges, so ordinary PageRank would give them all the same rank.
- **Completion is weighted by severity and pulled towards the average.** One finished job out of one doesn't beat 95 out of 100. An open job counts against a vendor only after 14 days.
- **The weights are hand-picked starting points.** They aren't fitted to real outcomes.

## How AI notes stay grounded

This is a small form of GraphRAG: the graph, rather than a text search, decides what the model reads.

1. Go collects up to 60 nodes within two hops of the ticket, the computed facts, and the top three vendors. Tenants appear only as refs such as `T-0743`, never by name.
2. A queued job sends that text to the model and asks for a summary, actions, one vendor, and the refs it used as evidence.
3. `agents.CheckGrounding` rejects a note that cites a ref outside the context or a vendor who isn't a candidate.
4. If the note is rejected, or the model is offline or too slow, the app saves a note written from rules and says so on the page.

The check proves that everything cited exists. It can't prove that the model described it correctly, so read a note before acting on it.

### Choosing a model

The app uses `inkling-2-mini` through Ollama. To use another model, change `.env` and restart the app:

```ini
AI_PROVIDER=ollama
OLLAMA_URL=http://localhost:11434/v1
OLLAMA_MODEL=inkling-2-mini
```

The model runs only when you ask for a note. On a laptop, expect a note to take 20 seconds to a minute, with the fan running. Ollama then keeps the model in memory (about 22 GB) for a few minutes; `ollama stop inkling-2-mini` frees it sooner.

Ticket text goes to whichever provider you set here. With Ollama on your own machine, it stays there.

## The synthetic portfolio

`portfolio.Generate` builds 50 properties, 500 units, 1,200 tickets, and 40 vendors from a seed. It reads no clock and no global randomness, so a seed always gives the same portfolio. "Today" is fixed at December 1, 2026.

It also plants 8 recurring problems, 3 building-wide clusters, and 3 unreliable vendors. The tests check that the graph finds all of them.

## Where things live

| Path | Contents |
| --- | --- |
| `graph/` | Projection, snapshots, traversal, ranking, patterns, and AI context |
| `portfolio/` | The synthetic portfolio generator |
| `replay/` | Opens the logged-in organization's graph at `?as_of` |
| `agents/`, `jobs/` | The triage agent, its grounding check, and the job that runs it |
| `handlers/`, `resources/js/pages/` | The Triage queue, Graph inspector, and Simulation pages |
| `tests/feature/` | Tests of pages, tenancy, replay, syncing, and notes |

## Checks

```shell
go vet ./...
go test -race ./...
npm run types:check
npm run check
npm run build
```

The tests use their own databases beside `graph_props` and never call a real model. To measure loading and analysis, run `go test -run '^$' -bench Graph ./tests/feature`.

## License

Built on the Laravel for Go starter, which is open-sourced under the [MIT license](LICENSE.md).
