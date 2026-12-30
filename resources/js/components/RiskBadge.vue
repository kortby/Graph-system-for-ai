<script setup lang="ts">
import { Badge } from '@/components/ui/badge';
import type { Risk, RiskLevel } from '@/types/graph';

defineProps<{ risk: Risk }>();

const styles: Record<RiskLevel, string> = {
    low: 'bg-secondary text-secondary-foreground',
    medium: 'bg-amber-100 text-amber-950',
    high: 'bg-orange-200 text-orange-950',
    critical: 'bg-red-700 text-white',
};
</script>

<template>
    <Badge :class="styles[risk.level]" class="capitalize tabular-nums">{{ risk.level }} {{ risk.value }}</Badge>
</template>
