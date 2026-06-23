<script lang="ts">
	import * as Sidebar from '$lib/components/ui/sidebar/index';
	import AppSidebarNav from './app-sidebar-nav.svelte';
	import AppSidebarFooter from './app-sidebar-footer.svelte';
</script>

<Sidebar.Root>
	<Sidebar.Header>
		<span class="text-background text-md bg-foreground w-fit px-1 uppercase font-bold">jobd</span>
	</Sidebar.Header>

	<Sidebar.Content>
		<AppSidebarNav />
	</Sidebar.Content>

	<AppSidebarFooter />
</Sidebar.Root>
