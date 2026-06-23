import { getContext, setContext } from 'svelte';
import { browser } from '$app/environment';

const SETTINGS_KEY = Symbol('settings-store');

export class SettingsStore {
	use24h = $state(true);

	constructor(initialUse24h: boolean) {
		this.use24h = initialUse24h;
	}

	toggle24h() {
		this.use24h = !this.use24h;
		if (browser) {
			document.cookie = `use24h=${this.use24h}; path=/; max-age=31536000`; // 1 year
		}
	}
}

export function setSettingsStore(store: SettingsStore) {
	setContext(SETTINGS_KEY, store);
}

export function getSettingsStore(): SettingsStore {
	return getContext<SettingsStore>(SETTINGS_KEY);
}
