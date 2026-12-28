# Log — amgo-identity-readme

- 2026-12-28 start: path=System item=
- polish: removed stale import/comparison docs and legacy branded identifiers from active source/config/assets; searched for debug markers (only pre-existing test fixtures and one existing TODO remain); refreshed the architecture overview and README installer commands; no extra abstractions added. Full Go tests, Web typecheck, and build passed.
- review rework: restored read-only static-asset lookup for the prior installation directory and added a regression test so updating an existing install does not lose its Web UI.
- runtime-verify: PASS — local CLI process smoke (`go run ./cli/cmd --version` → `amgo version: dev`, evidence `5ac72f5df834`); full Go suite and Web typecheck/build/storage migration pass on tree `afd99b7b6269`; no separate VM/runtime environment is defined for this repository.
- polish: checked for temporary/debug code, comments, duplicate logic, avoidable IO/loops, and unnecessary abstractions; removed a duplicate README-check shell script in favor of the Web npm check; migration helpers remain centralized; no source behavior changed in polish. README check and Go/Web verification rerun required on final tree.
- review rework: removed design-reference mentions from `THIRD_PARTY_NOTICES.md` while retaining source/license attribution; replaced new hard-coded Android release credentials with optional environment/Gradle properties. README now documents signing inputs.
- runtime-verify: PASS — local CLI smoke printed `amgo version: dev`; Android Gradle `:app:signingReport` passed with signing omitted (`release Config: null`) and with non-secret dummy signing values (`Config: release`). Temporary empty generated Cordova-module stubs used to reach Gradle configuration were removed. Full APK compilation remains unverified because Android SDK is not installed in this environment.
- polish: checked temporary/debug code, comments, duplicated logic, IO/loop cost, and unnecessary abstractions; `git diff --check`, Go tests, Web typecheck/build, storage migration, and Gradle signing configuration checks pass. No temporary generated files remain.
- 2026-12-28 review 0f65182e: PASS (1 findings)
- 2026-12-28 shipped (evidence dc9adf577fbb, review 0f65182e-7f5f-40ec-855b-9a44b546eebb)
