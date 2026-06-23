<script lang="ts">
	import { superForm, type SuperValidated } from 'sveltekit-superforms';
	import { zodClient } from 'sveltekit-superforms/adapters';
	import { z } from 'zod/v3';
	import { scheduleConfigSchema } from '../../../routes/(app)/settings/schema';
	import ScheduleFields from '$lib/components/forms/schedule-fields.svelte';
	import Section from './section.svelte';
	import { toast } from 'svelte-sonner';
	import { untrack } from 'svelte';

	type ScheduleSchema = z.infer<typeof scheduleConfigSchema>;
	interface Props {
		data: SuperValidated<{ schedule: ScheduleSchema }, { type: 'success' | 'error'; text: string }>;
	}
	let { data }: Props = $props();

	const sf = superForm(
		untrack(() => data),
		{
			validators: zodClient(z.object({ schedule: scheduleConfigSchema })),
			dataType: 'json',
			resetForm: false,
			onUpdated({ form }) {
				if (form.message) {
					if (form.message.type === 'success') {
						toast.success(form.message.text, {
							description: 'Will take effect on next scan',
							action: {
								label: 'Apply now',
								onClick: async () => {
									const r = await fetch('/api/v1/schedule/reset', { method: 'POST' });
									if (!r.ok) toast.error('Scheduler is not running');
								}
							}
						});
					} else if (form.message.type === 'error') {
						toast.error(form.message.text);
					}
				}
			}
		}
	);

	const { form, errors, enhance, submitting, tainted } = sf;

	const isTainted = (t: Record<string, unknown> | undefined) =>
		t !== undefined && Object.keys(t).length > 0;
</script>

<form method="POST" action="?/saveSchedule" use:enhance autocomplete="off">
	<Section
		title="Schedule"
		description="Configure when jobd automatically scans for jobs."
		tainted={isTainted($tainted)}
		submitting={$submitting}
		onreset={() => sf.reset()}
	>
		<ScheduleFields {form} {errors} />
	</Section>
</form>
