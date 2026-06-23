<script lang="ts">
	import { getContext } from 'svelte';
	import type { SuperForm } from 'sveltekit-superforms';
	import type { SetupData } from '../../../routes/onboarding/schema';
	import StepHeader from './step-header.svelte';
	import ScheduleFields from '$lib/components/forms/schedule-fields.svelte';

	const sf = getContext<SuperForm<SetupData>>('onboarding_sf');
	const { form, errors } = sf;
</script>

<StepHeader title="Schedule" description="Set how often job scraping runs." />

<div class="flex flex-col gap-4 px-6 pb-6">
	<ScheduleFields {form} {errors} />
</div>
