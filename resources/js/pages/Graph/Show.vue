<script setup lang="ts">
import { Link, router, usePoll } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';
import GraphCanvas from '@/components/GraphCanvas.vue';
import ReplayDate from '@/components/ReplayDate.vue';
import RiskBadge from '@/components/RiskBadge.vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@/components/ui/sheet';
import AppLayout from '@/layouts/AppLayout.vue';
import { kindColors, kindOf, nodeUrl, replayUrl, shortDate, shortestPath } from '@/lib/graph';
import type { GraphNode, Impact, Motif, Risk, Subgraph, TriageNote, VendorScore } from '@/types/graph';

const props = defineProps<{
    asOf: string;
    clock: string;
    node: GraphNode;
    graph: Subgraph;
    impact: Impact;
    hops: number;
    triage: {
        features: { unit_velocity_90d: number; lease_tenure_days: number; affected: number; age_days: number };
        risk: Risk;
        vendors: VendorScore[];
        motifs: Motif[];
    } | null;
    note: TriageNote | null;
}>();

const nodes = computed(() => new Map(props.graph.nodes.map((node) => [node.key, node])));
const selected = ref<string | null>(null);
const selectedNode = computed(() => (selected.value ? nodes.value.get(selected.value) : undefined));
const proof = computed(() => {
    if (!selected.value) return null;
    const reached = props.impact.reached.find((item) => item.key === selected.value);
    return reached?.path ?? shortestPath(props.graph.edges, props.node.key, selected.value);
});
const refOf = (key: string) => nodes.value.get(key)?.ref ?? key;

function select(key: string) {
    selected.value = key === props.node.key ? null : key;
}

function setHops(hops: number) {
    const url = new URL(window.location.href);
    url.searchParams.set('hops', String(hops));
    router.get(url.pathname + url.search, {}, { preserveScroll: true, preserveState: true });
}

const requesting = ref(false);
function requestNote() {
    const id = props.node.key.split(':')[1];
    router.post(
        replayUrl(`/tickets/${id}/notes`, props.asOf, props.clock),
        {},
        {
            preserveScroll: true,
            onStart: () => (requesting.value = true),
            onFinish: () => (requesting.value = false),
        },
    );
}

const poll = usePoll(2000, { only: ['note'] }, { autoStart: false });
watch(
    () => props.note?.status,
    (status) => (status === 'pending' ? poll.start() : poll.stop()),
    { immediate: true },
);
</script>

<template>
    <AppLayout>
        <div class="mb-6 flex flex-wrap items-start justify-between gap-4">
            <div>
                <p class="text-sm text-muted-foreground capitalize">{{ kindOf(node.key) }} {{ node.ref }}</p>
                <h1 class="text-2xl font-semibold">{{ node.label }}</h1>
                <div class="mt-2 flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
                    <RiskBadge v-if="triage" :risk="triage.risk" />
                    <span>Since {{ shortDate(node.at) }}</span>
                    <span v-if="node.ticket">{{
                        node.ticket.resolved_at ? `resolved ${shortDate(node.ticket.resolved_at)}` : 'still open'
                    }}</span>
                    <Badge v-if="node.trade" variant="outline">{{ node.trade }}</Badge>
                </div>
            </div>
            <ReplayDate :as-of="asOf" :clock="clock" />
        </div>

        <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
            <div class="overflow-hidden rounded-lg border bg-card">
                <GraphCanvas :graph="graph" :origin="node.key" :path="proof" @select="select" />
                <div class="flex flex-wrap gap-4 border-t px-4 py-3 text-xs text-muted-foreground">
                    <span v-for="(color, kind) in kindColors" :key="kind" class="flex items-center gap-1.5 capitalize">
                        <span class="size-2.5 rounded-full" :style="{ backgroundColor: color }" />{{ kind }}
                    </span>
                    <span v-if="graph.truncated" class="ml-auto">Only the nearest nodes are shown.</span>
                </div>
            </div>

            <section class="flex max-h-[36rem] flex-col rounded-lg border bg-card">
                <div class="border-b p-4">
                    <h2 class="font-semibold">Blast radius</h2>
                    <p class="text-sm text-muted-foreground">
                        {{ impact.reached.length }} nodes within {{ hops }} {{ hops === 1 ? 'hop' : 'hops' }}
                    </p>
                    <div class="mt-2 flex gap-1" role="group" aria-label="Hops">
                        <Button
                            v-for="n in 4"
                            :key="n"
                            size="sm"
                            :variant="n === hops ? 'default' : 'outline'"
                            :aria-pressed="n === hops"
                            @click="setHops(n)"
                            >{{ n }}</Button
                        >
                    </div>
                </div>
                <ul class="overflow-y-auto p-2 text-sm">
                    <li v-for="item in impact.reached" :key="item.key">
                        <button
                            type="button"
                            class="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left hover:bg-accent"
                            @click="select(item.key)"
                        >
                            <span
                                class="size-2.5 shrink-0 rounded-full"
                                :style="{ backgroundColor: kindColors[kindOf(item.key)] }"
                            />
                            <span class="truncate">{{ nodes.get(item.key)?.label }}</span>
                            <span class="ml-auto shrink-0 text-xs text-muted-foreground">{{ refOf(item.key) }}</span>
                        </button>
                    </li>
                    <li v-if="impact.reached.length === 0" class="p-2 text-muted-foreground">
                        Nothing is connected yet.
                    </li>
                </ul>
            </section>
        </div>

        <div v-if="triage" class="mt-6 grid gap-6 lg:grid-cols-2">
            <Card>
                <CardHeader class="flex flex-row items-center justify-between">
                    <CardTitle>Triage note</CardTitle>
                    <Button size="sm" :disabled="requesting || note?.status === 'pending'" @click="requestNote">
                        {{ note?.status === 'pending' ? 'Writing note' : note ? 'Write again' : 'Write note' }}
                    </Button>
                </CardHeader>
                <CardContent class="text-sm" aria-live="polite">
                    <p v-if="!note" class="text-muted-foreground">
                        Writes a summary from the graph around this ticket, with every claim tied to a node.
                    </p>
                    <p v-else-if="note.status === 'pending'" class="text-muted-foreground">
                        Reading the graph around this ticket. This needs the queue worker to be running.
                    </p>
                    <p v-else-if="note.status === 'failed' || !note.body" class="text-destructive">
                        The note could not be written. Check the queue worker's log, then write it again.
                    </p>
                    <div v-else class="grid gap-3">
                        <p>{{ note.body.summary }}</p>
                        <ul class="list-disc pl-5">
                            <li v-for="action in note.body.actions" :key="action">{{ action }}</li>
                        </ul>
                        <p class="text-muted-foreground">Evidence: {{ note.body.evidence.join(', ') }}</p>
                        <p class="text-xs text-muted-foreground">
                            <template v-if="note.source === 'ai'">Written by {{ note.model }}.</template>
                            <template v-else>Written from rules. {{ note.fallback_reason }}</template>
                        </p>
                    </div>
                </CardContent>
            </Card>

            <Card>
                <CardHeader><CardTitle>Vendors for this ticket</CardTitle></CardHeader>
                <CardContent class="text-sm">
                    <ol class="grid gap-3">
                        <li v-for="vendor in triage.vendors" :key="vendor.key" class="flex items-baseline gap-3">
                            <span class="w-8 font-semibold tabular-nums">{{ Math.round(vendor.score) }}</span>
                            <div>
                                <Link :href="nodeUrl(vendor.key, asOf, clock)" class="font-medium hover:underline">{{
                                    vendor.name
                                }}</Link>
                                <p class="text-muted-foreground">
                                    Resolved {{ vendor.resolved }} of {{ vendor.settled }}, median
                                    {{ Math.round(vendor.median_hours) }}h
                                </p>
                            </div>
                        </li>
                        <li v-if="triage.vendors.length === 0" class="text-muted-foreground">
                            No vendor of this trade has a contract for the property.
                        </li>
                    </ol>
                    <p v-for="motif in triage.motifs" :key="motif.kind" class="mt-4 rounded-md bg-accent p-3">
                        Part of a {{ motif.kind }} {{ motif.category }} pattern: {{ motif.tickets.length }} tickets from
                        {{ shortDate(motif.from) }} to {{ shortDate(motif.to) }}.
                    </p>
                </CardContent>
            </Card>
        </div>

        <Sheet :modal="false" :open="!!selectedNode" @update:open="(open: boolean) => !open && (selected = null)">
            <SheetContent v-if="selectedNode">
                <SheetHeader>
                    <SheetTitle>{{ selectedNode.label }}</SheetTitle>
                    <SheetDescription class="capitalize"
                        >{{ kindOf(selectedNode.key) }} {{ selectedNode.ref }}</SheetDescription
                    >
                </SheetHeader>
                <div class="grid gap-4 px-4 text-sm">
                    <p v-if="selectedNode.ticket">{{ selectedNode.ticket.description }}</p>
                    <div v-if="proof">
                        <h3 class="mb-2 font-semibold">How it connects to {{ node.ref }}</h3>
                        <ol class="grid gap-2 border-l-2 pl-4">
                            <li v-for="(edge, i) in proof.edges" :key="i">
                                {{ refOf(edge.from) }} <strong class="text-xs">{{ edge.kind }}</strong>
                                {{ refOf(edge.to) }}
                                <span class="block text-xs text-muted-foreground">since {{ shortDate(edge.at) }}</span>
                            </li>
                        </ol>
                    </div>
                    <Button as-child>
                        <Link :href="nodeUrl(selectedNode.key, asOf, clock)">Inspect {{ selectedNode.ref }}</Link>
                    </Button>
                </div>
            </SheetContent>
        </Sheet>
    </AppLayout>
</template>
