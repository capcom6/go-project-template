<script lang="ts">
	import { onMount } from "svelte";
	import "../app.css";
	import {
		theme,
		resolvedTheme,
		load as loadTheme,
		toggle as toggleTheme,
	} from "#lib/theme.svelte.ts";
	import { Toaster } from "svelte-sonner";

	let { children }: { children: import("svelte").Snippet } = $props();

	let sidebarOpen = $state(false);

	onMount(() => {
		loadTheme();
	});

	$effect(() => {
		const root = document.documentElement;
		if (resolvedTheme() === "dark") {
			root.classList.add("dark");
		} else {
			root.classList.remove("dark");
		}
	});

	const navItems = [
		{ href: "/", label: "Dashboard", icon: "LayoutDashboard" },
	];

	function navClass(href: string) {
		const active = href === "/"
			? window.location.pathname === "/"
			: window.location.pathname.startsWith(href);

		const base = "flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition-colors";

		if (active) return `${base} bg-primary/10 text-primary`;
		return `${base} text-muted-foreground hover:bg-accent`;
	}
</script>

<svelte:head>
	<title>App</title>
</svelte:head>

<div class="flex min-h-screen">
	{#if sidebarOpen}
		<div
			class="fixed inset-0 z-40 bg-black/50 lg:hidden"
			role="presentation"
			onclick={() => sidebarOpen = false}
		></div>
	{/if}

	<aside
		class="fixed inset-y-0 left-0 z-50 w-60 -translate-x-full flex flex-col border-r bg-background transition-transform duration-200 lg:static lg:translate-x-0 lg:visible"
		class:translate-x-0={sidebarOpen}
		class:invisible={!sidebarOpen}
	>
		<div class="flex h-14 items-center border-b px-4 font-bold text-lg">
			App
		</div>

		<nav class="flex flex-col gap-1 p-2 flex-1 overflow-y-auto">
			{#each navItems as item}
				<a
					href={item.href}
					class={navClass(item.href)}
					onclick={() => sidebarOpen = false}
				>
					<span class="h-4 w-4">
						<svg
							xmlns="http://www.w3.org/2000/svg"
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
							class="h-4 w-4"
						>
							{#if item.icon === "LayoutDashboard"}
								<rect width="7" height="9" x="3" y="3" rx="1"></rect>
								<rect width="7" height="5" x="14" y="3" rx="1"></rect>
								<rect width="7" height="9" x="14" y="12" rx="1"></rect>
								<rect width="7" height="5" x="3" y="16" rx="1"></rect>
							{/if}
						</svg>
					</span>
					{item.label}
				</a>
			{/each}
		</nav>

		<div class="border-t p-2">
			<button
				onclick={toggleTheme}
				class="flex w-full items-center gap-3 rounded-md px-3 py-2 text-sm font-medium text-muted-foreground transition-colors hover:bg-accent"
				aria-label="Toggle theme"
			>
				<span class="h-4 w-4">
					{#if theme() === "light"}
						<svg
							xmlns="http://www.w3.org/2000/svg"
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
							class="h-4 w-4"
						>
							<circle cx="12" cy="12" r="4"></circle>
							<path d="M12 2v2"></path>
							<path d="M12 20v2"></path>
							<path d="m4.93 4.93 1.41 1.41"></path>
							<path d="m17.66 17.66 1.41 1.41"></path>
							<path d="M2 12h2"></path>
							<path d="M20 12h2"></path>
							<path d="m6.34 17.66-1.41 1.41"></path>
							<path d="m19.07 4.93-1.41 1.41"></path>
						</svg>
					{:else if theme() === "dark"}
						<svg
							xmlns="http://www.w3.org/2000/svg"
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
							class="h-4 w-4"
						>
							<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"></path>
						</svg>
					{:else}
						<svg
							xmlns="http://www.w3.org/2000/svg"
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="2"
							stroke-linecap="round"
							stroke-linejoin="round"
							class="h-4 w-4"
						>
							<rect width="20" height="14" x="2" y="3" rx="2"></rect>
							<line x1="8" x2="16" y1="21" y2="21"></line>
							<line x1="12" x2="12" y1="17" y2="21"></line>
						</svg>
					{/if}
				</span>
				{theme() === "light"
					? "Light"
					: theme() === "dark"
						? "Dark"
						: "System"}
			</button>
		</div>
	</aside>

	<main class="flex-1 overflow-auto p-4 lg:p-6">
		<button
			class="mb-4 flex items-center gap-2 rounded-md p-2 text-muted-foreground hover:bg-accent lg:hidden"
			onclick={() => sidebarOpen = true}
			aria-label="Open sidebar"
		>
			<svg
				xmlns="http://www.w3.org/2000/svg"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				stroke-width="2"
				stroke-linecap="round"
				stroke-linejoin="round"
				class="h-5 w-5"
			>
				<line x1="4" x2="20" y1="12" y2="12"></line>
				<line x1="4" x2="20" y1="6" y2="6"></line>
				<line x1="4" x2="20" y1="18" y2="18"></line>
			</svg>
			<span class="text-sm font-medium">Menu</span>
		</button>

		{@render children()}
	</main>
</div>

<Toaster />
