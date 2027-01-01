# Changelog

## [v4.4.5](https://github.com/masutaka/github-nippou/compare/v4.4.4...v4.4.5) - 2027-01-01

### Fix bug :bug:
- fix: use date-local timezone for event date filters by @OpenDeernet in https://github.com/masutaka/github-nippou/pull/426
### Maintenance :technologist:
- chore: Replace golint with golangci-lint as golint is archived by @masutaka in https://github.com/masutaka/github-nippou/pull/422
- chore: Limit the homebrew-tap token to the cask file to reduce the impact of a leak by @masutaka in https://github.com/masutaka/github-nippou/pull/423
- chore: Use the shared Renovate preset to avoid repeating the same settings in each repository by @masutaka in https://github.com/masutaka/github-nippou/pull/424
- chore: Stagger Renovate schedules across repositories to avoid getting all PRs on the same day by @masutaka in https://github.com/masutaka/github-nippou/pull/425
### Documentation :memo:
- docs: Remove Go Report Card badge as the service was sunset by @masutaka in https://github.com/masutaka/github-nippou/pull/420

## [v4.4.4](https://github.com/masutaka/github-nippou/compare/v4.4.3...v4.4.4) - 2026-12-27

### Fix bug :bug:
- fix: Fetch all event pages to avoid missing unsorted events by @masutaka in https://github.com/masutaka/github-nippou/pull/419
### Maintenance :technologist:
- chore: Run dependency updates only on the 16th to reduce PR handling and review costs by @masutaka in https://github.com/masutaka/github-nippou/pull/408
- chore: Verify Go and GoReleaser by hash to avoid running tampered binaries by @masutaka in https://github.com/masutaka/github-nippou/pull/412
- chore: Pin statik and golint in go.mod to avoid running unverified versions by @masutaka in https://github.com/masutaka/github-nippou/pull/413
- chore: Re-review dependency PRs automatically when their version changes by @masutaka in https://github.com/masutaka/github-nippou/pull/417
- chore(deps): update dependency go to v1.27.5 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/414
- chore(deps): update dependency jdx/mise to v2026.12.7 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/415
- chore(deps): update jdx/mise-action action to v5.6.0 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/416
### Documentation :memo:
- docs: Remove DeepWiki badge that neither renders nor auto-refreshes the wiki by @masutaka in https://github.com/masutaka/github-nippou/pull/411

## [v4.4.3](https://github.com/masutaka/github-nippou/compare/v4.4.2...v4.4.3) - 2026-12-04

### Maintenance :technologist:
- chore(deps): update actions/create-github-app-token action to v3.4.0 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/405
- chore(deps): update go toolchain directive to v1.27.4 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/404
- chore(deps): update actions/setup-go action to v7.1.0 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/406

## [v4.4.2](https://github.com/masutaka/github-nippou/compare/v4.4.1...v4.4.2) - 2026-11-17

### Maintenance :technologist:
- chore: Move Renovate schedule to the 11th to spread PRs across repos by @masutaka in https://github.com/masutaka/github-nippou/pull/395
- chore: Move Renovate config to .github/renovate.jsonc by @masutaka in https://github.com/masutaka/github-nippou/pull/397
- chore: Introduce actions.lock to pin transitive dependencies to commits by @masutaka in https://github.com/masutaka/github-nippou/pull/398
- chore(deps): update songmu/tagpr action to v1.22.0 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/400
- fix(deps): update module go.yaml.in/yaml/v3 to v3.0.6 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/399
- chore: Run dependency updates on the 1st and 16th to avoid piling up monthly updates by @masutaka in https://github.com/masutaka/github-nippou/pull/401
- fix(deps): update module go.yaml.in/yaml/v3 to v4 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/403
- fix(deps): update module golang.org/x/oauth2 to v0.38.0 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/402

## [v4.4.1](https://github.com/masutaka/github-nippou/compare/v4.4.0...v4.4.1) - 2026-11-01

### Maintenance :technologist:
- chore: Grant permissions on the job so that later jobs do not inherit pull-requests: write by @masutaka in https://github.com/masutaka/github-nippou/pull/384
- feat: Review dependency update PRs automatically with Claude to make them easier to check by @masutaka in https://github.com/masutaka/github-nippou/pull/383
- refactor: Follow the secret rename in the reusable workflow by @masutaka in https://github.com/masutaka/github-nippou/pull/386
- feat: Write the dependency update PR review in English by @masutaka in https://github.com/masutaka/github-nippou/pull/387
- chore(deps): update actions/create-github-app-token action to v3.3.0 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/391
- chore(deps): update songmu/tagpr action to v1.21.4 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/390
- chore(deps): update go toolchain directive to v1.27.3 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/389
- chore(deps): update goreleaser/goreleaser-action action to v7.3.0 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/392
- chore: Use preflight_steps to silence Homebrew's preflight deprecation warning by @masutaka in https://github.com/masutaka/github-nippou/pull/394
- fix(deps): update module github.com/google/go-github/v92 to v93 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/393

## [v4.4.0](https://github.com/masutaka/github-nippou/compare/v4.3.3...v4.4.0) - 2026-10-18

### New Features :tada:
- feat: Fall back to `gh auth token` so a PAT is no longer required by @masutaka in https://github.com/masutaka/github-nippou/pull/378
- feat: Warn that token and user settings will be removed in v5.0.0 by @masutaka in https://github.com/masutaka/github-nippou/pull/380
### Maintenance :technologist:
- chore: Remove ghalint and zizmor configs now provided by masutaka/actions by @masutaka in https://github.com/masutaka/github-nippou/pull/370
- chore: Bundle dependency licenses as CREDITS in release archives by @masutaka in https://github.com/masutaka/github-nippou/pull/372
- chore: Migrate to actions/attest as attest-build-provenance is superseded by @masutaka in https://github.com/masutaka/github-nippou/pull/373
- chore(deps): update go toolchain directive to v1.27.2 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/375
- chore(deps): update songmu/tagpr action to v1.21.2 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/376
- Run tests on macOS and Windows by @masutaka in https://github.com/masutaka/github-nippou/pull/381
- refactor: Replace interface{} with any to follow modern Go style by @masutaka in https://github.com/masutaka/github-nippou/pull/382

## [v4.3.3](https://github.com/masutaka/github-nippou/compare/v4.3.2...v4.3.3) - 2026-10-04

### Maintenance :technologist:
- build(deps): bump Songmu/tagpr from 1.20.1 to 1.20.2 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/354
- chore: Replace deprecated app-id input of create-github-app-token with client-id by @masutaka in https://github.com/masutaka/github-nippou/pull/329
- build(deps): bump golang.org/x/oauth2 from 0.35.0 to 0.37.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/357
- build(deps): bump Songmu/tagpr from 1.20.2 to 1.21.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/358
- chore: Replace Dependabot with Renovate to keep the Go toolchain up to date by @masutaka in https://github.com/masutaka/github-nippou/pull/359
- chore: Let Renovate rewrite import paths on Go module major updates by @masutaka in https://github.com/masutaka/github-nippou/pull/364
- chore: Run Renovate twice a month to spread out update PRs by @masutaka in https://github.com/masutaka/github-nippou/pull/365
- chore: Label Renovate PRs the same way as former Dependabot PRs by @masutaka in https://github.com/masutaka/github-nippou/pull/366
- fix(deps): update github.com/skratchdot/open-golang digest to eef8423 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/360
- chore(deps): update go toolchain directive to v1.27.1 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/361
- Update go-github to v92 and adapt to its API changes by @masutaka in https://github.com/masutaka/github-nippou/pull/367
- fix(deps): update module github.com/google/go-github/v80 to v92 by @renovate[bot] in https://github.com/masutaka/github-nippou/pull/362
- chore: Remove deprecated homebrew_casks.url.verified so the release passes by @masutaka in https://github.com/masutaka/github-nippou/pull/368

## [v4.3.2](https://github.com/masutaka/github-nippou/compare/v4.3.1...v4.3.2) - 2026-08-13

### Fix bug :bug:
- fix: Move the quarantine hook ahead of completion generation by @masutaka in https://github.com/masutaka/github-nippou/pull/352

## [v4.3.1](https://github.com/masutaka/github-nippou/compare/v4.3.0...v4.3.1) - 2026-08-13

### Maintenance :technologist:
- build(deps): bump Songmu/tagpr from 1.17.1 to 1.18.3 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/331
- build(deps): bump goreleaser/goreleaser-action from 7.0.0 to 7.1.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/332
- build(deps): bump Songmu/tagpr from 1.18.3 to 1.19.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/334
- build(deps): bump goreleaser/goreleaser-action from 7.1.0 to 7.2.2 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/335
- build(deps): bump actions/checkout from 6 to 7 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/337
- build(deps): bump Songmu/tagpr from 1.19.0 to 1.20.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/336
- build(deps): bump Songmu/tagpr from 1.20.0 to 1.20.1 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/339
- build(deps): bump actions/setup-go from 6 to 7 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/340
- build(deps): bump goreleaser/goreleaser-action from 7.2.2 to 7.2.3 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/341
- chore: Pin official GitHub Actions to full commit hashes by @masutaka in https://github.com/masutaka/github-nippou/pull/342
- feat: Add ghalint to the workflow checks by @masutaka in https://github.com/masutaka/github-nippou/pull/343
- fix: Stop requesting the issues permission not granted to the CI app by @masutaka in https://github.com/masutaka/github-nippou/pull/344
- chore: Remove pinact configuration superseded by ghalint by @masutaka in https://github.com/masutaka/github-nippou/pull/345
- chore: Resolve zizmor findings by @masutaka in https://github.com/masutaka/github-nippou/pull/346
- Attach build provenance attestations to release artifacts by @masutaka in https://github.com/masutaka/github-nippou/pull/347
- Migrate off the archived gopkg.in/yaml.v3 by @masutaka in https://github.com/masutaka/github-nippou/pull/349
- Bump the Go version in go.mod to a supported release by @masutaka in https://github.com/masutaka/github-nippou/pull/350
- chore: Migrate brews to homebrew_casks by @masutaka in https://github.com/masutaka/github-nippou/pull/351

## [v4.3.0](https://github.com/masutaka/github-nippou/compare/v4.2.46...v4.3.0) - 2026-04-29
### New Features :tada:
- Support DiscussionEvent by @masutaka in https://github.com/masutaka/github-nippou/pull/326
### Fix bug :bug:
- Synthesize PR html_url so dedup drops duplicate lines by @masutaka in https://github.com/masutaka/github-nippou/pull/330
### Maintenance :technologist:
- build(deps): bump actions/create-github-app-token from 2 to 3 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/323
- build(deps): bump Songmu/tagpr from 1.10.0 to 1.17.1 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/322
- Fix deprecate warnings by @masutaka in https://github.com/masutaka/github-nippou/pull/327
### Other Changes
- Remove .coderabbit.yaml by @masutaka in https://github.com/masutaka/github-nippou/pull/319
- chore: Substantially unlimit open-pull-requests-limit by @masutaka in https://github.com/masutaka/github-nippou/pull/324
- Improve GitHub Actions workflows by @masutaka in https://github.com/masutaka/github-nippou/pull/325

## [v4.2.46](https://github.com/masutaka/github-nippou/compare/v4.2.45...v4.2.46) - 2026-03-24
### Maintenance :technologist:
- chore: Migrate tagpr job to ubuntu-slim runner by @masutaka in https://github.com/masutaka/github-nippou/pull/310
- build(deps): bump reviewdog/action-actionlint from 1.69.1 to 1.71.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/315
- Add pinact config and apply action pinning policy by @masutaka in https://github.com/masutaka/github-nippou/pull/316
- build(deps): bump golang.org/x/oauth2 from 0.34.0 to 0.35.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/313
- build(deps): bump goreleaser/goreleaser-action from 6.4.0 to 7.0.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/314
### Documentation :memo:
- Update README to reflect Events API 30-day retention period  by @masutaka in https://github.com/masutaka/github-nippou/pull/317
- Add Japanese README and clarify API limitations by @masutaka in https://github.com/masutaka/github-nippou/pull/318
### Other Changes
- Create GitHub Actions workflow `Add assignee to PR` by @masutaka in https://github.com/masutaka/github-nippou/pull/312

## [v4.2.45](https://github.com/masutaka/github-nippou/compare/v4.2.44...v4.2.45) - 2026-02-06
### Maintenance :technologist:
- build(deps): bump actions/checkout from 6.0.1 to 6.0.2 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/306
- build(deps): bump actions/setup-go from 6.1.0 to 6.2.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/307
- build(deps): bump github.com/rakyll/statik from 0.1.7 to 0.1.8 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/305

## [v4.2.44](https://github.com/masutaka/github-nippou/compare/v4.2.43...v4.2.44) - 2026-01-02
### Maintenance :technologist:
- Bump reviewdog/action-actionlint from 1.68.0 to 1.69.1 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/303
- Bump Songmu/tagpr from 1.9.0 to 1.10.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/302
- Bump github.com/spf13/cobra from 1.10.1 to 1.10.2 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/301
- Bump golang.org/x/oauth2 from 0.33.0 to 0.34.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/300

## [v4.2.43](https://github.com/masutaka/github-nippou/compare/v4.2.42...v4.2.43) - 2025-12-20
### Maintenance :technologist:
- Migrate route06/actions to masutaka/actions by @masutaka in https://github.com/masutaka/github-nippou/pull/295
- Pin GitHub Actions versions to specific commit SHAs by @masutaka in https://github.com/masutaka/github-nippou/pull/297
- Bump google/go-github from v69 to v80 by @masutaka in https://github.com/masutaka/github-nippou/pull/298

## [v4.2.42](https://github.com/masutaka/github-nippou/compare/v4.2.41...v4.2.42) - 2025-12-07
### Maintenance :technologist:
- Bump golang.org/x/oauth2 from 0.32.0 to 0.33.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/293

## [v4.2.41](https://github.com/masutaka/github-nippou/compare/v4.2.40...v4.2.41) - 2025-11-08
### Maintenance :technologist:
- Bump golang.org/x/oauth2 from 0.31.0 to 0.32.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/287

## [v4.2.40](https://github.com/masutaka/github-nippou/compare/v4.2.39...v4.2.40) - 2025-11-05
### Fix bug :bug:
- fix: add nil checks in htmlURL to prevent panic by @MH4GF in https://github.com/masutaka/github-nippou/pull/289
### Maintenance :technologist:
- Bump Songmu/tagpr from 1.7.0 to 1.9.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/284
- Bump reviewdog/action-actionlint from 1.67.0 to 1.68.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/288
### Other Changes
- Introduce coderabbit and remove PR-Agent by @masutaka in https://github.com/masutaka/github-nippou/pull/286

## [v4.2.39](https://github.com/masutaka/github-nippou/compare/v4.2.38...v4.2.39) - 2025-09-13
### Maintenance :technologist:
- Revert "Migrate brews to homebrew_casks in .goreleaser.yaml" by @masutaka in https://github.com/masutaka/github-nippou/pull/281

## [v4.2.38](https://github.com/masutaka/github-nippou/compare/v4.2.37...v4.2.38) - 2025-09-13
### Maintenance :technologist:
- Fix release settings by @masutaka in https://github.com/masutaka/github-nippou/pull/279

## [v4.2.37](https://github.com/masutaka/github-nippou/compare/v4.2.36...v4.2.37) - 2025-09-13
### Maintenance :technologist:
- Bump Songmu/tagpr from 1.6.1 to 1.7.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/262
- Add falling sound to pushover at CI failure by @masutaka in https://github.com/masutaka/github-nippou/pull/265
- Refactor GH Actions workflows by @masutaka in https://github.com/masutaka/github-nippou/pull/266
- Bump route06/actions from 2.6.0 to 2.7.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/267
- Add GitHub Actions to the list of languages for scheduled CodeQL execution by @masutaka in https://github.com/masutaka/github-nippou/pull/268
- ci: add explicit permissions to address CodeQL findings by @masutaka in https://github.com/masutaka/github-nippou/pull/269
- Bump actions/checkout from 4 to 5 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/272
- Bump reviewdog/action-actionlint from 1.65.2 to 1.66.1 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/273
- Update dependabot setting by @masutaka in https://github.com/masutaka/github-nippou/pull/274
- Bump reviewdog/action-actionlint from 1.66.1 to 1.67.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/275
- Bump actions/setup-go from 5 to 6 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/276
- Bump github.com/spf13/cobra from 1.9.1 to 1.10.1 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/277
- Bump golang.org/x/oauth2 from 0.30.0 to 0.31.0 by @dependabot[bot] in https://github.com/masutaka/github-nippou/pull/278
### Documentation :memo:
- Remove FOSSA badges by @masutaka in https://github.com/masutaka/github-nippou/pull/264
- Update README.md by @masutaka in https://github.com/masutaka/github-nippou/pull/270
- Add DeepWiki badge by @masutaka in https://github.com/masutaka/github-nippou/pull/271

## [v4.2.36](https://github.com/masutaka/github-nippou/compare/v4.2.35...v4.2.36) - 2025-06-02
### Maintenance :technologist:
- Bump Songmu/tagpr from 1.5.2 to 1.6.1 by @dependabot in https://github.com/masutaka/github-nippou/pull/259
- Bump golang.org/x/oauth2 from 0.29.0 to 0.30.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/260

## [v4.2.35](https://github.com/masutaka/github-nippou/compare/v4.2.34...v4.2.35) - 2025-05-21
### Maintenance :technologist:
- Bump reviewdog/action-actionlint from 1.64.1 to 1.65.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/250
- Bump route06/actions from 2.5.0 to 2.6.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/249
- Bump github.com/google/go-github/v69 from 69.0.0 to 69.2.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/248
- Bump github.com/spf13/cobra from 1.8.1 to 1.9.1 by @dependabot in https://github.com/masutaka/github-nippou/pull/246
- Bump reviewdog/action-actionlint from 1.65.0 to 1.65.2 by @dependabot in https://github.com/masutaka/github-nippou/pull/252
- Bump Songmu/tagpr from 1.5.1 to 1.5.2 by @dependabot in https://github.com/masutaka/github-nippou/pull/255
- Bump actions/create-github-app-token from 1 to 2 by @dependabot in https://github.com/masutaka/github-nippou/pull/256
- Bump golang.org/x/oauth2 from 0.25.0 to 0.29.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/254
### Other Changes
- Update PR template by @masutaka in https://github.com/masutaka/github-nippou/pull/243
- Update PR template by @masutaka in https://github.com/masutaka/github-nippou/pull/245
- Make masutaka a reviewer, not an assigner, for dependabot PR by @masutaka in https://github.com/masutaka/github-nippou/pull/251
- Migrate the reviewers of dependabot version updates to CODEOWNERS file by @masutaka in https://github.com/masutaka/github-nippou/pull/257
- $ go mod tidy by @masutaka in https://github.com/masutaka/github-nippou/pull/258

## [v4.2.34](https://github.com/masutaka/github-nippou/compare/v4.2.33...v4.2.34) - 2025-02-10
### Fix bug :bug:
- Fix goreleaser error by @masutaka in https://github.com/masutaka/github-nippou/pull/241
### Maintenance :technologist:
- Bump reviewdog/action-actionlint from 1.57.0 to 1.61.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/233
- Bump Songmu/tagpr from 1.5.0 to 1.5.1 by @dependabot in https://github.com/masutaka/github-nippou/pull/235
- Bump reviewdog/action-actionlint from 1.61.0 to 1.64.1 by @dependabot in https://github.com/masutaka/github-nippou/pull/236
- Bump golang.org/x/oauth2 from 0.24.0 to 0.25.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/234
- Fix the warning of reviewdog/action-actionlint by @masutaka in https://github.com/masutaka/github-nippou/pull/237
- Bump google/go-github to v69 by @masutaka in https://github.com/masutaka/github-nippou/pull/240
### Documentation :memo:
- Update External articles in README.md by @masutaka in https://github.com/masutaka/github-nippou/pull/229
- Add NoritakaIkeda/GitJournal link to README.md by @masutaka in https://github.com/masutaka/github-nippou/pull/239
### Other Changes
- Introduce PR-Agent by @masutaka in https://github.com/masutaka/github-nippou/pull/238

## [v4.2.33](https://github.com/masutaka/github-nippou/compare/v4.2.32...v4.2.33) - 2024-12-01
### Maintenance :technologist:
- Introduce Dependency Review to CI by @masutaka in https://github.com/masutaka/github-nippou/pull/222
- Bump route06/actions from 2.4.1 to 2.5.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/225
- Bump Songmu/tagpr from 1.4.2 to 1.5.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/224
- Bump golang.org/x/oauth2 from 0.23.0 to 0.24.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/228

## [v4.2.32](https://github.com/masutaka/github-nippou/compare/v4.2.31...v4.2.32) - 2024-10-01
### Maintenance :technologist:
- Bump route06/actions from 2.4.0 to 2.4.1 by @dependabot in https://github.com/masutaka/github-nippou/pull/218
- Bump Songmu/tagpr from 1.4.0 to 1.4.2 by @dependabot in https://github.com/masutaka/github-nippou/pull/217
- Bump reviewdog/action-actionlint from 1.54.0 to 1.57.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/219
- Bump golang.org/x/oauth2 from 0.22.0 to 0.23.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/220

## [v4.2.31](https://github.com/masutaka/github-nippou/compare/v4.2.30...v4.2.31) - 2024-09-23
### Maintenance :technologist:
- Bump Songmu/tagpr from 1.3.0 to 1.4.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/209
- Bump golang.org/x/oauth2 from 0.21.0 to 0.22.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/210
- Add CodeQL job to GitHub Actions workflow by @masutaka in https://github.com/masutaka/github-nippou/pull/212
### Documentation :memo:
- Update badges by @masutaka in https://github.com/masutaka/github-nippou/pull/200
- Add contributors badge using contrib.rocks by @masutaka in https://github.com/masutaka/github-nippou/pull/202
- Adjust FOSSA badge by @masutaka in https://github.com/masutaka/github-nippou/pull/204
- Add license scan report and status by @fossabot in https://github.com/masutaka/github-nippou/pull/203
- Fix FOSSA badge by @masutaka in https://github.com/masutaka/github-nippou/pull/208
- Add SECURITY.md by @masutaka in https://github.com/masutaka/github-nippou/pull/211
- Remove CodeQL badge by @masutaka in https://github.com/masutaka/github-nippou/pull/213
### Other Changes
- Fix the GoReleaser deprecation by @masutaka in https://github.com/masutaka/github-nippou/pull/215

## [v4.2.30](https://github.com/masutaka/github-nippou/compare/v4.2.29...v4.2.30) - 2024-08-02
### Maintenance :technologist:
- Update .github/release.yml by @masutaka in https://github.com/masutaka/github-nippou/pull/197
- Bump reviewdog/action-actionlint from 1.51.0 to 1.54.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/198
### Documentation :memo:
- Add "Limitations and Latency" to README.md by @masutaka in https://github.com/masutaka/github-nippou/pull/194
- Add external article to README.md by @masutaka in https://github.com/masutaka/github-nippou/pull/196
### Other Changes
- Fix go toolchain version by @masutaka in https://github.com/masutaka/github-nippou/pull/199

## [v4.2.29](https://github.com/masutaka/github-nippou/compare/v4.2.28...v4.2.29) - 2024-07-18
### Maintenance :technologist:
- Fix missing CI trigger of Release PR by @masutaka in https://github.com/masutaka/github-nippou/pull/190
- Fix the permission of tagpr job by @masutaka in https://github.com/masutaka/github-nippou/pull/191
- Bump google/go-github to v63 by @masutaka in https://github.com/masutaka/github-nippou/pull/193

## [v4.2.28](https://github.com/masutaka/github-nippou/compare/v4.2.27...v4.2.28) - 2024-07-02
### Maintenance :technologist:
- Revert "Refactor release workflow" by @masutaka in https://github.com/masutaka/github-nippou/pull/186

## [v4.2.27](https://github.com/masutaka/github-nippou/compare/v4.2.26...v4.2.27) - 2024-07-02
### Maintenance :technologist:
- Refactor release workflow by @masutaka in https://github.com/masutaka/github-nippou/pull/184

## [v4.2.26](https://github.com/masutaka/github-nippou/compare/v4.2.25...v4.2.26) - 2024-07-02
### Maintenance :technologist:
- Fix .goreleaser.yaml part7 by @masutaka in https://github.com/masutaka/github-nippou/pull/182

## [v4.2.25](https://github.com/masutaka/github-nippou/compare/v4.2.24...v4.2.25) - 2024-07-02
### Maintenance :technologist:
- Fix .goreleaser.yaml part6 by @masutaka in https://github.com/masutaka/github-nippou/pull/180

## [v4.2.24](https://github.com/masutaka/github-nippou/compare/v4.2.23...v4.2.24) - 2024-07-02
### Maintenance :technologist:
- Fix .goreleaser.yaml part5 by @masutaka in https://github.com/masutaka/github-nippou/pull/178

## [v4.2.23](https://github.com/masutaka/github-nippou/compare/v4.2.22...v4.2.23) - 2024-07-02
### Maintenance :technologist:
- Fix .goreleaser.yaml part4 by @masutaka in https://github.com/masutaka/github-nippou/pull/176

## [v4.2.22](https://github.com/masutaka/github-nippou/compare/v4.2.21...v4.2.22) - 2024-07-02
### Maintenance :technologist:
- Fix .goreleaser.yaml part3 by @masutaka in https://github.com/masutaka/github-nippou/pull/174

## [v4.2.21](https://github.com/masutaka/github-nippou/compare/v4.2.20...v4.2.21) - 2024-07-02
### Maintenance :technologist:
- Fix .goreleaser.yaml part2 by @masutaka in https://github.com/masutaka/github-nippou/pull/172

## [v4.2.20](https://github.com/masutaka/github-nippou/compare/v4.2.19...v4.2.20) - 2024-07-02
### Maintenance :technologist:
- Fix .goreleaser.yaml by @masutaka in https://github.com/masutaka/github-nippou/pull/170

## [v4.2.19](https://github.com/masutaka/github-nippou/compare/v4.2.18...v4.2.19) - 2024-07-02
### Maintenance :technologist:
- switch to action hash with version comment by @masutaka in https://github.com/masutaka/github-nippou/pull/158
- Change section and add label for release.yml by @masutaka in https://github.com/masutaka/github-nippou/pull/159
- Introduce actionlint to CI by @masutaka in https://github.com/masutaka/github-nippou/pull/160
- Fix GitHub Actions workflows by @masutaka in https://github.com/masutaka/github-nippou/pull/161
- Refactor pushover workflow by @masutaka in https://github.com/masutaka/github-nippou/pull/163
- Bump reviewdog/action-actionlint from 1.48.0 to 1.51.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/166
- Bump goreleaser/goreleaser-action from 5 to 6 by @dependabot in https://github.com/masutaka/github-nippou/pull/167
- Bump github.com/spf13/cobra from 1.8.0 to 1.8.1 by @dependabot in https://github.com/masutaka/github-nippou/pull/164
- Bump golang.org/x/oauth2 from 0.20.0 to 0.21.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/165
- Automatically update masutaka/homebrew-tap after release by @masutaka in https://github.com/masutaka/github-nippou/pull/168
- Decrease GitHub App permission by @masutaka in https://github.com/masutaka/github-nippou/pull/169

## [v4.2.18](https://github.com/masutaka/github-nippou/compare/v4.2.17...v4.2.18) - 2024-06-02
### Update modules :up:
- Bump golang.org/x/oauth2 from 0.19.0 to 0.20.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/156
### Other Changes
- test: Does dependabot support commit hash? by @masutaka in https://github.com/masutaka/github-nippou/pull/154

## [v4.2.17](https://github.com/masutaka/github-nippou/compare/v4.2.16...v4.2.17) - 2024-05-02
### Update modules :up:
- Bump golang.org/x/oauth2 from 0.18.0 to 0.19.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/153
### Other Changes
- Give dependencies to the test and release workflows by @masutaka in https://github.com/masutaka/github-nippou/pull/150
- Refactor GH Actions workflow by @masutaka in https://github.com/masutaka/github-nippou/pull/152

## [v4.2.16](https://github.com/masutaka/github-nippou/compare/v4.2.15...v4.2.16) - 2024-04-19
### Update modules :up:
- Bump golang.org/x/net from 0.22.0 to 0.23.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/148

## [v4.2.15](https://github.com/masutaka/github-nippou/compare/v4.2.14...v4.2.15) - 2024-04-01
### Update modules :up:
- Bump golang.org/x/oauth2 from 0.17.0 to 0.18.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/146

## [v4.2.14](https://github.com/masutaka/github-nippou/compare/v4.2.13...v4.2.14) - 2024-03-14
### Update modules :up:
- Bump google.golang.org/protobuf from 1.31.0 to 1.33.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/144

## [v4.2.13](https://github.com/masutaka/github-nippou/compare/v4.2.12...v4.2.13) - 2024-03-02
### Update modules :up:
- Bump golang.org/x/oauth2 from 0.16.0 to 0.17.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/140
- Bump google/go-github to v60 by @masutaka in https://github.com/masutaka/github-nippou/pull/143
### Other Changes
- Bump go to v1.22 by @masutaka in https://github.com/masutaka/github-nippou/pull/142

## [v4.2.12](https://github.com/masutaka/github-nippou/compare/v4.2.11...v4.2.12) - 2024-02-03
### Update modules :up:
- Bump actions/setup-go from 4 to 5 by @dependabot in https://github.com/masutaka/github-nippou/pull/137
- Bump golang.org/x/oauth2 from 0.15.0 to 0.16.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/138

## [v4.2.11](https://github.com/masutaka/github-nippou/compare/v4.2.10...v4.2.11) - 2023-12-01
### Update modules :up:
- Bump golang.org/x/oauth2 from 0.14.0 to 0.15.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/135
### Other Changes
- Update badges in README.md by @masutaka in https://github.com/masutaka/github-nippou/pull/133
- Fix typo in comment by @masutaka in https://github.com/masutaka/github-nippou/pull/134

## [v4.2.10](https://github.com/masutaka/github-nippou/compare/v4.2.9...v4.2.10) - 2023-11-12
### Update modules :up:
- Bump golang.org/x/oauth2 from 0.13.0 to 0.14.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/126
- Bump github.com/spf13/cobra from 1.7.0 to 1.8.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/127
### Other Changes
- Introduce github-nippou-web in README.md by @masutaka in https://github.com/masutaka/github-nippou/pull/125
- Change default branch from `master` to `main` by @masutaka in https://github.com/masutaka/github-nippou/pull/128
- Introduce automatic release using GitHub Actions by @masutaka in https://github.com/masutaka/github-nippou/pull/130

## [v4.2.9](https://github.com/masutaka/github-nippou/compare/v4.2.8...v4.2.9) - 2023-11-06
- Bump go-github to latest v56 by @masutaka in https://github.com/masutaka/github-nippou/pull/123
- Bump go-yaml to latest v3 by @masutaka in https://github.com/masutaka/github-nippou/pull/124

## [v4.2.8](https://github.com/masutaka/github-nippou/compare/v4.2.7...v4.2.8) - 2023-11-06
- ライブラリとしてのユースケースに対応する by @masutaka in https://github.com/masutaka/github-nippou/pull/122

## [v4.2.7](https://github.com/masutaka/github-nippou/compare/v4.2.6...v4.2.7) - 2023-11-02
- Bump golang.org/x/oauth2 from 0.12.0 to 0.13.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/120
- refactor(lib): Remove environment variable dependencies from lib.List() by @MH4GF in https://github.com/masutaka/github-nippou/pull/118

## [v4.2.6](https://github.com/masutaka/github-nippou/compare/v4.2.5...v4.2.6) - 2023-10-31
- maintenance: setup CI for forked PRs by @MH4GF in https://github.com/masutaka/github-nippou/pull/117
- Fix broken `open-setting` sub command by @masutaka in https://github.com/masutaka/github-nippou/pull/119

## [v4.2.5](https://github.com/masutaka/github-nippou/compare/v4.2.4...v4.2.5) - 2023-10-28
- docs: Add a description of the customize format by @MH4GF in https://github.com/masutaka/github-nippou/pull/115
- refactor(lib): Remove environment variable dependencies from `Settings.Init()` and `Format.All()` by @MH4GF in https://github.com/masutaka/github-nippou/pull/116

## [v4.2.4](https://github.com/masutaka/github-nippou/compare/v4.2.3...v4.2.4) - 2023-10-19
- maintenance: Use event.ParsePayload() instead of deprecated event.Payload() by @MH4GF in https://github.com/masutaka/github-nippou/pull/111

## [v4.2.3](https://github.com/masutaka/github-nippou/compare/v4.2.2...v4.2.3) - 2023-10-14
- Bump golang.org/x/net from 0.15.0 to 0.17.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/109

## [v4.2.2](https://github.com/masutaka/github-nippou/compare/v4.2.1...v4.2.2) - 2023-10-07
- Bump golang.org/x/oauth2 from 0.10.0 to 0.12.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/107
- Bump actions/checkout from 3 to 4 by @dependabot in https://github.com/masutaka/github-nippou/pull/108

## [v4.2.1](https://github.com/masutaka/github-nippou/compare/v4.2.0...v4.2.1) - 2023-09-03
- Improve debug message by @masutaka

## [v4.2.0](https://github.com/masutaka/github-nippou/compare/v4.1.21...v4.2.0) - 2023-09-02
- Support PullRequestReviewEvent by @tsub thx!

## [v4.1.21](https://github.com/masutaka/github-nippou/compare/v4.1.20...v4.1.21) - 2023-08-17
- Fix panic on empty user input in `$ github-nippou init` by @masutaka in https://github.com/masutaka/github-nippou/pull/106

## [v4.1.20](https://github.com/masutaka/github-nippou/compare/v4.1.19...v4.1.20) - 2023-08-15
- Bump go to v1.21

## [v4.1.19](https://github.com/masutaka/github-nippou/compare/v4.1.18...v4.1.19) - 2023-08-04
- Bump golang.org/x/oauth2 from 0.9.0 to 0.10.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/104

## [v4.1.18](https://github.com/masutaka/github-nippou/compare/v4.1.17...v4.1.18) - 2023-07-02
- Bump golang.org/x/oauth2 from 0.8.0 to 0.9.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/103

## [v4.1.17](https://github.com/masutaka/github-nippou/compare/v4.1.16...v4.1.17) - 2023-06-02
- Bump golang.org/x/oauth2 from 0.7.0 to 0.8.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/102

## [v4.1.16](https://github.com/masutaka/github-nippou/compare/v4.1.15...v4.1.16) - 2023-05-01
- Bump golang.org/x/oauth2 from 0.6.0 to 0.7.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/101
- Bump github.com/spf13/cobra from 1.6.1 to 1.7.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/100

## [v4.1.15](https://github.com/masutaka/github-nippou/compare/v4.1.14...v4.1.15) - 2023-04-02
- Bump actions/setup-go from 3 to 4 by @dependabot in https://github.com/masutaka/github-nippou/pull/99
- Bump golang.org/x/oauth2 from 0.5.0 to 0.6.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/98
- Bump golang from 1.19 to 1.20 by @masutaka in 6cf73184e7457a80929d57fd1243faf5e0e7c334

## [v4.1.14](https://github.com/masutaka/github-nippou/compare/v4.1.13...v4.1.14) - 2023-03-01
- Bump golang.org/x/net from 0.6.0 to 0.7.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/97

## [v4.1.13](https://github.com/masutaka/github-nippou/compare/v4.1.12...v4.1.13) - 2023-03-01
- Bump golang.org/x/oauth2 from 0.0.0-20211104180415-d3ed0bb246c8 to 0.5.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/96

## [v4.1.12](https://github.com/masutaka/github-nippou/compare/v4.1.11...v4.1.12) - 2022-11-22
- Support Apple silicon

## [v4.1.11](https://github.com/masutaka/github-nippou/compare/v4.1.10...v4.1.11) - 2022-11-22
- Bump github.com/spf13/cobra from 1.5.0 to 1.6.1 by @dependabot in https://github.com/masutaka/github-nippou/pull/95
    - It provides to add `--help` and `--version` automatic flags to the completions list

## [v4.1.10](https://github.com/masutaka/github-nippou/compare/v4.1.9...v4.1.10) - 2022-08-07
- Bump github.com/spf13/cobra from 1.4.0 to 1.5.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/94
    - It provides the `completion` sub command for your shell completion
- Bump go version from 1.18.1 to 1.18.4 75334683d8a5c4534cdf94e226a1900fb4b13e38
- Avoid needlessly consuming GitHub Actions usage limits d9ba54f2886f82f466e841cd5dd4d83c3ea02755

## [v4.1.9](https://github.com/masutaka/github-nippou/compare/v4.1.8...v4.1.9) - 2022-05-21
- Fix `go.mod` and `go.sum` using new make rule `bump_go_version`

## [v4.1.8](https://github.com/masutaka/github-nippou/compare/v4.1.7...v4.1.8) - 2022-05-15
- Bump actions/checkout from 2 to 3 by @dependabot in https://github.com/masutaka/github-nippou/pull/93
- Bump actions/setup-go from 2 to 3 by @dependabot in https://github.com/masutaka/github-nippou/pull/92
- Bump Go to 1.18
- Use go install instead of go get
- Use dependabot for GitHub Actions

## [v4.1.7](https://github.com/masutaka/github-nippou/compare/v4.1.6...v4.1.7) - 2022-04-03
- Bump github.com/spf13/cobra from 1.3.0 to 1.4.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/91

## [v4.1.6](https://github.com/masutaka/github-nippou/compare/v4.1.5...v4.1.6) - 2022-01-01
- Bump github.com/spf13/cobra from 1.2.1 to 1.3.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/90

## [v4.1.5](https://github.com/masutaka/github-nippou/compare/v4.1.4...v4.1.5) - 2021-12-30
- Bump gopkg.in/yaml.v2 from 2.2.8 to 2.3.0 by @dependabot-preview in https://github.com/masutaka/github-nippou/pull/85
- Update Dependabot config file by @dependabot-preview in https://github.com/masutaka/github-nippou/pull/86
- Bump gopkg.in/yaml.v2 from 2.3.0 to 2.4.0 by @dependabot in https://github.com/masutaka/github-nippou/pull/87
- Bump github.com/spf13/cobra from 0.0.7 to 1.2.1 by @dependabot in https://github.com/masutaka/github-nippou/pull/88
- Migrate  Travis CI to GitHub actions by @masutaka in https://github.com/masutaka/github-nippou/pull/89
- Bump golang to 1.17.5
- Drop arch 386 from release binaries

## [v4.1.4](https://github.com/masutaka/github-nippou/compare/v4.1.3...v4.1.4) - 2020-04-12
- Bump github.com/rakyll/statik from 0.1.6 to 0.1.7 by @dependabot-preview in https://github.com/masutaka/github-nippou/pull/82
- Bump github.com/spf13/cobra from 0.0.6 to 0.0.7 by @dependabot-preview in https://github.com/masutaka/github-nippou/pull/84
- Bump golang to 1.14

## [v4.1.3](https://github.com/masutaka/github-nippou/compare/v4.1.2...v4.1.3) - 2020-02-24
- Fix make dependency
- Bump github.com/spf13/cobra from 0.0.5 to 0.0.6 by @dependabot-preview in https://github.com/masutaka/github-nippou/pull/81

## [v4.1.2](https://github.com/masutaka/github-nippou/compare/v4.1.1...v4.1.2) - 2020-02-03
- Introduce dependabot
- Bump gopkg.in/yaml.v2 from 2.2.4 to 2.2.8 by @dependabot-preview in https://github.com/masutaka/github-nippou/pull/80

## [v4.1.1](https://github.com/masutaka/github-nippou/compare/v4.1.0...v4.1.1) - 2019-10-08
- Bump golang to 1.13
- Update go modules
- Tidy go modules

## [v4.1.0](https://github.com/masutaka/github-nippou/compare/v4.0.4...v4.1.0) - 2019-05-07
- Migrate go-bindata to statik by @masutaka in https://github.com/masutaka/github-nippou/pull/76
- Migrate dep to go mod by @masutaka in https://github.com/masutaka/github-nippou/pull/77

## [v4.0.4](https://github.com/masutaka/github-nippou/compare/v4.0.3...v4.0.4) - 2018-04-20
- Avoid panic when user doesn't have permission to the repositories by @masutaka in https://github.com/masutaka/github-nippou/pull/75
- Use event's Issue/PullRequest when user doesn't have permission to the repositories by @yono in https://github.com/masutaka/github-nippou/pull/74

## [v4.0.3](https://github.com/masutaka/github-nippou/compare/v4.0.2...v4.0.3) - 2018-02-24
- Bump go version to 1.10
- Update libraries using `$ dep ensure -update`

## [v4.0.2](https://github.com/masutaka/github-nippou/compare/v4.0.1...v4.0.2) - 2018-01-20
- Add go version to sub command `version`
- Update libraries using `$ dep ensure -update`

## [v4.0.1](https://github.com/masutaka/github-nippou/compare/v4.0.0...v4.0.1) - 2017-10-17
- Fix CI by @masutaka in https://github.com/masutaka/github-nippou/pull/72
- Windows by @mattn in https://github.com/masutaka/github-nippou/pull/73
- Improve Makefile
- Include lib/bindata.go

## [v4.0.0](https://github.com/masutaka/github-nippou/compare/v3.2.0...v4.0.0) - 2017-10-13
- Introduce golang by @masutaka in https://github.com/masutaka/github-nippou/pull/70

**Before:**

```
                      ÛÛÛÛÛ
                     °°ÛÛÛ
 ÛÛÛÛÛÛÛÛ  ÛÛÛÛÛ ÛÛÛÛ °ÛÛÛÛÛÛÛ  ÛÛÛÛÛ ÛÛÛÛ
°°ÛÛÛ°°ÛÛÛ°°ÛÛÛ °ÛÛÛ  °ÛÛÛ°°ÛÛÛ°°ÛÛÛ °ÛÛÛ
 °ÛÛÛ °°°  °ÛÛÛ °ÛÛÛ  °ÛÛÛ °ÛÛÛ °ÛÛÛ °ÛÛÛ
 °ÛÛÛ      °ÛÛÛ °ÛÛÛ  °ÛÛÛ °ÛÛÛ °ÛÛÛ °ÛÛÛ
 ÛÛÛÛÛ     °°ÛÛÛÛÛÛÛÛ ÛÛÛÛÛÛÛÛ  °°ÛÛÛÛÛÛÛ
°°°°°       °°°°°°°° °°°°°°°°    °°°°°ÛÛÛ
                                 ÛÛÛ °ÛÛÛ
                                °°ÛÛÛÛÛÛ
                                 °°°°°°
```


**After:**

```

                   ÛÛÛÛ
                  °°ÛÛÛ
  ÛÛÛÛÛÛÛ  ÛÛÛÛÛÛ  °ÛÛÛ   ÛÛÛÛÛÛ   ÛÛÛÛÛÛÛÛ    ÛÛÛÛÛÛÛ
 ÛÛÛ°°ÛÛÛ ÛÛÛ°°ÛÛÛ °ÛÛÛ  °°°°°ÛÛÛ °°ÛÛÛ°°ÛÛÛ  ÛÛÛ°°ÛÛÛ
°ÛÛÛ °ÛÛÛ°ÛÛÛ °ÛÛÛ °ÛÛÛ   ÛÛÛÛÛÛÛ  °ÛÛÛ °ÛÛÛ °ÛÛÛ °ÛÛÛ
°ÛÛÛ °ÛÛÛ°ÛÛÛ °ÛÛÛ °ÛÛÛ  ÛÛÛ°°ÛÛÛ  °ÛÛÛ °ÛÛÛ °ÛÛÛ °ÛÛÛ
°°ÛÛÛÛÛÛÛ°°ÛÛÛÛÛÛ  ÛÛÛÛÛ°°ÛÛÛÛÛÛÛÛ ÛÛÛÛ ÛÛÛÛÛ°°ÛÛÛÛÛÛÛ
 °°°°°ÛÛÛ °°°°°°  °°°°°  °°°°°°°° °°°° °°°°°  °°°°°ÛÛÛ
 ÛÛÛ °ÛÛÛ                                     ÛÛÛ °ÛÛÛ
°°ÛÛÛÛÛÛ                                     °°ÛÛÛÛÛÛ
 °°°°°°                                       °°°°°°
```

## [v3.2.0](https://github.com/masutaka/github-nippou/compare/v3.1.0...v3.2.0) - 2017-08-19

### Feature

Merge the following commands in [Setup in README.md](https://github.com/masutaka/github-nippou/blob/v3.1.0/README.md#setup) to sub command `init` by @masutaka in https://github.com/masutaka/github-nippou/pull/68

    $ git config --global github-nippou.user [Your GitHub account]
    $ git config --global github-nippou.token [Your GitHub access token]

**Before:**

```
$ bundle exec bin/github-nippou init
This command will create a gist and update your `~/.gitconfig`.
Are you sure? [y/n] y
The github-nippou settings was created on https://gist.github.com/1a1f0598a7144842881c3d0a02158b31

And the gist_id was appended to your `~/.gitconfig`. You can
check the gist_id with following command.

    $ git config --global github-nippou.settings-gist-id
```

Sub command `init` has an ability of idempotency.

```
$ bundle exec bin/github-nippou init
** Already initialized.

Your `~/.gitconfig` already has gist_id as `github-nippou.settings-gist-id`.
```

**After:**

`github-nippou.user` and `github-nippou.token` in ~/.gitconfig are updated by sub command `init`.


```
$ bundle exec bin/github-nippou init
** github-nippou Initialization **

== [Step: 1/3] GitHub user ==

What's your GitHub account? masutaka

The following command will be executed.

    $ git config --global github-nippou.user masutaka

Are you sure? [y/n] y
Thanks! You can get it with the following command.

    $ git config --global github-nippou.user


== [Step: 2/3] GitHub personal access token ==

To get new token with `repo` and `gist` scope, visit
https://github.com/settings/tokens/new

What's your GitHub personal access token? ********

The following command will be executed.

    $ git config --global github-nippou.token ********

Are you sure? [y/n] y
Thanks! You can get it with the following command.

    $ git config --global github-nippou.token


== [Step: 3/3] Gist (optional) ==

1. Create a gist with the content of https://github.com/masutaka/github-nippou/blob/v3.1.0/config/settings.yml
2. The following command will be executed

    $ git config --global github-nippou.settings-gist-id <created gist id>

Are you sure? [y/n] y
Thanks! You can get it with the following command.

    $ git config --global github-nippou.settings-gist-id

And you can easily open the gist URL with web browser.

    $ github-nippou open-settings

```

Sub command `init` has an ability of idempotency even after the change.

```
$ bundle exec bin/github-nippou init
** github-nippou Initialization **

== [Step: 1/3] GitHub user ==

Already initialized. You can get it with the following command.

    $ git config --global github-nippou.user


== [Step: 2/3] GitHub personal access token ==

To get new token with `repo` and `gist` scope, visit
https://github.com/settings/tokens/new

Already initialized. You can get it with the following command.

    $ git config --global github-nippou.token


== [Step: 3/3] Gist (optional) ==

Already initialized. You can get it with the following command.

    $ git config --global github-nippou.settings-gist-id

And you can easily open the gist URL with web browser.

    $ github-nippou open-settings

```

### Misc

- Add gem `yard` for development

## [v3.1.0](https://github.com/masutaka/github-nippou/compare/v3.0.0...v3.1.0) - 2017-08-09

### Misc

- Update settings.yml, which is added link to github profile 48e769337c107550ebc7264f66ed62589e272a34

## [v3.0.0](https://github.com/masutaka/github-nippou/compare/v2.0.1...v3.0.0) - 2017-08-07
- Improve format by @masutaka in https://github.com/masutaka/github-nippou/pull/56
- The github-nippou will be able to use custom format. by @ryz310 in https://github.com/masutaka/github-nippou/pull/58
- Introduce Travis CI by @masutaka in https://github.com/masutaka/github-nippou/pull/60
- Fix warnings in Ruby-2.4 by @masutaka in https://github.com/masutaka/github-nippou/pull/61
- Refactor creating Github::Nippou::Settings class by @masutaka in https://github.com/masutaka/github-nippou/pull/62
- Enable to inject settings_gist_id instead of the settings by @masutaka in https://github.com/masutaka/github-nippou/pull/63
- Add y/n prompt to sub command `init` by @masutaka in https://github.com/masutaka/github-nippou/pull/64
- Add sub command `open-settings` by @masutaka in https://github.com/masutaka/github-nippou/pull/65
- Dockerize by @masutaka in https://github.com/masutaka/github-nippou/pull/66
- Update README.md by @masutaka in https://github.com/masutaka/github-nippou/pull/67

### Feature

#### Change output format

- Before

    ```
    * [v3.0.0 - masutaka/github-nippou](https://github.com/masutaka/github-nippou/issues/59) by masutaka
    * [Enable to inject settings_gist_id instead of the settings - masutaka/github-nippou](https://github.com/masutaka/github-nippou/pull/63) by masutaka **merged!**
    * [Add y/n prompt to sub command \`init\` - masutaka/github-nippou](https://github.com/masutaka/github-nippou/pull/64) by masutaka **merged!**
    * [Add sub command \`open-settings\` - masutaka/github-nippou](https://github.com/masutaka/github-nippou/pull/65) by masutaka **merged!**
    * [Dockerize - masutaka/github-nippou](https://github.com/masutaka/github-nippou/pull/66) by masutaka **merged!**
    ```

- After

    ```
    ### masutaka/github-nippou

    * [v3.0.0](https://github.com/masutaka/github-nippou/issues/59) by masutaka
    * [Enable to inject settings_gist_id instead of the settings](https://github.com/masutaka/github-nippou/pull/63) by masutaka **merged!**
    * [Add y/n prompt to sub command \`init\`](https://github.com/masutaka/github-nippou/pull/64) by masutaka **merged!**
    * [Add sub command \`open-settings\`](https://github.com/masutaka/github-nippou/pull/65) by masutaka **merged!**
    * [Dockerize](https://github.com/masutaka/github-nippou/pull/66) by masutaka **merged!**
    ```

#### Customizable output format https://github.com/masutaka/github-nippou/pull/58 by @ryz310

It should be run the new sub command `init`.

```
$ github-nippou init
This command will create a gist and update your `~/.gitconfig`.
Are you sure? [y/n] y
The github-nippou settings was created on https://gist.github.com/ecfa35cb546d8462277d133a91b13be9

And the gist_id was appended to your `~/.gitconfig`. You can
check the gist_id with following command.

    $ git config --global github-nippou.settings-gist-id
```

It requires `gist` scope. Update your token on https://github.com/settings/tokens

#### Introduce new sub command `open-settings`

Open the Gist URL with your web browser

```
$ github-nippou open-settings
Open https://gist.github.com/ecfa35cb546d8462277d133a91b13be9
```

#### Dockerize

You can use the [dockerized github-nippou](https://hub.docker.com/r/masutaka/github-nippou/) via `bin/docker-github-nippou`.

```
$ git clone https://github.com/masutaka/github-nippou.git
$ cd github-nippou/bin
$ ./docker-github-nippou help
```

### Misc

- Add rspec https://github.com/masutaka/github-nippou/pull/58 by @ryz310
- Introduce Travis CI
- Refactoring

## [v3.0.0 beta1](https://github.com/masutaka/github-nippou/compare/v2.0.1...v3.0.0.beta1) - 2017-07-30
- [Feature] customizable output format https://github.com/masutaka/github-nippou/pull/58 by @ryz310
    - Introduce new sub command `init`

        ```
        $ github-nippou init
        => 1. Create new Gist.
        => 2. Add github-nippou.settings-gist-id to ~/.gitconfig
        ```

    -  It requires `gist` scope. Update your token on https://github.com/settings/tokens

## [v2.0.1](https://github.com/masutaka/github-nippou/compare/v2.0.0...v2.0.1) - 2016-04-10
- Improve Authorization required message fc4fe264

## [v2.0.0](https://github.com/masutaka/github-nippou/compare/v1.2.0...v2.0.0) - 2016-04-08
- Enhancements
    - Remove options `--all` and `--num` https://github.com/masutaka/github-nippou/pull/42
    - Add option `--since-date` https://github.com/masutaka/github-nippou/pull/42
    - Add option `--until-date` https://github.com/masutaka/github-nippou/pull/45
    - Add option `--debug` https://github.com/masutaka/github-nippou/pull/55
    - Add sub command `version` https://github.com/masutaka/github-nippou/pull/46
    - Improve performance https://github.com/masutaka/github-nippou/pull/44 https://github.com/masutaka/github-nippou/pull/47 https://github.com/masutaka/github-nippou/pull/51
- Bugfixes
    - Use current title https://github.com/masutaka/github-nippou/pull/43
    - Fix status of issue or pull_request https://github.com/masutaka/github-nippou/pull/52
- Misc
    - Refactoring https://github.com/masutaka/github-nippou/pull/48 https://github.com/masutaka/github-nippou/pull/49 https://github.com/masutaka/github-nippou/pull/50 https://github.com/masutaka/github-nippou/pull/53 https://github.com/masutaka/github-nippou/pull/54

## [v1.2.0](https://github.com/masutaka/github-nippou/compare/v1.1.1...v1.2.0) - 2016-03-23
- Enhancements
    - Sort by URL https://github.com/masutaka/github-nippou/pull/40
    - Add status `closed` https://github.com/masutaka/github-nippou/pull/41

## [v1.1.1](https://github.com/masutaka/github-nippou/compare/v1.1.0...v1.1.1) - 2016-03-21
- Enhancements
    - Add option `-n` https://github.com/masutaka/github-nippou/pull/39
        - Increase event number from 30 to 50. It is number that  retrieves from GitHub

## [v1.1.0](https://github.com/masutaka/github-nippou/compare/v1.0.2...v1.1.0) - 2016-03-21
- Enhancements
    - Add option `-a` using Thor https://github.com/masutaka/github-nippou/pull/37
- Bugfixes
    - Escape `<` and `>` https://github.com/masutaka/github-nippou/pull/35
- Misc
    - Refactor codes https://github.com/masutaka/github-nippou/pull/34 https://github.com/masutaka/github-nippou/pull/36
    - Remove fixed gem versions https://github.com/masutaka/github-nippou/pull/38

## [v1.0.2](https://github.com/masutaka/github-nippou/compare/v1.0.1...v1.0.2) - 2015-10-10

## [v1.0.1](https://github.com/masutaka/github-nippou/compare/v1.0.0...v1.0.1) - 2015-10-03

## [v1.0.0](https://github.com/masutaka/github-nippou/compare/v0.1.1...v1.0.0) - 2015-03-07

## [v0.1.1](https://github.com/masutaka/github-nippou/compare/v0.1.0...v0.1.1) - 2014-12-17

## [v0.1.0](https://github.com/masutaka/github-nippou/compare/v0.0.2...v0.1.0) - 2014-12-07

## [v0.0.2](https://github.com/masutaka/github-nippou/compare/v0.0.1...v0.0.2) - 2014-12-07

## [v0.0.1](https://github.com/masutaka/github-nippou/commits/v0.0.1) - 2014-12-07
