<script setup lang="ts">
import { Form, Link, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import ReplayDate from '@/components/ReplayDate.vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Slider } from '@/components/ui/slider';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/AppLayout.vue';
import { nodeUrl, replayUrl, shortDate } from '@/lib/graph';
import type { Organization } from '@/types';
import type { GraphNode, Motif, VendorScore } from '@/types/graph';

const props = defineProps<{
    organization: Organization;
    asOf: string;
    clock: string;
    firstReplay: string;
    stats: { nodes: Record<string, number>; edges: Record<string, number>; version: number };
    vendors: VendorScore[];
    motifs: Motif[];
    motifNodes: Record<string, GraphNode>;
    canReseed: boolean;
}>();

const day = 86_400_000;
const first = Date.parse(props.firstReplay);
const span = Math.round((Date.parse(props.clock) - first) / day);
const position = ref([Math.max(0, Math.round((Date.parse(props.asOf) - first) / day))]);
const date = computed(() => new Date(first + (position.value[0] ?? span) * day).toISOString().slice(0, 10));

function replay() {
    router.get(replayUrl('/simulation', date.value, props.clock), {}, { preserveScroll: true, preserveState: true });
}
</script>

<template>
    <AppLayout>
        <div class="mb-6 flex flex-wrap items-end justify-between gap-4">
            <div>
                <h1 class="text-2xl font-semibold">Simulation</h1>
                <p class="text-muted-foreground">
                    {{ organization.name }}, seed {{ organization.seed }}, graph version {{ stats.version }}
                </p>
            </div>
            <ReplayDate :key="asOf" :as-of="asOf" :clock="clock" />
        </div>

        <div class="grid gap-6 lg:grid-cols-2">
            <section class="rounded-lg border bg-card p-5">
                <h2 class="font-semibold">Replay the last year</h2>
                <p class="mt-1 text-sm text-muted-foreground">
                    Everything on this page is computed as if today were {{ shortDate(date) }}.
                </p>
                <Slider
                    v-model="position"
                    class="mt-6"
                    :max="span"
                    :step="1"
                    aria-label="Replay date"
                    @value-commit="replay"
                />
                <div class="mt-2 flex justify-between text-xs text-muted-foreground">
                    <span>{{ shortDate(firstReplay) }}</span><span>{{ shortDate(clock) }}</span>
                </div>
            </section>

            <section class="rounded-lg border bg-card p-5">
                <h2 class="font-semibold">Re-seed the portfolio</h2>
                <p class="mt-1 text-sm text-muted-foreground">
                    Replaces every property, lease, ticket and triage note in {{ organization.name }}. The same seed
                    always builds the same portfolio.
                </p>
                <Form
                    v-if="canReseed"
                    v-slot="{ errors, processing }"
                    action="/simulation"
                    method="post"
                    class="mt-4 flex flex-wrap items-end gap-3"
                >
                    <div class="grid gap-2">
                        <Label for="seed">Seed</Label>
                        <Input
                            id="seed"
                            name="seed"
                            type="number"
                            min="1"
                            max="1000000"
                            class="w-40"
                            :default-value="organization.seed"
                        />
                    </div>
                    <Button type="submit" variant="destructive" :disabled="processing">Replace portfolio</Button>
                    <p v-if="errors.seed" class="w-full text-sm text-destructive" role="alert">{{ errors.seed }}</p>
                </Form>
                <p v-else class="mt-4 text-sm">This portfolio can't be re-seeded.</p>
            </section>

            <section class="rounded-lg border bg-card p-5">
                <h2 class="mb-3 font-semibold">Graph size</h2>
                <div class="grid grid-cols-2 gap-8 text-sm">
                    <dl v-for="(counts, name) in { nodes: stats.nodes, edges: stats.edges }" :key="name">
                        <div v-for="(count, kind) in counts" :key="kind" class="flex justify-between border-b py-1.5">
                            <dt class="text-muted-foreground">{{ kind }}</dt>
                            <dd class="tabular-nums">{{ count.toLocaleString('en-US') }}</dd>
                        </div>
                    </dl>
                </div>
            </section>

            <section class="rounded-lg border bg-card p-5">
                <h2 class="mb-3 font-semibold">Patterns found</h2>
                <ul class="grid max-h-80 gap-1 overflow-y-auto text-sm">
                    <li
                        v-for="motif in motifs"
                        :key="motif.kind + motif.shared[0] + motif.category"
                        class="border-b py-2"
                    >
                        <Link
                            :href="nodeUrl(motif.shared[0] ?? '', asOf, clock)"
                            class="font-medium underline-offset-4 hover:underline"
                            >{{ motifNodes[motif.shared[0] ?? '']?.ref }}</Link
                        >
                        {{ motif.kind === 'recurring' ? 'keeps having' : 'has a spread of' }} {{ motif.category }}
                        tickets
                        <span class="block text-xs text-muted-foreground">
                            {{ motif.tickets.length }} from {{ shortDate(motif.from) }} to {{ shortDate(motif.to) }}
                        </span>
                    </li>
                    <li v-if="motifs.length === 0" class="text-muted-foreground">No patterns by this date.</li>
                </ul>
            </section>
        </div>

        <section class="mt-6 rounded-lg border bg-card">
            <h2 class="p-5 pb-2 font-semibold">Vendor reliability</h2>
            <Table>
                <TableHeader>
                    <TableRow>
                        <TableHead>Vendor</TableHead>
                        <TableHead class="text-right">Score</TableHead>
                        <TableHead class="text-right">Completion</TableHead>
                        <TableHead class="text-right">Median time</TableHead>
                        <TableHead class="text-right">Centrality</TableHead>
                        <TableHead class="text-right">Links</TableHead>
                    </TableRow>
                </TableHeader>
                <TableBody>
                    <TableRow v-for="vendor in vendors" :key="vendor.key" class="tabular-nums">
                        <TableCell>
                            <Link :href="nodeUrl(vendor.key, asOf, clock)" class="font-medium hover:underline">{{
                                vendor.name
                            }}</Link>
                            <span class="ml-2 text-xs text-muted-foreground">{{ vendor.ref }}</span>
                        </TableCell>
                        <TableCell class="text-right">{{ Math.round(vendor.score) }}</TableCell>
                        <TableCell class="text-right">{{ Math.round(vendor.completion * 100) }}%</TableCell>
                        <TableCell class="text-right">{{ Math.round(vendor.median_hours) }}h</TableCell>
                        <TableCell class="text-right">{{ vendor.centrality.toFixed(2) }}</TableCell>
                        <TableCell class="text-right">{{ vendor.degree }}</TableCell>
                    </TableRow>
                </TableBody>
            </Table>
        </section>
    </AppLayout>
</template>
