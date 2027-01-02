---
description: Strict TypeScript. No any, explicit types, hand-written response schemas through parseApiResponse, satisfies-pinned form schemas, date and decimal string handling.
trigger: glob
globs: "apps/cafe/**,apps/warehouse/**,packages/web-core/**,packages/web-kit/**,packages/domain/**,packages/ui/**"
paths:
  - "apps/cafe/**"
  - "apps/warehouse/**"
  - "packages/web-core/**"
  - "packages/web-kit/**"
  - "packages/domain/**"
  - "packages/ui/**"
---

# Type Safety

## 1. No `any`
- `any` is forbidden (`@typescript-eslint/no-explicit-any: error`). Use `unknown` plus narrowing or Zod.
- `tsconfig` is `strict`.

## 2. Explicit Types
- Function parameters, return types, and complex variables have explicit types.
- Domain entities live in `domain/<feature>.entity.ts`. Wire DTO types and response Zod schemas live in `infrastructure/<feature>.dto.ts` (verified against `api-spec/`).
- Use SvelteKit's generated `./$types` for load functions.

## 3. Runtime Validation
TypeScript types vanish at runtime. Data crossing a boundary is validated.
- **API responses:** `parseApiResponse(schema, response.data)` (or `parseApiResponseWithMeta` for lists) with the hand-written Zod schema in `infrastructure/<feature>.dto.ts` (verified against `api-spec/` via `pnpm turbo run contract`). A type annotation on an HTTP response is a claim, not a check.
- **Forms:** Zod schema in `domain/<feature>.schema.ts`, pinned with `satisfies`, never with a `: z.ZodType<T>` annotation (the annotation widens the type and superForm loses `$form.<field>` inference).

```ts
export const menuItemSchema = z.object({
  name: z.string().min(1, 'Nama menu wajib diisi'),
  basePrice: z.number().int().nonnegative('Harga tidak boleh negatif')
}) satisfies z.ZodType<MenuItemInput>;
```

- Zod v4: top-level formats (`z.email()`, `z.uuid()`), not the v3 chain (`z.string().email()`).
- Form messages are in Indonesian, matching the UI.

## 4. Boundary Types
- **Dates** arrive as strings. The DTO schema or the mapper must reject unparseable values (`dateStringSchema`), so a bad value fails at the boundary instead of becoming `Invalid Date` later.
- **Money** is an integer number of minor units. Never divide or multiply as floats; format with a shared IDR formatter at display time.
- **Quantities** are decimal strings. Keep them as strings or a decimal type through the mapper; never `parseFloat` for arithmetic.
- **IDs** are UUID strings.

## 5. Zod v4 Generics
`z.object({ data: someTypeParameter })` loses properties through a type parameter. Keep the envelope non-generic with `data: z.unknown()` and validate the payload in a second `safeParse`, as `parseApiResponse` does.
