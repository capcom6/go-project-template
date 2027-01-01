<script lang="ts">
	import { getContext } from "svelte";
	import { cn } from "#lib/utils.ts";
	import { TABS_KEY } from "./tabs.svelte";

	interface Props {
		value: string;
		class?: string;
		children?: import("svelte").Snippet;
	}

	let { value: tabValue, class: className, children }: Props = $props();

	const ctx = getContext<{
		get value(): string;
		setValue: (v: string) => void;
		idPrefix: string;
	}>(TABS_KEY);
	if (!ctx)
		throw new Error("TabsContent must be used within a Tabs component.");
	const isActive = $derived(ctx.value === tabValue);
	const panelId = $derived(`tab-panel-${ctx.idPrefix}-${encodeURIComponent(tabValue)}`);
	const triggerId = $derived(`tab-trigger-${ctx.idPrefix}-${encodeURIComponent(tabValue)}`);
</script>

{#if isActive}
	<div
		id={panelId}
		class={cn(
			"mt-4 ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus:ring-ring focus-visible:ring-offset-2",
			className,
		)}
		role="tabpanel"
		aria-labelledby={triggerId}
		tabindex="0"
	>
		{#if children}
			{@render children()}
		{/if}
	</div>
{/if}
