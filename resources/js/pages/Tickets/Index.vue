<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3';
import { reactive } from 'vue';
import ReplayDate from '@/components/ReplayDate.vue';
import RiskBadge from '@/components/RiskBadge.vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/AppLayout.vue';
import { nodeUrl, shortDate } from '@/lib/graph';
import type { Organization } from '@/types';
import type { MotifKind, Risk, VendorScore } from '@/types/graph';

interface Row {
    id: number;
    ref: string;
    title: string;
    category: string;
    opened_at: string;
    resolved_at: string | null;
    unit: string;
    property: string;
    risk: Risk;
    motifs: MotifKind[];
    vendor: VendorScore | null;
}

const props = defineProps<{
    organization: Organization;
    asOf: string;
    clock: string;
    tickets: Row[];
    total: number;
    pages: number;
    filters: { search: string; status: string; level: string; category: string; page: number };
    categories: string[];
}>();

const any = 'any';
const form = reactive({
    search: props.filters.search,
    status: props.filters.status,
    level: props.filters.level || any,
    category: props.filters.category || any,
});

function visit(page = 1) {
    const query: Record<string, string | number> = { status: form.status };
    if (form.search) query.search = form.search;
    if (form.level !== any) query.level = form.level;
    if (form.category !== any) query.category = form.category;
    if (page > 1) query.page = page;
    if (props.asOf !== props.clock) query.as_of = props.asOf;
    router.get('/tickets', query, { preserveState: true });
}

const selects = [
    { field: 'status', label: 'Status', options: ['open', 'resolved', 'all'] },
    { field: 'level', label: 'Risk', options: [any, 'critical', 'high', 'medium', 'low'] },
    { field: 'category', label: 'Category', options: [any, ...props.categories] },
] as const;

const motifLabels: Record<MotifKind, string> = { recurring: 'Keeps coming back', cluster: 'Spreading in building' };
</script>

<template>
    <AppLayout>
        <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
            <div>
                <h1 class="text-2xl font-semibold">Triage queue</h1>
                <p class="text-muted-foreground">{{ organization.name }}: {{ total }} tickets, riskiest first</p>
            </div>
            <ReplayDate :as-of="asOf" :clock="clock" />
        </div>

        <form class="mb-4 flex flex-wrap gap-2" @submit.prevent="visit()">
            <Input v-model="form.search" class="w-64" placeholder="Search by title or ref" aria-label="Search" />
            <Select
                v-for="select in selects"
                :key="select.field"
                v-model="form[select.field]"
                @update:model-value="visit()"
            >
                <SelectTrigger class="w-40 capitalize" :aria-label="select.label"><SelectValue /></SelectTrigger>
                <SelectContent>
                    <SelectItem v-for="option in select.options" :key="option" :value="option" class="capitalize">
                        {{ option === any ? `Any ${select.label.toLowerCase()}` : option }}
                    </SelectItem>
                </SelectContent>
            </Select>
            <Button type="submit" variant="outline">Search</Button>
        </form>

        <div class="rounded-lg border bg-card">
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Risk</TableHead>
                        <TableHead>Ticket</TableHead>
                        <TableHead>Location</TableHead>
                        <TableHead>Opened</TableHead>
                        <TableHead>Recommended vendor</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    <TableRow v-for="ticket in tickets" :key="ticket.id">
                        <TableCell><RiskBadge :risk="ticket.risk" /></TableCell>
                        <TableCell>
                            <Link
                                :href="nodeUrl(`ticket:${ticket.id}`, asOf, clock)"
                                class="font-medium underline-offset-4 hover:underline"
                                >{{ ticket.title }}</Link
                            >
                            <div class="mt-1 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                                <span>{{ ticket.ref }}, {{ ticket.category }}</span>
                                <Badge v-for="motif in ticket.motifs" :key="motif" variant="outline">{{
                                    motifLabels[motif]
                                }}</Badge>
                            </div>
                        </TableCell>
                        <TableCell>
                            {{ ticket.property }}
                            <div class="text-xs text-muted-foreground">{{ ticket.unit }}</div>
                        </TableCell>
                        <TableCell class="whitespace-nowrap">
                            {{ shortDate(ticket.opened_at) }}
                            <div v-if="ticket.resolved_at" class="text-xs text-muted-foreground">
                                Resolved {{ shortDate(ticket.resolved_at) }}
                            </div>
                        </TableCell>
                        <TableCell>
                            <template v-if="ticket.vendor">
                                {{ ticket.vendor.name }}
                                <div class="text-xs text-muted-foreground tabular-nums">
                                    Completes {{ Math.round(ticket.vendor.completion * 100) }}%, median
                                    {{ Math.round(ticket.vendor.median_hours) }}h
                                </div>
                            </template>
                            <span v-else class="text-muted-foreground">No vendor under contract</span>
                        </TableCell>
                    </TableRow>
                    <TableRow v-if="tickets.length === 0">
                        <TableCell colspan="5" class="py-12 text-center text-muted-foreground">
                            No tickets match these filters on {{ shortDate(asOf) }}.
                        </TableCell>
                    </TableRow>
                </TableBody>
            </Table>
        </div>

        <nav v-if="pages > 1" class="mt-4 flex items-center justify-end gap-3 text-sm" aria-label="Pages">
            <span class="text-muted-foreground tabular-nums">Page {{ filters.page }} of {{ pages }}</span>
            <Button variant="outline" size="sm" :disabled="filters.page <= 1" @click="visit(filters.page - 1)"
                >Previous</Button
            >
            <Button variant="outline" size="sm" :disabled="filters.page >= pages" @click="visit(filters.page + 1)"
                >Next</Button
            >
        </nav>
    </AppLayout>
</template>
