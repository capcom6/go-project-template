<script lang="ts">
	import { onMount } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { request, errorMessage } from '#lib/api.ts';
	import { Button } from '#lib/components/ui/button/index.js';
	import {
		Card,
		CardContent,
		CardDescription,
		CardHeader,
		CardTitle,
	} from '#lib/components/ui/card/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';

	type ExampleResponse = { message: string; value: string };

	let data = $state<ExampleResponse | null>(null);
	let loading = $state(true);
	let error = $state('');

	async function load() {
		loading = true;
		error = '';
		try {
			data = await request<ExampleResponse>('/example/');
		} catch (e: unknown) {
			error = errorMessage(e);
			toast.error(error);
		} finally {
			loading = false;
		}
	}

	onMount(load);
</script>

<div class="space-y-6">
	<div>
		<h1 class="text-2xl font-bold">Dashboard</h1>
		<p class="text-muted-foreground">Frontend pattern wired to the example API endpoint.</p>
	</div>

	<Card>
		<CardHeader>
			<CardTitle>GET /api/v1/example/</CardTitle>
			<CardDescription>Starter example — replace with real data calls via #lib/api.ts.</CardDescription>
		</CardHeader>
		<CardContent class="space-y-4">
			{#if loading}
				<Skeleton class="h-4 w-64" />
				<Skeleton class="h-4 w-40" />
			{:else if error}
				<p class="text-destructive">{error}</p>
			{:else if data}
				<p><span class="font-medium">Message:</span> {data.message}</p>
				<p><span class="font-medium">Value:</span> {data.value}</p>
			{/if}
			<Button onclick={load} disabled={loading}>
				{loading ? 'Loading...' : 'Reload'}
			</Button>
		</CardContent>
	</Card>
</div>
