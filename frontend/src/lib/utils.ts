import { clsx, type ClassValue } from 'clsx';
import { SvelteDate } from 'svelte/reactivity';
import { twMerge } from 'tailwind-merge';

export function cn(...inputs: ClassValue[]) {
	return twMerge(clsx(inputs));
}

// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type WithoutChild<T> = T extends { child?: any } ? Omit<T, 'child'> : T;
// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type WithoutChildren<T> = T extends { children?: any } ? Omit<T, 'children'> : T;
export type WithoutChildrenOrChild<T> = WithoutChildren<WithoutChild<T>>;
export type WithElementRef<T, U extends HTMLElement = HTMLElement> = T & { ref?: U | null };

export function formatDateTime(iso: string, use24h: boolean = true): string {
	return new Date(iso).toLocaleString([], {
		year: 'numeric',
		month: 'short',
		day: 'numeric',
		hour: '2-digit',
		minute: '2-digit',
		hour12: !use24h
	});
}

export function formatDateShort(iso: string): string {
	return new Date(iso).toLocaleDateString([], {
		year: 'numeric',
		month: 'short',
		day: 'numeric'
	});
}

export function formatRelative(iso: string): string {
	const diff = Date.now() - new Date(iso).getTime();
	const minutes = Math.floor(diff / 60_000);
	if (minutes < 1) return 'just now';
	if (minutes < 60) return `${minutes}m ago`;
	const hours = Math.floor(minutes / 60);
	if (hours < 24) return `${hours}h ago`;
	const days = Math.floor(hours / 24);
	return `${days}d ago`;
}

export function formatNextScan(date: Date, use24h: boolean) {
	const time = date.toLocaleTimeString([], {
		hour: '2-digit',
		minute: '2-digit',
		hour12: !use24h
	});
	const now = new Date();
	const tomorrow = new SvelteDate(now);
	tomorrow.setDate(now.getDate() + 1);
	if (date.toDateString() === now.toDateString()) return time;
	const prefix =
		date.toDateString() === tomorrow.toDateString()
			? 'Tomorrow'
			: date.toLocaleDateString([], { weekday: 'short', month: 'short', day: 'numeric' });
	return `${prefix} at ${time}`;
}
