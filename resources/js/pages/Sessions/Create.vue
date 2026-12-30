<script setup lang="ts">
import { Form } from '@inertiajs/vue3';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
</script>

<template>
    <main class="flex min-h-screen items-center justify-center px-6">
        <Form v-slot="{ errors, processing }" action="/login" method="post" class="grid w-full max-w-sm gap-5">
            <div class="grid gap-1">
                <h1 class="text-2xl font-semibold">Log in to Graph Props</h1>
                <p class="text-sm text-muted-foreground">Maintenance triage for your rental portfolio.</p>
            </div>
            <div class="grid gap-2">
                <Label for="email">Email</Label>
                <Input
                    id="email"
                    name="email"
                    type="email"
                    autocomplete="username"
                    required
                    :aria-invalid="!!errors.email"
                />
                <p v-if="errors.email" class="text-sm text-destructive" role="alert">{{ errors.email }}</p>
            </div>
            <div class="grid gap-2">
                <Label for="password">Password</Label>
                <Input id="password" name="password" type="password" autocomplete="current-password" required />
                <p v-if="errors.password" class="text-sm text-destructive" role="alert">{{ errors.password }}</p>
            </div>
            <Button type="submit" :disabled="processing">Log in</Button>
        </Form>
    </main>
</template>
