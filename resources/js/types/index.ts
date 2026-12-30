export interface SharedProps {
    [key: string]: unknown;
    name: string;
    auth: { user: { id: number; name: string; email: string } | null };
}

export interface Organization {
    id: number;
    name: string;
    is_synthetic: boolean;
    seed: number;
    clock_at: string;
}
