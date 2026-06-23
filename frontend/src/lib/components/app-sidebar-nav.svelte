<script lang="ts">
	import History from '@lucide/svelte/icons/history';
	import SettingsIcon from '@lucide/svelte/icons/settings';
	import * as Sidebar from '$lib/components/ui/sidebar/index';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import BriefcaseBusiness from '@lucide/svelte/icons/briefcase-business';
	import Logs from '@lucide/svelte/icons/logs';
	import FileCode2 from '@lucide/svelte/icons/file-code-2';
	import { slide } from 'svelte/transition';

	const items = [
		{ title: 'Feed', url: '/', icon: Logs, subItems: undefined },
		{
			title: 'Jobs',
			url: '/jobs',
			icon: BriefcaseBusiness,
			subItems: [
				{ title: 'New', url: '/jobs?status=new' },
				{ title: 'Good & New', url: '/jobs?status=new&score_min=7' },
				{ title: 'To Apply', url: '/jobs?status=to_apply' }
			]
		},
		{ title: 'Scans', url: '/scans', icon: History, subItems: undefined },
		{
			title: 'Scripts',
			url: '/scripts',
			icon: FileCode2,
			subItems: [{ title: 'New', url: '/scripts/new' }]
		},
		{
			title: 'Settings',
			url: '/settings',
			icon: SettingsIcon,
			subItems: [
				{ title: 'AI', url: '/settings#ai' },
				{ title: 'Scraping', url: '/settings#scraping' },
				{ title: 'Schedule', url: '/settings#schedule' }
			]
		}
	] as const;

	function isActive(url: string) {
		const current = page.url.pathname;
		return url === '/' ? current === '/' : current.startsWith(url);
	}
</script>

<Sidebar.Group>
	<Sidebar.GroupContent>
		<Sidebar.Menu>
			{#each items as item (item.title)}
				<Sidebar.MenuItem>
					<Sidebar.MenuButton isActive={isActive(item.url)}>
						{#snippet child({ props })}
							<a href={resolve(item.url)} {...props} data-sveltekit-preload-data="tap">
								<item.icon />
								<span>{item.title}</span>
							</a>
						{/snippet}
					</Sidebar.MenuButton>
					{#if item.subItems && isActive(item.url)}
						<div transition:slide>
							<Sidebar.MenuSub>
								{#each item.subItems as subItem (subItem.title)}
									<Sidebar.MenuSubItem>
										<Sidebar.MenuSubButton
											isActive={page.url.pathname + page.url.search + page.url.hash === subItem.url}
										>
											{#snippet child({ props })}
												<a href={resolve(subItem.url)} {...props} data-sveltekit-preload-data="tap">
													<span>{subItem.title}</span>
												</a>
											{/snippet}
										</Sidebar.MenuSubButton>
									</Sidebar.MenuSubItem>
								{/each}
							</Sidebar.MenuSub>
						</div>
					{/if}
				</Sidebar.MenuItem>
			{/each}
		</Sidebar.Menu>
	</Sidebar.GroupContent>
</Sidebar.Group>
