import type { GraphEdge, NodeKind, Path } from '@/types/graph';

export const kindColors: Record<NodeKind, string> = {
    ticket: '#c2410c',
    unit: '#0f766e',
    property: '#1e3a5f',
    lease: '#7c5e10',
    tenant: '#6b4c9a',
    vendor: '#4d7c0f',
};

export function kindOf(key: string): NodeKind {
    return key.split(':')[0] as NodeKind;
}

export function nodeUrl(key: string, asOf: string, clock: string): string {
    return replayUrl(`/graph/${key.replace(':', '/')}`, asOf, clock);
}

/** Keeps the replay date in a link, unless the page already shows the present. */
export function replayUrl(path: string, asOf: string, clock: string): string {
    return asOf === clock ? path : `${path}?as_of=${asOf}`;
}

export function shortDate(value: string): string {
    return new Date(value).toLocaleDateString('en-US', {
        year: 'numeric',
        month: 'short',
        day: 'numeric',
        timeZone: 'UTC',
    });
}

/** Finds a shortest path over the drawn edges, ignoring their direction. */
export function shortestPath(edges: GraphEdge[], from: string, to: string): Path | null {
    const paths = new Map<string, Path>([[from, { nodes: [from], edges: [] }]]);
    for (const [current, path] of paths) {
        if (current === to) {
            return path;
        }
        for (const edge of edges) {
            const next = edge.from === current ? edge.to : edge.to === current ? edge.from : null;
            if (next && !paths.has(next)) {
                paths.set(next, { nodes: [...path.nodes, next], edges: [...path.edges, edge] });
            }
        }
    }

    return null;
}
