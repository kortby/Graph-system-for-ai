<script setup lang="ts">
import { router } from '@inertiajs/vue3';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

const props = defineProps<{ asOf: string; clock: string }>();

function visit(date: string) {
    const url = new URL(window.location.href);
    url.searchParams.delete('page');
    if (date && date < props.clock) {
        url.searchParams.set('as_of', date);
    } else {
        url.searchParams.delete('as_of');
    }
    router.get(url.pathname + url.search, {}, { preserveScroll: true });
}
</script>

<template>
    <div class="flex items-center gap-2">
        <Label for="as-of" class="whitespace-nowrap text-muted-foreground">As of</Label>
        <Input
            id="as-of"
            type="date"
            class="w-40"
            :model-value="asOf"
            :max="clock"
            @change="visit(($event.target as HTMLInputElement).value)"
        />
        <Button v-if="asOf !== clock" variant="outline" size="sm" @click="visit('')">Back to now</Button>
    </div>
</template>
