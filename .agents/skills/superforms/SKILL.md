---
name: superforms
description: >-
  sveltekit-superforms + Zod forms in the SPA backoffice: the superForm(defaults(zod4(schema))) recipe,
  form hooks owning submit through TanStack Query mutations (mutateAsync), create/edit reset seam, rendering messages and backend
  validation errors, submit trigger placement, field markup, line-item tables, safe redirects. Use when writing a form,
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
- `applyServerErrors(form, error, { keyMap?, labels? })` lives in `@seduhan/web-kit` (`packages/web-kit/src/forms/apply-server-errors.ts`), wraps `toFieldErrors` from `@seduhan/web-core` (snake_case paths to camelCase, `knownKeys` from the form data), and returns messages whose field is not in the form as "Label: pesan"; they go into `message`, never dropped (`web-foundation.md` section 7.1). `labels` maps form keys to the field labels shown on screen.
- A business-rule error tied to one field (`EMAIL_TAKEN`, `CURRENT_PASSWORD_WRONG`) is placed under that field with `isErrorCode` and superforms `setError` before falling back to `message`.
- The submit button reads `$submitting` (true while `onUpdate` awaits the mutation), not `mutation.isPending`: one loading signal per button.
- Return the raw `superForm` object when there is nothing to add; narrow it once entity-specific methods exist.

## 2. Always Render `message`
Use-case failures the schema cannot catch (forbidden, not found, conflict) only surface through `message`. The component shows it (`Alert tone="danger" live` above the submit button, or a toast), reading it inside `untrack` in an effect so unrelated signals do not re-fire it. A form with no non-field failure mode is a documented exception, not an omission.

## 3. Create/Edit Seam
Drive `openCreate`/`openEdit` from an `$effect` on the dialog's `open` state (not the click handler) so reopening always reseeds. `isEditing` is a getter; wrap reads in `$derived` if needed reactively.

## 4. Submit Trigger
- Button inside `<form>`: `type="submit"`, plus `use:enhance` on the form. A cancel button inside the form needs `type="button"`.
- Button outside `<form>` (sticky footer, page toolbar): call `submit()` from the hook.
- Submit buttons use `isLoading={$submitting}` so disabled state and spinner share one signal (`interaction-states`).

## 5. Field Markup (`@seduhan/ui`)
Input components beyond phase 0 (`Label`, `HelperText`, `MoneyField`, `QuantityField`, `DatePicker`, `Textarea`, `Switch`, `RadioGroup`, `Alert`, `Collapsible`) are specified in `docs/architecture/ui-form-inputs.md` and built in UI-FORMS #107 to #111. If one is not in `@seduhan/ui` yet, stop and ask; never build a stand-in in the app.

```svelte
<FormField label="Nama Menu" for="menu-name" required hint="Maks. 60 karakter" error={$errors.name}>
  <TextField id="menu-name" name="name" bind:value={$form.name}
    invalid={Boolean($errors.name)} {...$constraints.name} />
</FormField>
```

- `FormField` is the default for every field: it renders the label (with the required mark), the hint, and the error (`role="alert"`), and wires `aria-describedby` to the control. Never hand-roll label, hint, or error markup in an app.
- `id` on the control, matching `for` on `FormField`; `name` always present.
- `Label` and `HelperText` are the escape hatch for what `FormField` cannot express: a checkbox group under one `fieldset` with `<Label as="legend">`, two inputs under one label (a min/max range), a label with a tooltip icon. Using them directly, the caller sets `aria-describedby` on the control (or the `fieldset`) with `joinIds(hintId, errorId)` and passes `invalid`; ids follow `<id>-hint`, `<id>-error` (`ui-form-inputs.md` section 4.2). `RadioGroup`, `DatePicker`, and `DateRangePicker` go inside `FormField` like any control; they label themselves through `aria-labelledby`.
- `invalid={Boolean($errors.x)}`, then spread `$constraints.x`.
- Enum fields: `Select` for short fixed lists, `Combobox` for searchable ones, with options typed against the domain union. Entity references (category, supplier, outlet) use a `Combobox` backed by the `/lookup` endpoint.
- Money: `MoneyField` bound to `number | null` (whole rupiah). Required schema: `z.number().int().nonnegative().nullable().refine((v) => v !== null, 'Wajib diisi')` (default `null`, so the field starts empty instead of `0`); optional schema: `z.number().int().nonnegative().nullable()`. Use `z.number().int().nonnegative()` (default `0`) only when `0` is an intentional initial value (e.g. bonus items per BR-CORE-PROCUREMENT-012). Omit `.nonnegative()` and set `allowNegative` when the PRD allows minus. Never a `TextField` with `Number(...)`.
- Quantity: `QuantityField` bound to a decimal string (`''` when empty), `unit` for the UoM code, `maxFractionDigits` from the UoM when it has fewer than 4. Schema `positiveDecimalStringSchema` (or `decimalStringSchema` when 0 or minus is allowed) from `@seduhan/web-core`; never `parseFloat` or `Number` on a quantity.
- Date only: `DatePicker` bound to an `IsoDate` string, schema `isoDateSchema` (required) or `optionalIsoDateSchema` (`''` when empty; the mapper sends `null`). Limits (`min`, `max`, end after start) are `refine` rules in the schema, compared as strings; the picker's `min`/`max` only disable calendar days. Range filters use `DateRangePicker` with `bind:start` and `bind:end`.
- Long text: `Textarea` with `maxlength` from the spec and `showCount`. On/off entity attribute: `Switch`; 2 to 5 exclusive options shown together: `RadioGroup`; more: `Select`.
- Optional sections: `Collapsible`. Required fields never sit in a closed section; when a submit fails with an error inside a section, the form hook opens it. Forms are never split across `Tabs`.
- Field groups use `gap-loose` between fields.

## 6. After Submit Navigation
Update the store first, then navigate. Never pass `?redirectTo=` straight to `goto()`: accept only same-origin relative paths (`startsWith('/') && !startsWith('//')`), wrapped with `resolve()` from `$app/paths`.

## 7. Line-Item Tables
Editable document lines (PO, goods receipt, SO, stock count) are a recipe, not a `@seduhan/ui` component, until a second feature uses it (`ui-form-inputs.md` section 8 is the contract).

```ts
// domain/purchase-order.schema.ts
const lineSchema = z.object({
  key: z.string(),                                   // client-only, crypto.randomUUID(); the mapper drops it
  itemId: z.string().min(1, 'Wajib diisi'),
  uomId: z.string().min(1, 'Wajib diisi'),
  quantity: positiveDecimalStringSchema,
  unitPrice: z.number().int().nonnegative().nullable().refine((v) => v !== null, 'Wajib diisi')
});
export const purchaseOrderSchema = z.object({
  supplierId: z.string().min(1, 'Wajib diisi'),
  orderDate: isoDateSchema,
  items: z.array(lineSchema).min(1, 'Minimal satu baris')
});
// form hook: superForm(defaults(zod4(purchaseOrderSchema)), { SPA: true, dataType: 'json', ... })
```

```svelte
<!-- PurchaseOrderLines.svelte -->
<!-- array-level errors (e.g. "Minimal satu baris") live under _errors -->
<HelperText id="po-items-error" tone="danger" messages={$errors.items?._errors} />
<Table>
  <!-- header: No, Barang, Satuan, Jumlah, Harga, Nilai, (aksi) -->
  <TableBody>
    {#each $form.items as line, index (line.key)}
      <PurchaseOrderLineRow bind:line={$form.items[index]} {index} errors={$errors.items?.[index]}
        disabled={$submitting} canRemove={$form.items.length > 1} onRemove={() => removeLine(index)} />
    {/each}
  </TableBody>
  <!-- tfoot: const total = sumLineAmounts($form.items.map((l) => l.unitPrice !== null ? lineAmount(l.quantity, l.unitPrice) : null)); Total = total !== null ? formatIdr(total) : '-' -->
</Table>
<Button variant="secondary" onclick={addLine} disabled={$submitting}>Tambah baris</Button>
```

- `dataType: 'json'` is required for nested arrays. Field errors: `$errors.items?.[i]?.quantity`; array errors: `$errors.items?._errors`.
- `Table` primitives, not `DataTable`. No `FormField` in cells: each control gets `aria-label="<Kolom> baris <n>"`, id `line-<key>-<field>`, `invalid`, and `aria-describedby` to a `HelperText tone="danger" live={false}` with id `line-<key>-<field>-error` under it (no `role="alert"` per cell; keep a single live summary `HelperText` above the table).
- One `<Feature>LineRow.svelte` per row owns its `Combobox` search state and lookup query. Picking a reference refills that row's UoM and default price; in an edit form, seed each row's `Combobox` `items` with its selected reference.
- `addLine` pushes `{ key: crypto.randomUUID(), itemId: '', uomId: '', quantity: '', unitPrice: null }`, then `await tick()` and focuses the new row's first control. Removing focuses the next row's first control, or "Tambah baris" after the last row. Remove is disabled on the only row; no confirm dialog (nothing is saved yet).
- Plain Tab order, no arrow-key grid navigation.
- Row value and total come from `lineAmount` and `sumLineAmounts` (`@seduhan/web-core`, half up per BR-CORE-PROCUREMENT-012) and are display only; the server recalculates.
- Server errors `items.0.unit_price` reach `$errors.items[0].unitPrice` through `applyServerErrors`. Paths are index based, so rows are disabled while `$submitting`.

## Checklist
- [ ] `SPA: true`; `defaults` and `validators` use the same schema
- [ ] Schema in `domain/<feature>.schema.ts`, pinned with `satisfies`
- [ ] `onUpdate` calls `mutateAsync` from `use-<feature>-mutations` (no direct use-case call, no `invalidateQueries` in the form hook)
- [ ] `onUpdate` sets `message` on success and every failure; backend validation details mapped to fields
- [ ] Component renders `message`
- [ ] Create/edit reset via `form.reset({ data })` from an effect on `open`
- [ ] Submit trigger matches button placement; `isLoading={$submitting}`
- [ ] Every field is wrapped in `FormField` (or, for groups, `Label`/`HelperText` with `aria-describedby` set) and has `id`, `name`, `bind:value`, `invalid`, constraints
- [ ] Money via `MoneyField` (`number | null`), quantity via `QuantityField` (decimal string), date-only via `DatePicker` (`IsoDate`); no float, no `Date` for date-only values
- [ ] Line-item forms: `dataType: 'json'`, rows keyed by `key`, per-cell `aria-label` and error, rows disabled while submitting
