---
name: superforms
description: >-
  sveltekit-superforms + Zod forms in the SPA backoffice: the superForm(defaults(zod4(schema))) recipe,
  form hooks owning submit through TanStack Query mutations (mutateAsync), create/edit reset seam, rendering messages and backend
  validation errors, submit trigger placement, field markup, safe redirects. Use when writing a form,
  a use-<name>-form.svelte.ts hook, or a domain form schema.
---

# Superforms + Zod (SPA)

Rules: `svelte-type-safety.md` (schemas), `svelte-architecture.md` (SPA). There is no server: superforms runs fully client-side with `SPA: true`.

Division of work: superforms owns validation and form state (`$form`, `$errors`, `$submitting`, `message`); the write itself goes through the feature's TanStack Query mutation (`use-<feature>-mutations.svelte.ts`, `feature-architecture` skill step 10), which also owns cache invalidation.

## 1. Hook Recipe
`presentation/hooks/use-<name>-form.svelte.ts`; never build the form inside the component.

```ts
export function useMenuItemForm(options: { onSuccess: () => void }) {
  const mutations = useMenuItemMutations();
  let editingId = $state<string | null>(null);

  const form = superForm(defaults(zod4(menuItemSchema)), {
    SPA: true,
    validators: zod4(menuItemSchema),
    resetForm: false,
    async onUpdate({ form: validated }) {
      if (!validated.valid) return;
      try {
        if (editingId) await mutations.update.mutateAsync({ id: editingId, input: validated.data });
        else await mutations.create.mutateAsync(validated.data);
      } catch (error) {
        const appError = error instanceof AppError ? error : mapApiError(error);
        if (isErrorCode(appError, 'MENU_NAME_TAKEN')) {
          setError(validated, 'name', appError.message); // business rule tied to one field
          return;
        }
        const unmatched = applyServerErrors(validated, appError, { labels: menuItemFieldLabels });
        validated.message = [appError.message, ...unmatched].join('; ');
        return;
      }
      validated.message = 'Berhasil disimpan';
      options.onSuccess();
    }
  });

  function openCreate(): void {
    editingId = null;
    form.reset({ data: { name: '', categoryId: '', basePrice: 0, isActive: true } });
  }

  function openEdit(item: MenuItem): void {
    editingId = item.id;
    form.reset({ data: { name: item.name, categoryId: item.categoryId, basePrice: item.basePrice, isActive: item.isActive } });
  }

  return {
    form: form.form, errors: form.errors, constraints: form.constraints,
    enhance: form.enhance, message: form.message, submitting: form.submitting, submit: form.submit,
    get isEditing() { return editingId !== null; },
    openCreate, openEdit
  };
}
```

- `SPA: true` always; without it the form silently does nothing.
- `defaults(zod4(schema))` **and** `validators: zod4(schema)`, same schema.
- `resetForm: false`; the caller decides what happens after success.
- `onUpdate` is the single place for the submit branch and the form's side effects (message, close, navigate). It calls `mutateAsync`, never a use-case, and never invalidates queries itself: that is the mutation's `onSuccess`.
- `applyServerErrors(form, error, { keyMap?, labels? })` lives in the app (`src/lib/shared/forms/apply-server-errors.ts`), wraps `toFieldErrors` from `@seduhan/web-core` (snake_case paths to camelCase, `knownKeys` from the form data), and returns messages whose field is not in the form as "Label: pesan"; they go into `message`, never dropped (`web-foundation.md` section 7.1). `labels` maps form keys to the field labels shown on screen.
- A business-rule error tied to one field (`EMAIL_TAKEN`, `CURRENT_PASSWORD_WRONG`) is placed under that field with `isErrorCode` and superforms `setError` before falling back to `message`.
- The submit button reads `$submitting` (true while `onUpdate` awaits the mutation), not `mutation.isPending`: one loading signal per button.
- Return the raw `superForm` object when there is nothing to add; narrow it once entity-specific methods exist.

## 2. Always Render `message`
Use-case failures the schema cannot catch (forbidden, not found, conflict) only surface through `message`. The component shows it (toast or inline alert), reading it inside `untrack` in an effect so unrelated signals do not re-fire it. A form with no non-field failure mode is a documented exception, not an omission.

## 3. Create/Edit Seam
Drive `openCreate`/`openEdit` from an `$effect` on the dialog's `open` state (not the click handler) so reopening always reseeds. `isEditing` is a getter; wrap reads in `$derived` if needed reactively.

## 4. Submit Trigger
- Button inside `<form>`: `type="submit"`, plus `use:enhance` on the form. A cancel button inside the form needs `type="button"`.
- Button outside `<form>` (sticky footer, page toolbar): call `submit()` from the hook.
- Submit buttons use `isLoading={$submitting}` so disabled state and spinner share one signal (`interaction-states`).

## 5. Field Markup (`@seduhan/ui`)

```svelte
<FormField label="Nama Menu" for="menu-name" required hint="Maks. 60 karakter" error={$errors.name}>
  <TextField id="menu-name" name="name" bind:value={$form.name}
    invalid={Boolean($errors.name)} {...$constraints.name} />
</FormField>
```

- `FormField` is the default for every field: it renders the label (with the required mark), the hint, and the error (`role="alert"`), and wires `aria-describedby` to the control. Never hand-roll label, hint, or error markup in an app.
- `id` on the control, matching `for` on `FormField`; `name` always present.
- `Label` and `HelperText` (UI-FORMS #107) are the escape hatch for what `FormField` cannot express: a checkbox or radio group under one `fieldset`/`legend`, two inputs under one label (a min/max range), a label with a tooltip icon. Using them directly, the caller sets `aria-describedby` on the control to the `HelperText` id. Their contract is `docs/architecture/ui-form-inputs.md` (#106); until #107 merges, use `FormField` only.
- `invalid={Boolean($errors.x)}`, then spread `$constraints.x`.
- Enum fields: `Select` for short fixed lists, `Combobox` for searchable ones, with options typed against the domain union. Entity references (category, supplier, outlet) use a `Combobox` backed by the `/lookup` endpoint.
- Money inputs bind to integer minor units through a currency input component; never a float text field.
- Field groups use `gap-loose` between fields.

## 6. After Submit Navigation
Update the store first, then navigate. Never pass `?redirectTo=` straight to `goto()`: accept only same-origin relative paths (`startsWith('/') && !startsWith('//')`), wrapped with `resolve()` from `$app/paths`.

## Checklist
- [ ] `SPA: true`; `defaults` and `validators` use the same schema
- [ ] Schema in `domain/<feature>.schema.ts`, pinned with `satisfies`
- [ ] `onUpdate` calls `mutateAsync` from `use-<feature>-mutations` (no direct use-case call, no `invalidateQueries` in the form hook)
- [ ] `onUpdate` sets `message` on success and every failure; backend validation details mapped to fields
- [ ] Component renders `message`
- [ ] Create/edit reset via `form.reset({ data })` from an effect on `open`
- [ ] Submit trigger matches button placement; `isLoading={$submitting}`
- [ ] Every field is wrapped in `FormField` (or, for groups, `Label`/`HelperText` with `aria-describedby` set) and has `id`, `name`, `bind:value`, `invalid`, constraints
