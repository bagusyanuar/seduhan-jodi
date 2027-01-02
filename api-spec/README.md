# API spec

OpenAPI 3.0 contract between the Go APIs and the web and Flutter apps (rule `.agents/rules/api-contract.md`).

- `common.yaml`: shared components (envelope, errors, pagination, security schemes). Module specs reference it with `../common.yaml#/components/...`.
- `modules/<module>.yaml` for a small module, or `modules/<module>/<feature>.yaml` for a module with several features (each file a standalone OpenAPI document; shared schemas in `<module>/shared.yaml`). Base path `/api/v1`. `org` is split: `modules/org/auth.yaml`, `users.yaml`, `roles.yaml`, `company.yaml`, `shared.yaml`.

Change the spec first, then the code. Web DTOs/Zod schemas (`infrastructure/<feature>.dto.ts`) are hand-written and checked against these files in CI (`pnpm turbo run contract`), while Go handler DTOs are hand-written and checked manually against the spec during PR review (ADR-0015). Dart continues to use OpenAPI codegen (ADR-0007).

Lint the spec against team rules (`redocly.yaml`): `pnpm spec:lint`.

Check that the files parse:

```bash
python3 -c 'import yaml,sys;[yaml.safe_load(open(f)) for f in sys.argv[1:]]' api-spec/common.yaml api-spec/modules/*/*.yaml
```
