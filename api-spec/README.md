# API spec

OpenAPI 3.0 contract between the Go APIs and the web and Flutter apps (rule `.agents/rules/api-contract.md`).

- `common.yaml`: shared components (envelope, errors, pagination, security schemes). Module specs reference it with `../common.yaml#/components/...`.
- `modules/<module>.yaml` for a small module, or `modules/<module>/<feature>.yaml` for a module with several features (each file a standalone OpenAPI document; shared schemas in `<module>/shared.yaml`). Base path `/api/v1`. `org` is split: `modules/org/auth.yaml`, `users.yaml`, `roles.yaml`, `company.yaml`, `shared.yaml`.

**Codegen is not set up yet.** Until the web tooling epic adds `pnpm turbo run generate`, Go handlers use hand-written DTOs that must match these files exactly, and reviews compare them (epic #64 decision). Change the spec first, then the code.

Check that the files parse:

```bash
python3 -c 'import yaml,sys;[yaml.safe_load(open(f)) for f in sys.argv[1:]]' api-spec/common.yaml api-spec/modules/*/*.yaml
```
