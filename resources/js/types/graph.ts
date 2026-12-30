export type NodeKind = 'property' | 'unit' | 'tenant' | 'lease' | 'ticket' | 'vendor';
export type RiskLevel = 'low' | 'medium' | 'high' | 'critical';
export type MotifKind = 'recurring' | 'cluster';

export interface GraphNode {
    key: string;
    ref: string;
    label: string;
    at: string;
    trade?: string;
    ticket?: {
        category: string;
        severity: number;
        description: string;
        assigned_at: string | null;
        resolved_at: string | null;
    };
}

export interface GraphEdge {
    kind: string;
    from: string;
    to: string;
    at: string;
    ended: string | null;
}

export interface Path {
    nodes: string[];
    edges: GraphEdge[];
}

export interface Impact {
    origin: string;
    reached: { key: string; distance: number; path: Path }[];
    counts: Partial<Record<NodeKind, number>>;
    truncated: boolean;
}

export interface Subgraph {
    nodes: GraphNode[];
    edges: GraphEdge[];
    truncated: boolean;
}

export interface Risk {
    value: number;
    level: RiskLevel;
    factors: Record<string, number>;
}

export interface VendorScore {
    key: string;
    ref: string;
    name: string;
    score: number;
    completion: number;
    median_hours: number;
    centrality: number;
    degree: number;
    resolved: number;
    settled: number;
}

export interface Motif {
    kind: MotifKind;
    category: string;
    shared: string[];
    tickets: string[];
    from: string;
    to: string;
}

export interface TriageNote {
    id: number;
    status: 'pending' | 'ready' | 'failed';
    source: 'ai' | 'rules' | null;
    model: string | null;
    fallback_reason: string | null;
    body: { summary: string; actions: string[]; vendor_ref: string; evidence: string[] } | null;
}
