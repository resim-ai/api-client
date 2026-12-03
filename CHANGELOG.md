# Changelog

## ReSim CLI

### v1.5.0 - Unreleased

- Adds `--gpu-type` and `--instance-families` to `systems create` and `systems update`. `--gpu-type` names the GPU model the build and metrics build need when they request GPUs (for example `t4`, `a10g`, `l4`, `l40s`); `--instance-families` takes a comma-separated list of EC2 instance families (for example `c7i,m7i`). On update, omitting a flag keeps the stored value and an empty value clears it. `systems get` and `systems list` output include `gpu_type` and `instance_families`.
- Adds `systems instance-families`, which lists the instance families your organization can use in `--instance-families`, with each family's architecture, category, and processor or GPU type.
- Regenerates the Go API client from the current API spec.

### v1.4.1 - November 18, 2026

- `batch supervise`, `workflows runs supervise` and `batch rerun` wait up to 15 minutes, rather than one minute, for a finished batch to finish cleaning up before it can be rerun. Supervise no longer gives up on a rerun with `max retries reached` when cleanup is slow. (#248)

### v1.4.0 - November 2, 2026

- Removes the `reports` command and its `create`, `get`, `wait` and `logs` subcommands. Reports are no longer supported, so these commands can no longer succeed. (#246)

### v1.3.1 - October 28, 2026

- Batch output includes `features`. The API now reports batch features such as `metrics2` separately from `poolLabels`, and pool labels are bare cluster names such as `resim-k8s` rather than `resim:k8s:metrics2`, so check `features` for `metrics2` instead of the pool label. (#241)

### v1.3.0 - October 23, 2026

- With an API key, `metrics sync`, `metrics validate`, `metrics debug` and `dashboards create` call the SignalFlag REST API (`/api/v1`) instead of GraphQL, which no longer accepts API keys. Client credentials and username and password sign-ins keep using GraphQL. Update to this version before using an API key with those commands. (#238)

### v1.2.0 - October 22, 2026

- Adds API key authentication with `--api-key`, `SIGNALFLAG_API_KEY` or `api-key` in `~/.signalflag/signalflag.yaml`. The key is sent as the bearer token on every request, with no Auth0 exchange and nothing written to the token cache. Combining it with client credentials or a username and password is rejected as ambiguous. Org admins create keys in the SignalFlag web app. (#237)

### v1.1.1 - October 15, 2026

- `metrics sync` no longer reports how many emissions a topic removal would hide. The topic-removal preview now lists only the charts and dashboards that reference each removed topic.

### v1.1.0 - October 14, 2026

- Adds `--cache-method NONE|EBS|EFS` to experience creation/update and asset creation/revision, and `cacheMethod` to experience sync configs. Omitting it preserves server defaults or the existing method. `assets create --cache-exempt` is deprecated but remains supported.
- Adds generated Go client models for cache methods and cache metadata. Ingestion now disables caching with `cacheMethod: NONE`.

### v0.70.0 - September 14, 2026

- Adds support for referencing experience locations for files stored in a DVC repository on S3. The following command assumes that you are running the resim command from inside a local DVC repository checked out to the desired version, and that you have a remote s3 repo named `storage` configured:

  ```shell
  resim experiences create --project my-project --name cut-in \
    --locations scenarios/highway/cut-in.sim --dvc-remote storage
  ```

  This constructs a special URL that allows ReSim to retrieve your version-pinned DVC file from the remote, and provide it to your test as its original filename.
  Paths given must either be directly tracked by a `.dvc` file (files and directories) or files directly inside a tracked directory (no deep subdirectories). Pointing at the `.dvc` metadata file itself also works and resolves to the data it tracks (rejected as ambiguous in the unlikely case that the `.dvc` file is itself DVC-tracked data).
  The `--dvc-remote` flag also works for `resim experiences update` and `resim experiences sync`.
  
### v0.69.0 - August 4, 2026

- Fixes `--sync-metrics-config` and `--metrics-set` being unusable together on a branch with no metrics config yet. The metrics-set precheck ran before the config sync, so it rejected the branch with `No metrics config exists on this branch. Sync a metrics config to the branch first.` and the sync that would have created the config never ran. This broke CI pipelines that create a build with `builds create --auto-create-branch` and then create a batch on the new branch. The sync now runs first, so a metrics set defined in the config being synced is visible to the precheck. Affects `batches create`, `sweeps create`, `suites run`, and `ingest`.

### v0.68.0 - July 28, 2026

- `resim metrics sync` and `resim metrics validate` now warn (without failing) when a config defines a metric that isn't referenced by any metrics set: `WARNING: the following metrics are not used by any metrics set: <names>`.

### v0.67.0 - July 28, 2026

- `resim metrics sync` now previews and confirms topic removal: if a config drop would remove a topic, sync prints the affected row count, chart count, and dashboards. Without `--allow-topic-removal` it then refuses to proceed; with the flag set it prints the same impact as a confirmation notice and proceeds.

### v0.66.0 - July 28, 2026

- Adds `resim agents pause/unpause`
- Adds `resim blueprints validate`

### v0.65.0 - July 24, 2026

- Fixes `resim metrics sync` silently dropping a config's `dashboards:` section. Merging config files (even a single one) round-tripped the parsed config through a struct with no `dashboards` field, so config-driven dashboards were never created or updated by the CLI.

### v0.64.0 - July 21, 2026

- Adds `resim blueprints`, a new command for managing blueprints in your org. Subcommands: `create` (creates a new blueprint from a CUE file; fails if a blueprint with the same name already exists), `revise` (creates a new version of an existing blueprint from a CUE file; fails if no blueprint with the name exists), `list` (a table of name/version/created-at showing the most recent version of each blueprint by default; `--all-versions` shows every version, and `--json` emits raw JSON without the CUE content), `get` (view information about a specific blueprint, or just its CUE content with `--cue-only`), and `archive` (blueprint removal).
- Adds an optional `--blueprint` flag to `resim batches create` and `resim suites run`, applying the named blueprint (latest version) to the resulting batch.

### v0.63.0 - July 9, 2026

- Adds `--media-file` to `resim metrics debug` (repeatable), for uploading image/video files referenced by the emissions file so debug dashboards can resolve them.

### v0.62.0 - July 7, 2026

- Adds `pool-labels list`, listing the distinct HiL pool labels visible to your org (`GET /poolLabels`). Auto-paginates the full set. Supports `--name` (substring/trigram filter), `--order-by rank|timestamp` (default `timestamp`; `rank` is recommended alongside `--name`), and `--json`.
- Reworks `pool-labels queue` output for scanning: idle labels (no agents, no runs) collapse into a one-line footer (pass `--all` to show them), each label renders as a card with its agents folded onto the header line, batch ages are relative (`3h ago`, `12d ago`), an active batch older than 24h is flagged `⚠ stale`, and a label that looks like a mis-quoted flag is called out by name. `--json` output is unchanged.
- Adds `agents results`, listing a HiL Agent's full results history (`GET /agents/{agentID}/results`) — the complete, paginated set behind the agent detail page's Results tab, of which `agents get` shows only the most recent slice. Supports `--text` (case-insensitive substring on the test name), `--created-after` (RFC3339 lower bound), and `--json`.

### v0.61.0 - June 29, 2026

- Adds `resim metrics config-schema`, which prints the JSON Schema for the metrics configuration file to stdout (pipe to a file to use for editor validation and autocomplete).

### v0.60.0 - June 29, 2026

- Added `resim metrics validate`, which runs the same validations as `metrics sync` (schema, query building, and backwards-compatibility against the branch's current config) against an existing branch without persisting anything. Useful for checking a `metrics.yml` before committing to a sync.

### v0.59.0 - June 22, 2026

- Commands that take a metrics set (`batches create`, `sweeps create`, `ingest`, `suites run --metrics-set-name-override`, and `dashboards create`) now validate that the metrics set exists on the branch before creating, failing fast with the available sets instead of silently creating work that produces no metrics. Validation is delegated to the BFF, so an unreachable BFF does not block creation.
- `resim debug` now retries connecting to the debug environment while a freshly provisioned node's kubelet certificate is still being issued, instead of failing immediately with a TLS error.

### v0.58.0 - June 16, 2026

- Cosmetic clean-up of `agents utilization`

### v0.57.0 - June 16, 2026

- Adds `agents utilization`, returning a bucketed utilization time-series for HiL Agents. With `--agent-id` it fetches a single agent (`GET /agents/{agentID}/utilization`); without it, one request fetches every non-removed agent in the org (`GET /agents/utilization`), including all-zero series for agents with no activity in the window. Each bucket reports `utilization` (fraction of wall-clock time the agent was running at least one experience), the `idle`/`offline` split of the non-running remainder, `testsRun` (job runs started in the bucket), and `avgConcurrency` (average number of experiences running at once). The window summary reports the total tests run, the average and median queue wait of runs started in the window, and the top experiences by running time (`--top-experiences`, default 10, 0-50). Supports `--start-time`, `--end-time`, `--interval hour|day`, and `--json`. Requires a server with the utilization endpoints deployed.
- Library consumers: the regenerated client adds the `getAgentUtilization` / `listAgentUtilization` methods to `ClientWithResponsesInterface`.

### v0.56.0 - June 12, 2026

- Adds a new `agents` command for inspecting HiL Agents: `list` (org fleet with activity, version, and out-of-date indicators), `get` (single-agent detail with recent activity), and `archive` (soft-delete, aliases `remove`/`hide`; the agent reappears if the host checks in again).
- Adds a new `pool-labels` command with a `queue` subcommand showing the per-pool-label batch queue (active, queued, and recently completed batches), with `--completed-since-days` (1-30) and `--json`.

### v0.55.0 - June 12, 2026

- `resim workflows runs create` now supports workflows spanning multiple systems. Pass one build per system with the repeatable `--build <uuid>` flag, or use `--builds <json>` / `--builds-file <path>` (a JSON array of objects `{buildID, parameters, poolLabels, allowableFailurePercent}`) for per-build configuration. The run-level `--parameter`, `--pool-labels`, and `--allowable-failure-percent` flags apply to every build when used with `--build`, and cannot be combined with `--builds`/`--builds-file`.
- The `--build-id` flag on `workflows runs create` is deprecated in favor of `--build`/`--builds`. It continues to work (now via the multi-build API path) and prints a deprecation warning.
- `resim workflows runs create` warns when the response reports builds that were not used by any enabled suite.
- `resim workflows runs get` now includes `systemID` and `buildID` per suite entry, and omits `batchID`/`batchURL` for suites that did not produce a batch (e.g. disabled suites).
- `resim workflows runs supervise` now skips suites without a batch instead of failing.

### v0.54.0 - May 27, 2026

- `resim workflows runs get` now includes a `batchURL` field per suite entry in the default output, linking directly to each batch in the ReSim app.

### v0.53.0 - May 15, 2026

- `resim ingest` now supports metrics 2.0, mirroring `batches create`. Adds `--metrics-set` to specify a metrics set name, plus `--sync-metrics-config`, `--metrics-config-path`, and `--metrics-templates-path` to optionally sync the metrics config (and templates) for the build's branch before creating the ingestion batch.

### v0.52.1 - May 14, 2026

- `resim ingest` now creates ingested-log experiences with `cacheExempt: true`, so re-running an ingestion always re-processes the log instead of being served a cached result.

### v0.52.0 - May 12, 2026

- Adds a new `dashboards` command with a `create` subcommand for creating dashboards.

### v0.51.0 - May 4, 2026

- Adds `--fail-on-states=BLOCKER,ERROR,WARNING` flag on `batch wait`, `batch get`, `batch supervise`, and `workflow runs supervise`. When set, the exit code is derived from `Batch.ConflatedStatus` filtered to the supplied states, with two new exit codes: `7` for BLOCKER and `8` for WARNING. When unset, `batch wait` and `batch get --exit-status` keep their historical `Batch.Status`-based exit codes bit-for-bit.
- Adds `--quiet` flag on `batch wait`, `batch supervise`, and `workflow runs supervise` to suppress the new informational log lines (per-attempt rerun breakdowns and the conflated-status summary printed on completion).
- `batch supervise` and `workflow runs supervise` now print a per-state breakdown of jobs in the undesired conflated states each time they evaluate whether to rerun (BLOCKER / ERROR / WARNING counts), plus an explicit message when supervise gives up because of `--max-rerun-attempts`, the failure-percent threshold, or batch cancellation. They also print the final batch's conflated status and per-state counts on exit. All of these can be silenced with `--quiet`.
- Behavior shift in `batch supervise` and `workflow runs supervise`: `--rerun-on-states` is now used as the implicit fail filter for the exit code. Previously these commands could exit `0` even when unresolved jobs remained in the user-specified rerun states (provided `Batch.Status==SUCCEEDED`); they now exit with the corresponding conflated code (`2` for ERROR, `7` for BLOCKER, `8` for WARNING). To prevent a state from failing the command, omit it from `--rerun-on-states`, or use the new `--fail-on-states` to specify a different filter explicitly.

### v0.50.0 - April 23, 2026
- Introduces functionality to ReRun only the metrics creation side of a batch. This will use any updated config and regenerate the metrics based on the existing emissions.

### v0.49.0 - April 20, 2026
- Introduces Priority to the creation of batches. Priority is most impactful for HiL test suites.

### v0.48.3 - April 15, 2026
- Removes the automatic addition of the `resim:metrics2` pool label when a metrics set is specified. This is now handled by the backend.

### v0.48.2 - April 11, 2026

- Fixes a bug where `--metrics-set-name-override` on `test-suites run` would clear the test suite's metrics build ID when `--metrics-build-override` was not also supplied.

### v0.48.1 - April 1, 2026

- Fixes a bug where you can't determine to ignore the metrics set. Adds `--ignore-metrics-set`.

### v0.48.0 - March 27, 2026
- Updates default `--metrics-config-path` to `.resim/metrics/config.resim.yml` to match rest of our tooling.
- Updates `resim logs download` to support new "System Logs" feature. These will be downloaded to a `logs/` directory.

### v0.47.0 - February 25, 2026

- Adds `metrics debug` command for creating debug dashboards. Accepts an emissions file, metrics config, metrics set, and optional templates, then waits for the dashboard to be ready and prints its URL. Supports optional `--branch` flag. Note: debug dashboards are ephemeral and may be cleaned up after 24 hours.

### v0.46.0 - February 23, 2026

- Adds a new `assets` command with full CRUD and lifecycle support: `create`, `list`, `get`, `update`, `revise`, `archive`, `restore`, and `builds` (to list linked builds). Assets are versioned resources that can be linked to builds and follow the same revision model as test suites.
- The `builds` command now supports managing asset links via new `add-assets`, `remove-assets`, and `list-assets` subcommands.
- The `builds create` command now accepts an optional `--assets` flag to link asset revisions at build creation time. Asset references support flexible formats: `name` (latest revision), `name:revision` (pinned), `uuid` (latest revision), or `uuid:revision` (pinned).

### v0.45.0 - February 19, 2026

- Metrics config files now support a `global` section with `skip-if-no-data` setting. When set, `skip-if-no-data` is applied to every metric in that file. The setting is scoped per file, so each config file can have its own global value. Per-metric `skip-if-no-data` values take precedence over the global setting. The `global` section is removed from the merged config before syncing.

### v0.44.0 - February 16, 2026

- The `metrics sync` command and `--sync-metrics-config` flag on `batches create`, `sweeps create`, and `test-suites run` now accept multiple config files via repeated `--metrics-config-path` flags (or comma-separated), with glob pattern support (e.g. `metrics/*.yml`). Files are merged before syncing: topics, metrics, and metrics sets are combined additively with duplicate key detection. All config files must declare the same version or an error is returned.
- The `metrics sync` command now uses `--metrics-config-path` as the primary flag name for consistency with other commands. The previous `--config-path` flag is deprecated but still works.
### v0.43.0 - February 16, 2025

- Adds support for linux-arm64 release targets.

### v0.42.0 - February 5, 2025

- Fixes an error related to custom fields when using the `experiences sync` command

### v0.41.0 - January 12, 2025

- The `experiences sync` command will now sync custom fields defined in your experience config
- Adds `--custom-field` flag to `experiences create` and `experiences update` commands for attaching custom fields to experiences

### v0.40.0 - December 11, 2025

- `workflows runs get` supports a `--slack` flag that provides a slack payload to provide to a webhook for notification from CI

### v0.39.0 - December 1, 2025

- `workflows runs create` supports a `--github` flag to use in CI.

### v0.38.0 - November 25, 2025

- Adds support for markdown output from the `batch get` command.
- Updates the output from the slack output to include Running and Cancelled statuses and hide unnecessary statuses.

### v0.37.0 - November 24, 2025

- Metrics syncing commands such as `metrics sync`, or the `--sync-metrics-config` flag on batch launch, now accept both yaml and yml file extensions. It also will skip uploading templates, if the templates directory is missing.

### v0.36.0 - November 14, 2025

- Adds support for supervising & auto-retrying failed jobs from workflow runs like `batch supervise`. See `workflows runs supervise` for more details.

### v0.35.0 - November 14, 2025

- Adds `config-path` and `templates-path` to the metrics sync command to specify where to find the metrics config and templates files.
- Adds `metrics-config-path` and -metrics-templates-path` to the `batch create` `test-suites run` and `sweeps create` commands to specify where to find the metrics config and templates files.

### v0.34.0 - November 13, 2025

- Adds support for **Workflows** in the ReSim CLI. Workflows are described in more detail in the [ReSim Docs](https://docs.resim.ai/guides/workflows/)
  - `workflows create`: create a workflow with a description and a set of suites using `--suites` or `--suites-file` (array of `{testSuite, enabled}`; `testSuite` may be a name or UUID)
  - `workflows list|get`: list workflows for a project or retrieve a single workflow and its suites
  - `workflows runs create|list|get`: run a workflow with a specific build (supports `--parameter`, `--pool-labels`, `--account`, and `--allowable-failure-percent`), list runs, or get a run’s suite results
  - `workflows update`: update metadata (name/description/ci-link) and reconcile suites to match a full desired list passed via `--suites`/`--suites-file` (adds missing suites, toggles `enabled`, removes suites not present)
- Adds support for rerunning a batch by synchronizing with a test suite, which will add any new tests.

### v0.33.1 - November 5, 2025

- Fixes bug in `batch supervise` where it couldn't handle final batch cleanup before rerunning.

### v0.33.0 - November 3, 2025

- Deprecate `--location` flag in `experiences create` and `experiences update` commands in favor of new `--locations` flag for multi-location experience support

### v0.32.0 - October 24, 2025

- Add a --no-archive flag for experience syncing to keep experiences from being archived if not
  listed in the config.

### v0.31.0 - October 22, 2025

- Fix `--sync-metrics-config` for suites by having it on `suites run` rather than `suites create`

### v0.30.0 - October 16, 2025

- Update the sync metrics config functionality to accept a branch ID to associate
  that config with.
- Update the `batches create`, `sweeps create` and `test-suites create` with an
  optional flag `--sync-metrics-config` to automatically sync the metrics config
  before creating the batch, sweep, or test suite.

### v0.29.0 - October 2, 2025

- Updated the experience syncing functionality to use the released models in the openapi spec for
  syncing. This changes the config to use camelCase rather than snake_case.

### v0.28.1 - September 18, 2025

- Fixes an issue where invalid URLs were constructed from `resim ingest`

### v0.28.0 - September 16, 2025

- Support for experience syncing from a config file using `resim experiences sync ...`. In short, by
  specifying which experiences they want with which tags, systems, and test suites in a yaml file, a
  user can use this command to easily make the required updates so that the backend matches the
  yaml.

### v0.27.1 - September 12, 2025

- Increase debug mode timeout to 30 minutes

### v0.27.0 - September 8, 2025

 - Extends Support for metrics sets to test suite creation and running

### v0.26.0 - August 25, 2025

#### Added

- New `supervise` command for batch monitoring and automatic rerun functionality
  - Automatically monitors batch completion and status
  - Supports configurable rerun attempts with `--max-rerun-attempts` (default: 1)
  - Configurable failure threshold with `--rerun-max-failure-percent` (default: 50.0)
  - Rerun on specific job states with `--rerun-on-states` (e.g., "Error,Warning")
  - Configurable timeout and poll interval for monitoring

### v0.25.0 - August 22, 2025

#### Added

- The `systems create` command now supports creating systems that use `arm64` as the architecture. The default is `amd64`, but `--architecture` can be used to run tests with builds that use `arm64`.

### v0.24.0 - August 21, 2025

- Add support for specifying a metrics set when launching a batch, report, or parameter sweep

### v0.23.2 - August 19, 2025

- Support for "debug mode" for experiences in Multi Container builds. One container/service can be put into debug mode by using the `--container` option to `resim debug`

### v0.23.1 - August 7, 2025

- Don't print env files when creating a multi-container build in `--github` mode. Previously, if you passed an env file via `--env-files` when running `resim builds create`, the client would list the env files in addition to the github output of the form `build_id=<build-id>`. Having these env files printed would interfere with communicating the build id between jobs.

### v0.23.0 - August 7, 2025

- The `resim metrics sync` command now requires the `--project` flag.

### v0.22.0 - July 31, 2025

- Creating builds via build spec now uploads services for all profiles by default. Previously only services without a profile were selected. A limited selection of profiles can be uploaded with `resim builds create ... --build-spec <path> --compose-profiles profile1,...` if desired.

### v0.21.0 - July 4, 2025

- Add support for rerunning only the batch metrics phase of a test batch via `resim batches rerun --batch-id <> `

### v0.20.0 - June 24, 2025

- Add support for multiple locations being assigned to each experience, via `resim experiences create ... --locations "<s3://...>,<s3://...>,..."`

### v0.19.0 - June 17, 2025

- Add support for rerunning a subset of tests within a batch via `resim batches rerun --batch-id <> --test-ids <>...`
- Add support for populating environment variables in docker compose files (builds) via .env files and/or current environment

### v0.18.0 - June 3, 2025

- Add support for archiving and restoring experiences and test suites
- Add support for profiles and environment variables for experiences. See [our docs](https://docs.resim.ai/core-concepts/#experience) for more details

### v0.17.0 - May 14, 2025

- Add support for re-ingesting existing logs with the `--reingest` flag.
- Add support for defining an experience build as [compose files](https://docs.docker.com/reference/compose-file/) instead of by image URI. This feature is currently highly experimental.

### v0.16.1 - April 23, 2025

- Tweaks to the messages printed during debug mode operation

### v0.16.0 - April 22, 2025

- The new `debug` command takes an experience name or ID and a build ID or batch name or ID and launches an interactive session, running your build image with the experience data available in `/tmp/resim/inputs`. See the [docs](https://docs.resim.ai/guides/debug) for more information.

### v0.15.0 - April 10, 2025

- Build create/update now accepts a `--name` flag to set the build's name. If `--name` is not provided but `--description` is, the description value will be used for the build's name (matching current behavior). The `--description` flag is used to set the build's description when provided alongside `--name`. In a future release, `--name` will become a required parameter and `--description` will no longer be used to set the build's name, but will instead only be used to set its description.

### v0.14.0 - April 8 2025

#### Changed

- It is now possible to pass `pool-labels` to the `resim ingest` command to support log ingestion via the ReSim agent.

### v0.13.0 - April 7 2025

#### Added

- The `logs download` command now supports downloading a single log by providing the log name.

#### Changed

- The `logs` commands now support batch logs.

### v0.12.0 - March 25 2025

#### Added

- A new `metrics sync` command has been added, for syncing your metrics configuration with ReSim. This command is for
  our next version of metrics management, and is currently unused.

### v0.11.0 - March 20 2025

#### Added

- A `sweeps cancel` command enables the cancellation of parameter sweeps.

#### Changed

- The `resim ingest` command now supports ingesting multiple logs at the same time, either via a `--log` repeated flag, or `--config-file` using a yaml file. For more information see the [ReSim docs](https://docs.resim.ai/guides/log-ingest)

### v0.10.0 - March 14 2025

#### Added

- A new `download` subcommand has been added to the `logs` command. This allows you to download logs for a given job from the ReSim platform to your local machine.

### v0.9.0 - March 13 2025

#### Changed

- The `resim ingest` command now supports using a custom log ingestion build ID, to allow you to preprocess a log. It can be run with `--build-id`. This is mutually exclusive with the `--branch` and `--version` flags.

### v0.8.0 - March 12 2025

#### Added

- A new `ingest` command now supports ingesting existing logs -- from field testing, for example -- into the ReSim platform and running metrics on them. It works by importing a log with a given name and cloud storage location then running metrics on it. For more information see the [ReSim docs](https://docs.resim.ai/guides/log-ingest) for more details.
- The test suite run command now supports a `--metrics-build-override` flag to allow you to take advantage of the test suite grouping, but test out a new metrics build.

### v0.7.0 - February 26 2025

#### Changed

- The `suites run` and `batches create` commands now support using a separate delimiter for parameters: e.g. "key=value" to support cases where a colon is a natural part of the key e.g. `namespace::param=value`

### v0.6.0 - February 19 2025

#### Added

- The test suite `revise` command now supports the `--show-on-summary` flag, which can be used to specify whether the latest results of a test suite should be displayed on the overview dashboard.

### v0.5.0 - February 18 2025

#### Added

- The ReSim Platform now supports container timeouts, which can be set when creating or updating an experience. The intention is to allow users to specify a timeout for the container that is running the experience. If the container runs longer than this, it will be terminated.
- The ReSim CLI now supports updating experiences via `experiences update`. An experience can be updated with a new name, description, location, and container timeout.

### v0.4.1 - February 13 2025

#### Added

- The ReSim CLI now shows help when no subcommands are provided.

#### Fixed

- The CLI no longer fails to select a new project if the config file is present.

### v0.4.0 - January 24 2025

#### Added

- The ReSim CLI now supports updating builds via `builds update`. A build can be updated with a new branch ID and a new description. The version and image must be static.

### v0.3.11 - December 10 2024

#### Added

- The ReSim CLI now supports an allowable failure percent for batches and test suites (`--allowable-failure-percent`). This is a percentage (0-100) that determines the maximum percentage of tests that can have an execution error and have aggregate metrics be computed and consider the batch successfully completed. If not supplied, ReSim defaults to 0, which means that the batch will only be considered successful if all tests complete successfully.

### v0.3.10 - November 26 2024

#### Added

- The ReSim CLI now supports specifying a batch name when running test suites or ad-hoc batches (via `--batch-name`).

#### Changed

- The default behavior for systems and projects is not deletion, but archival, so the CLI has been updated to reflect this.

### v0.3.9 - October 30 2024

#### Added

- The ReSim CLI now supports outputting a Slack Webhook payload from the `batch get` command. Providing
  the `--slack` flag will replace the current JSON output with a formatted payload.

### v0.3.8 - October 4 2024

#### Added

- The ReSim CLI now supports using specific `pool labels` for creating batches, and running test suites and parameter sweeps. Supplying a pool label forces the ReSim Orchestrator to run that batch using an external runner that is compatible with this label combination.
- The ReSim CLI now supports creation of test suites that use the 'show on summary' flag, which enables the latest test suite and its reports to be viewed on an overview dashboard on the ReSim Web App.
- The ReSim CLI now supports updating systems by making changes to the resource requirements.

### v0.3.7 - August 7 2024

### Changed

- For the first authentication, the returned token doesn't have any permissions assigned because the server-side assignment is performed asynchronously. The CLI will now check whether the token has any permissions and retry once if there are none present.

### v0.3.6 - July 26 2024

#### Added

- The ReSim CLI now supports username and password authentication. Set `RESIM_USERNAME` and `RESIM_PASSWORD` in your environment, for example in your CI workflow's variables, to use this authentication method. If you have an existing client ID and client secret, you can continue to use those for authentication (provided as `RESIM_CLIENT_ID` and `RESIM_CLIENT_SECRET`).

### v0.3.5 - July 16 2024

#### Added

- The ReSim CLI now supports the creation of a `test suite report`, which is an evaluation workflow that
  generates a report (a set of metrics) on the performance of a given branch against that test suite.
- A report can be triggered via:

```shell
resim reports create --name "my-report" --test-suite "Nightly Regression" --branch "main" --length "4w" --metrics-build-id <UUID>
```

which will generate a report using the supplied metrics build (which must be capable of generating a report).

- Other available report commands are similar to batches: `get`, `wait`, `logs`.
- For full details of how reports work and how to generate a report, please read the main ReSim [docs](https://docs.resim.ai)
- When creating a batch, sweep, or report additional environment information will be included to describe
  where it was created from (GitHub, Gitlab, local, etc.)

#### Changed

- Any historic use of 'job' has been replaced with 'test', which is the more accurate external-facing term for the elements of a test batch.

### v0.3.4 - June 13 2024

#### Added

- The ReSim CLI now supports deleting a system.

### v0.3.3 - June 3 2024

#### Changed

- Experience location validation updated to support non-S3 experience locations.

### v0.3.2 - May 23 2024

#### Changed

- Fixes a small bug where CI/CD environment variable are not successfully retrieved.
- "main" branches are created with a specific MAIN type.

### v0.3.1 - May 23 2024

#### Added

- The ReSim CLI now supports extracting a CI/CD username into an associated account field, in
  order to associate users and batches that have been kicked-off via a machine token. This is
  supported automatically for batches created within GitHub and GitLab right now, but is
  available manually with other platforms via the `--account` flag.
- The ReSim CLI now has full support for creating and managing **test suites** :rocket:

  - A Test Suite, described in detail at [ReSim Docs](https://docs.resim.ai), provides a way to
    specify a set of experiences and a metrics build that you intend as a repeatedly used test
    for a particular system, e.g. CI Smoke Tests. Then, for a build of that system, one simply
    needs to run the test suite to get the results, rather than specifying the experiences each
    time.

  This also has the benefit of decoupling the definition of a regular set of tests from its
  running. As such, test suites are inherently versioned: updating the name, experiences, or
  metrics build creates a new revision. One can `run` a test suite at its latest revision or
  a specific revision.

  - A test suite can be created within the CLI as follows:

  ```shell
    resim suites create --project "autonomy-stack" --name "smoke tests" \
    --description "The set of smoke tests for my system" \
    --system "Perception" \
    --metrics-build "<metrics-build-id>" \
    --experiences "experience1, experience2, ..."
  ```

  - One can list the test suites: `resim suites list --project "autonomy-stack"` and get a single
    test suite, a specific revision, or all revisions with `resim suites get`
  - A revision can be created with `resim suites revise`, which takes the same parameters as creation
  - Finally, a test suite can be run with `resim suites run --suite "smoke tests" --build <build-id>`

### v0.3.0 - April 10 2024

#### Added

- The ReSim CLI now has full support for creating and managing **systems** :rocket:

  - A System, described in detail at [ReSim Docs](https://docs.resim.ai), provides a way to
    categorize builds based on what subsystem or testing style they may be e.g. perception
    log replay, localization closed loop, full-stack. Eeach build belongs to a given
    system and systems define the resource requirements needed to run that particular
    build.

  In addition, users are encouraged to explicitly label _experiences_ and _metrics builds_
  as compatible with a given system, which enables the ReSim platform to validate test
  batches before they run. For maximum flexibility in experiences and metrics builds, we
  enable them to be registered against many systems.

  - A system can be created within the CLI as follows:

  ```shell
    resim systems create --project "autonomy-stack" --name "perception" \
    --description "The perception subsystem of our autonomy stack" \
    --build-vcpus 4 --build-memory-mib 16384 --build-gpus 0
  ```

  - Build creation now **requires** a `--system "my-system"` flag.
  - One can list the builds for that system: `resim systems builds --project "autonomy-stack" --system "my-system"`
  - One can similarly list the experiences or metrics builds compatible with that system:

  ```shell
    resim systems experiences --project "autonomy-stack" --system "my-system"
    resim systems metrics-builds --project "autonomy-stack" --system "my-system"
  ```

  - When creating a new experience or metrics build, one can pass a `--systems "my-first-system", "my-second-system"`
    flag to express compatibility. For ad-hoc additions, removes, we offer `resim experiences add-system`
    and `resim experiences remove-system`.
  - In future releases, `resim batches create` will validate compatibility of the test batch you intend to create.

- Cancellation - we introduce a cancel command which cancels a batch. Cancellation impacts any queued tests and lets actively running tests finish.

### v0.2.1 - March 26 2024

#### Added

- GovCloud mode - configure the CLI to work with our GovCloud environment by running `resim govcloud enable` or setting `RESIM_GOVCLOUD=true` in your environment.

### v0.2.0 - March 19 2024

#### Changed

- All ReSim Resources: experiences, experience tags, parameter sweeps, metrics builds will now live under the projects umbrella. This means that creating any resources via the CLI requires a project flag. The easiest way to achieve this is to select your expected projected using the `select project foo` feature.

### v0.1.31 - March 14 2024

#### Added

- Allowed the ability to persist project selection with `select project foo`. If set via this method, `--project` will no longer be a required flag for other commands.
- Added `batch wait` command that will continuously poll (default: 30s) until a batch reaches a final state (success, failure, cancelled, etc)
- Added `batch logs` command to list all logs associated with a batch.

#### Changed

- `project list` will list projects by name. A \* will denote the active project, if set.
- Updated to cobra v1.8.0

### v0.1.30 - February 08 2024

#### Added

- Introduces the ability to specify build parameters when creating batches. For example: `batch create ... --parameter "param1:foo","param2:bar"`. This will pass a `parameters.json` file upon test execution, just as with sweeps.
- The `experience create` command now returns a list of files found in the storage location to help with validation.

#### Changed

- Fixed a bug in the reporting of error messages from commands.

### v0.1.29 - December 21 2023

#### Changed

- The CLI validates image URIs when builds and metrics builds are created.
- Fixed a bug with parsing UUIDs

### v0.1.28 - November 30 2023

#### Changed

- Fixed a bug in the handling of invalid/expired cached tokens.

### v0.1.27 - November 29 2023

#### Added

- The CLI now enables the creation, listing, and getting of parameter sweeps. Parameter sweeps enable one to pass specific values to a build to, for example, search for an optimal setting for a particular component. A parameter sweep can be created like a batch, but with the addition of either:
  - A `parameter-name` and `parameter-values` flag pair that enable a single dimension sweep with a comma separated list of values for the named parameter
  - A `grid-search-config` file can be passed, as a json list: `[{"name" : "param", "values" : [ "value1", "value2" ]}, ...]` for example. This can create a multi-dimensional grid search.

### v0.1.26 - October 26 2023

#### Added

- The CLI will now prompt for interactive login if a client ID and secret are not provided.
- The `experience-tags` command now has a `list` subcommand.

#### Changed

- The `experiences create` command now accepts an (optional) `launch-profile` parameter to explicitly select a launch profile

### v0.1.23 - September 29 2023

#### Added

- The `experiences` command now has:

  - `tag` and `untag` subcommands for tagging and untagging experiences
  - A `list` subcommand for listing experiences

- There is a new `experience-tags` command with the following subcommands:
  - `create`
  - `list-experiences` for listing the experiences with a given tag

#### Changed

- The `batch create` subcommand now supports specifying experiences and experience tags by name or ID, using the new `--experiences` and `--experience-tags` flags. (The existing flags are still supported.)

### v0.1.22 - September 19 2023

#### Added

- Metrics builds can now be created and listed with `metrics-build create/list` (ordered by recency)
- The batch `create` subcommand now has an optional `--metrics-build-id` flag, used to specify a metrics build to run as part of the batch.

#### Changed

- Any list commands will now, by default, order by recency, listing newest items first
- Commands that accept a `--branch` flag can now be passed either a branch name or ID

### v0.1.21 - September 7 2023

#### Added

- The batch `create` subcommand now has an optional `--github` flag. Passing this flag causes the batch ID to be output in a form suitable for use in scripts and pipelines, e.g. in GitHub Actions

### v0.1.20 - September 1 2023

#### Added

- The builds, branches and projects commands now have a `list` subcommand

#### Changed

- Help output for commands now distinguishes between required and optional flags
- Commands that accept a `--project` flag can now be passed either a project name or ID
