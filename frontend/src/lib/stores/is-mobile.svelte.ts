const DEFAULT_MOBILE_BREAKPOINT = 768;

export class IsMobile {
	current = $state(false);

	constructor(breakpoint: number = DEFAULT_MOBILE_BREAKPOINT) {
		$effect(() => {
			const mql = window.matchMedia(`(max-width: ${breakpoint - 1}px)`);
			
			const onChange = (e: MediaQueryListEvent) => {
				this.current = e.matches;
			};
			
			mql.addEventListener('change', onChange);
			this.current = mql.matches;
			
			return () => mql.removeEventListener('change', onChange);
		});
	}
}
