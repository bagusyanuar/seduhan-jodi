<script lang="ts">
	import { getFormFieldContext } from './form-field.context';

	const field = getFormFieldContext();
</script>

<div data-testid="context-probe" data-label-id={field?.labelId}></div>
