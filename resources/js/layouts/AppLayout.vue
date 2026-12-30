<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';
import { Button } from '@/components/ui/button';
import type { SharedProps } from '@/types';

const page = usePage<SharedProps>();
const user = computed(() => page.props.auth.user);

const links = [
    { href: '/tickets', label: 'Triage queue' },
    { href: '/simulation', label: 'Simulation' },
];
</script>

<template>
    <div class="min-h-screen">
        <header class="border-b bg-card">
            <div class="mx-auto flex h-14 max-w-7xl items-center gap-6 px-6">
                <span class="font-semibold">Graph Props</span>
                <nav class="flex gap-1 text-sm">
                    <Link
                        v-for="link in links"
                        :key="link.href"
                        :href="link.href"
                        class="rounded-md px-3 py-1.5 text-muted-foreground hover:bg-accent hover:text-accent-foreground"
                        :class="{ 'bg-accent text-accent-foreground': page.url.startsWith(link.href) }"
                        >{{ link.label }}</Link
                    >
                </nav>
                <div class="ml-auto flex items-center gap-3 text-sm text-muted-foreground">
                    <span>{{ user?.name }}</span>
                    <Button as-child variant="outline" size="sm">
                        <Link href="/logout" method="post" as="button">Log out</Link>
                    </Button>
                </div>
            </div>
        </header>
        <main class="mx-auto max-w-7xl px-6 py-8"><slot /></main>
    </div>
</template>
