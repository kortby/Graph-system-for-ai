<script setup lang="ts">
import cytoscape from 'cytoscape';
import { onBeforeUnmount, onMounted, useTemplateRef, watch } from 'vue';
import { kindColors, kindOf, shortestPath } from '@/lib/graph';
import type { Path, Subgraph } from '@/types/graph';

const props = defineProps<{ graph: Subgraph; origin: string; path: Path | null }>();
const emit = defineEmits<{ select: [key: string] }>();

const container = useTemplateRef('container');
let cy: cytoscape.Core | undefined;

const edgeId = (edge: { kind: string; from: string; to: string; at: string }) =>
    [edge.kind, edge.from, edge.to, edge.at].join('|');

function draw() {
    cy?.destroy();
    cy = cytoscape({
        container: container.value,
        elements: [
            ...props.graph.nodes.map((node) => ({
                data: {
                    id: node.key,
                    label: node.ref,
                    color: kindColors[kindOf(node.key)],
                    hops: shortestPath(props.graph.edges, props.origin, node.key)?.edges.length ?? 5,
                },
            })),
            ...props.graph.edges.map((edge) => ({
                data: { id: edgeId(edge), source: edge.from, target: edge.to, label: edge.kind },
            })),
        ],
        style: [
            {
                selector: 'node',
                style: {
                    'background-color': 'data(color)',
                    label: 'data(label)',
                    color: '#333',
                    'font-size': 9,
                    'text-valign': 'bottom',
                    'text-margin-y': 3,
                    width: 20,
                    height: 20,
                },
            },
            {
                selector: 'edge',
                style: {
                    width: 1,
                    'line-color': '#c9c6bd',
                    'target-arrow-color': '#c9c6bd',
                    'target-arrow-shape': 'triangle',
                    'arrow-scale': 0.7,
                    'curve-style': 'bezier',
                },
            },
            { selector: '.origin', style: { width: 32, height: 32, 'border-width': 3, 'border-color': '#1c1c1c' } },
            { selector: '.faded', style: { opacity: 0.2 } },
            {
                selector: 'edge.proof',
                style: {
                    width: 3,
                    'line-color': '#1c1c1c',
                    'target-arrow-color': '#1c1c1c',
                    label: 'data(label)',
                    'font-size': 8,
                    'text-background-color': '#fff',
                    'text-background-opacity': 1,
                },
            },
        ],
        layout: {
            name: 'concentric',
            concentric: (node) => 10 - Number(node.data('hops')),
            levelWidth: () => 1,
            minNodeSpacing: 16,
            animate: false,
        },
        minZoom: 0.3,
        maxZoom: 3,
    });
    cy.getElementById(props.origin).addClass('origin');
    cy.on('tap', 'node', (event) => emit('select', event.target.id()));
    highlight();
}

function highlight() {
    if (!cy) {
        return;
    }
    cy.elements().removeClass('faded proof');
    if (!props.path) {
        return;
    }
    cy.elements().addClass('faded');
    for (const key of props.path.nodes) {
        cy.getElementById(key).removeClass('faded');
    }
    for (const edge of props.path.edges) {
        cy.getElementById(edgeId(edge)).removeClass('faded').addClass('proof');
    }
}

onMounted(draw);
onBeforeUnmount(() => cy?.destroy());
watch(() => props.graph, draw);
watch(() => props.path, highlight);
</script>

<template>
    <div
        ref="container"
        class="h-[32rem] w-full"
        role="img"
        aria-label="Graph of nearby nodes. The list beside it holds the same nodes."
    />
</template>
