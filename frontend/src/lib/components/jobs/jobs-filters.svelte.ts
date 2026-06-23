import { page } from '$app/state';
import { goto } from '$app/navigation';
import { SvelteURLSearchParams } from 'svelte/reactivity';

const STORAGE_KEY = 'jobs-filters';
const FILTER_KEYS = [
	'title',
	'company',
	'status',
	'score_min',
	'score_max',
	'sort',
	'order'
] as const;

export class JobsFilters {
	titleInput = $state('');
	companyInput = $state('');
	statusValue = $state('');
	scoreRange = $state<[number, number]>([0, 10]);
	filtersOpen = $state(false);

	sortField = $derived(page.url.searchParams.get('sort') ?? '');
	sortOrder = $derived((page.url.searchParams.get('order') ?? '') as 'asc' | 'desc' | '');
	activeFilterCount = $derived(
		[
			this.companyInput,
			this.statusValue,
			this.scoreRange[0] !== 0 || this.scoreRange[1] !== 10 ? 'score' : ''
		].filter(Boolean).length
	);
	sortSelectValue = $derived(
		this.sortField && this.sortOrder ? `${this.sortField}:${this.sortOrder}` : 'default'
	);

	private titleTimer: ReturnType<typeof setTimeout> | undefined;
	private companyTimer: ReturnType<typeof setTimeout> | undefined;
	private scoreTimer: ReturnType<typeof setTimeout> | undefined;
	private didRestore = false;

	constructor() {
		$effect(() => {
			if (this.didRestore) return;
			this.didRestore = true;
			const hasAnyParam = FILTER_KEYS.some((k) => page.url.searchParams.has(k));
			if (!hasAnyParam) {
				try {
					const stored = localStorage.getItem(STORAGE_KEY);
					if (stored) {
						const saved = JSON.parse(stored) as Record<string, string>;
						const toRestore: Record<string, string> = {};
						if (saved.sort) toRestore.sort = saved.sort;
						if (saved.order) toRestore.order = saved.order;
						if (Object.keys(toRestore).length > 0) this.updateParams(toRestore);
					}
				} catch {
					/* empty */
				}
			}
		});

		$effect(() => {
			if (!this.titleTimer) this.titleInput = page.url.searchParams.get('title') ?? '';
			if (!this.companyTimer) this.companyInput = page.url.searchParams.get('company') ?? '';
			this.statusValue = page.url.searchParams.get('status') ?? '';
			if (!this.scoreTimer) {
				const min = Number(page.url.searchParams.get('score_min') ?? 0);
				const max = Number(page.url.searchParams.get('score_max') ?? 10);
				this.scoreRange = [min, max];
			}
		});

		$effect(() => () => {
			clearTimeout(this.titleTimer);
			clearTimeout(this.companyTimer);
			clearTimeout(this.scoreTimer);
		});
	}

	private saveToStorage(params: URLSearchParams) {
		const saved: Record<string, string> = {};
		const sort = params.get('sort');
		const order = params.get('order');
		if (sort) saved['sort'] = sort;
		if (order) saved['order'] = order;
		localStorage.setItem(STORAGE_KEY, JSON.stringify(saved));
	}

	updateParams(updates: Record<string, string>) {
		const params = new SvelteURLSearchParams(page.url.search);
		for (const [k, v] of Object.entries(updates)) {
			if (v) params.set(k, v);
			else params.delete(k);
		}
		this.saveToStorage(params);
		// Query-param-only update on the same route; resolve() from $app/paths is for cross-route links.
		// eslint-disable-next-line svelte/no-navigation-without-resolve
		goto(`?${params}`, { keepFocus: true, replaceState: true });
	}

	handleTitleInput = (e: Event) => {
		this.titleInput = (e.target as HTMLInputElement).value;
		clearTimeout(this.titleTimer);
		this.titleTimer = setTimeout(() => {
			this.titleTimer = undefined;
			this.updateParams({ title: this.titleInput });
		}, 300);
	};

	handleCompanyInput = (e: Event) => {
		this.companyInput = (e.target as HTMLInputElement).value;
		clearTimeout(this.companyTimer);
		this.companyTimer = setTimeout(() => {
			this.companyTimer = undefined;
			this.updateParams({ company: this.companyInput });
		}, 300);
	};

	handleStatusChange = (value: string) => {
		this.statusValue = value;
		this.updateParams({ status: value });
	};

	handleScoreRangeChange = (value: number[]) => {
		this.scoreRange = [value[0], value[1]];
		clearTimeout(this.scoreTimer);
		this.scoreTimer = setTimeout(() => {
			this.scoreTimer = undefined;
			const [min, max] = this.scoreRange;
			this.updateParams({
				score_min: min === 0 ? '' : String(min),
				score_max: max === 10 ? '' : String(max)
			});
		}, 300);
	};

	handleSortChange = (value: string) => {
		if (value === 'default') {
			this.updateParams({ sort: '', order: '' });
		} else {
			const [field, order] = value.split(':');
			this.updateParams({ sort: field, order });
		}
	};

	handleSort = (field: string, order: string) => {
		this.updateParams({ sort: field, order });
	};

	clearFilters = () => {
		clearTimeout(this.titleTimer);
		clearTimeout(this.companyTimer);
		clearTimeout(this.scoreTimer);
		this.titleTimer = undefined;
		this.companyTimer = undefined;
		this.scoreTimer = undefined;
		this.titleInput = '';
		this.companyInput = '';
		this.statusValue = '';
		this.scoreRange = [0, 10];
		this.updateParams({ title: '', company: '', status: '', score_min: '', score_max: '' });
	};
}
