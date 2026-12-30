<script setup lang="ts">
defineProps<{ error: { status: number; message: string } }>();
</script>

<template>
    <main class="flex min-h-screen items-center justify-center gap-4 px-6 text-muted-foreground">
        <span class="border-r pr-4 text-lg font-medium text-foreground">{{ error.status }}</span>
        <p class="text-sm">{{ error.message }}</p>
    </main>
</template>
