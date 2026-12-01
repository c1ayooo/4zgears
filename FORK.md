# 4zrcin fork of 4zgears (chainreactors/sdk)

4zrcin uses this fork of [chainreactors/sdk](https://github.com/chainreactors/sdk)
for the scan node's SDK layer. The module paths stay `github.com/chainreactors/sdk`
and its nested modules `github.com/chainreactors/sdk/{gogo,spray,zombie}`; the
repository root is the root module, and `gogo/`, `spray/`, `zombie/` each carry
their own `go.mod` (`proton/` is part of the root module).

The engine (`cyber-harness`) and the shell (`4zrcin`) consume the maintained
branch through one `replace` per module, pinned at a commit of this repository:

```
github.com/chainreactors/sdk        => github.com/c1ayooo/4zgears        <pseudo-version>
github.com/chainreactors/sdk/gogo   => github.com/c1ayooo/4zgears/gogo   <pseudo-version>
github.com/chainreactors/sdk/spray  => github.com/c1ayooo/4zgears/spray  <pseudo-version>
github.com/chainreactors/sdk/zombie => github.com/c1ayooo/4zgears/zombie <pseudo-version>
```

One commit gives four module pseudo-versions; a pin bump changes all of them at
once.

## Remotes and branches

| Remote | Branch | Role |
|---|---|---|
| `upstream` | `master` | Upstream source: https://github.com/chainreactors/sdk |
| `origin` | `master` | Mirror branch: https://github.com/c1ayooo/4zgears |
| `origin` | `4z/additions` | Maintained 4zrcin fork |

`origin/master` is the mirror branch (`0071650ff1be30541ac76057229507f6dead092d`) and
must never be modified; all new fork work lands on `4z/additions`. It is **not
byte-identical to upstream**: upstream's default branch (`chainreactors/sdk`
`master`) is `dcad8620f5e9a5b47a477e4346b23816b93e848e` (checked 2026-12-01), and
`origin/master` is that commit plus five fork commits that predate the
maintenance branch:

| Commit | Content |
|---|---|
| `6d95d1b` | `fingers/additions.go` (+24) and `neutron/additions.go` (+36): `RemoveFingers`/`RemovePocs`, the runtime removal APIs the rule brick calls |
| `b005be7`, `c7622ba`, `0071650` | `README.md` (docs) and a new `AGENTS.md` describing the fork |
| `d5129d2` | merge of the above |

Those patches are frozen with the mirror; the maintained branch is cut from
them. New work does not touch `origin/master`, so a future sync replays these
commits onto the upstream base rather than editing the mirror.

The maintained branch is cut from `origin/master` (`0071650`) and carries four
merge chains, one per nested module:

| Module | Chain | Tickets |
|---|---|---|
| `gogo/` | `feat/37-01-gogo-reapply` → `feat/37-03-gogo-reapply-neutron` → `feat/37-11b-gogo-extract` | 01, 03, 11b, 26 |
| `spray/` | `feat/37-04-spray-finger-override` → `feat/37-05-spray-poc-source` → `feat/37-08-spray-layers` | 04, 05, 08 |
| `zombie/` | `feat/37-06-zombie-sources` → `feat/37-09-zombie-layers` | 06, 09 |
| `proton/` (root module) | `feat/37-11-proton-layers` | 11a |

The four merges are `bad430f` (gogo), `ccb0ba7` (zombie), `9230a9b` (spray) and
`ecef0fd` (proton); `b672943` adds the 26 fixes on top.

## Sync upstream

Fetch the mirror and upstream separately, then rebase the maintained branch
onto the upstream commit 4zrcin wants to pin:

```sh
git remote add upstream https://github.com/chainreactors/sdk   # once
git fetch origin
git fetch upstream
git rev-list --left-right --count upstream/master...origin/4z/additions
git worktree add -b chore/4zgears-sync ../4zgears-sync origin/4z/additions
git -C ../4zgears-sync rebase upstream/master
```

Run the tests below on the rebased branch — the root module and each of the
three nested modules separately, since `go test ./...` at the root does not
reach them. The rebase replays the five pre-existing fork commits listed above
along with the four chains; keep them (the brick depends on `RemoveFingers`,
`RemovePocs` and the fork's `AGENTS.md`/`README.md`). Publish the result as a
fast-forward of `origin/4z/additions`; never force-push `origin/master`. After
publishing, bump the four module pseudo-versions in both `go.mod` files
(cyber-harness and 4zrcin), run `go mod tidy` there, and rebuild both
repositories.

## Local patches

### Registered upstream files by exact path

| Upstream file | Patch | Budget | Reason | Test | Rollback |
| --- | --- | --- | --- | --- | --- |
| `gogo/gogo.go` | `applyInjectedNeutron` computes `templateMap` and `chainExec` before assigning both `pkg.TemplateMap` and `pkg.ChainExec`, the same order as `ReapplyNeutron` in `gogo/additions.go` | 2 added lines | a reader must never see the new template map next to the old chain executor; Init and a runtime reapply have to install the pair the same way | `cd gogo && go test ./...` (`TestReapplyNeutronTakesTheReloadedTemplates`, `TestReapplyNeutronAppliesAnEmptiedSet`); the engine's `tools/scan/engine/hot_poc_test.go` and `hot_proof_test.go` drive the reapply path | restore the interleaved assignment (`pkg.TemplateMap = templateMap` before `pkg.ChainExec = buildChainExecutor(templates)`) |
| `proton/config.go` | `Config.Load` merges the instance template layer over the loaded templates (`mergeInstanceTemplates(tmpls, c.Categories, execOpts)`) before the CLI tag/id filters | 1 added line | the proton CLI reads these templates on every call; without the merge, instances added by the rule brick are invisible and a removed one never restores | engine lane: `go test ./tools/proton -run 'TestE2E_ProtonInstance|TestE2E_ProtonTemplatePathPerCall' -count=1`; the spray `hot_spray_resources_test.go` drives the found_keys path | delete the merge line; instance templates/filters disappear and the CLI reads only the resource bytes |

### Registered manifests

| File | Change | Reason | Test | Rollback |
| --- | --- | --- | --- | --- |
| `spray/go.mod`, `spray/go.sum` | require/replace `github.com/chainreactors/spray` → `github.com/c1ayooo/spray v1.3.3-0.20261130221056-fb0d49ec545d` (the fork's `4z/additions`) | the SDK wrapper has to build against the fork's instance layers | `cd spray && go test ./...` | restore the upstream module version and delete the replace lines |
| `zombie/go.mod`, `zombie/go.sum` | require/replace `github.com/chainreactors/zombie` → `github.com/c1ayooo/zombie v1.3.1-0.20261130224702-61468c33c634` (the fork's `4z/additions`) | same | `cd zombie && go test ./...` | same |

### Registered upstream files on the mirror branch (frozen, not in 4z/additions)

These patches pre-date the maintenance branch and sit on `origin/master`; they
are recorded here for completeness. The mirror branch is never modified, so
"rollback" here means a future sync moving the additions to a fork-owned file,
not editing `origin/master`.

| Upstream file | Patch | Budget | Reason | Test | Rollback |
| --- | --- | --- | --- | --- | --- |
| `fingers/additions.go` | `RemoveFingers(names ...string)` drops fingerprints from the engine configuration; `Reload` applies it (`6d95d1b`) | 24 added lines (over the 20-line budget; frozen with the mirror) | the rule brick removes an instance fingerprint by name without rebuilding the engine itself | root `go test ./...` (`fingers`); the engine's `exts/4zrules` tests drive it through the brick | move the method to a fork-owned file on a future sync; `origin/master` is not edited |
| `neutron/additions.go` | `RemovePocs(ids ...string)` drops templates from the running set and the configuration without recompiling; an empty-but-non-nil set is kept so `AddPocs` does not reload everything (`6d95d1b`) | 36 added lines (over the 20-line budget; frozen with the mirror) | the rule brick removes or rewrites an instance POC by id | root `go test ./...` (`neutron`); the engine's `exts/4zrules` and `tools/scan/engine/hot_poc_test.go` drive it | same |
| `README.md` | the fork's description of its place in 4zrcin and its relationship to templates | docs (no budget) | fork documentation | — | — |

### Nested module pins

The three nested modules pin the library forks' final `4z/additions` heads
(the heads after the library review remediation, tickets 24/31/33):

- `spray/go.mod` → `github.com/c1ayooo/spray` `v1.3.3-0.20261201010828-4643f0fa8078` (commit `4643f0fa8078`)
- `zombie/go.mod` → `github.com/c1ayooo/zombie` `v1.3.1-0.20261201010839-f693ef667653` (commit `f693ef667653`)
- `gogo/go.mod` → `github.com/c1ayooo/gogo/v2` `v2.15.1-0.20261201010853-1d3236903308` (commit `1d3236903308`), with `replace github.com/chainreactors/gogo/v2 => github.com/c1ayooo/gogo/v2 <same>`

Each nested module's own `go test ./...` runs against its pinned fork. The
root module is `github.com/chainreactors/sdk`; its `chainreactors/proton`
dependency stays at its current version (`v0.3.3-0.20260707162538-471f99ea6131`).
The engine and the shell pin this repository at one commit per module.

### Fork-owned files

`gogo/`:

- `gogo/additions.go` — the typed handoff methods `ReapplyFingers`,
  `ReapplyNeutron` and `LoadExtractors`.
- `gogo/additions_test.go` — pins the reload handoff, the emptied POC set and
  the emptied fingerprint set.

`spray/`:

- `spray/fingers_source.go` — `InstallFingerSource`: registers the sdk fingers
  container as the live source so the `spray` pseudo-command matches the
  injected instance fingerprints.
- `spray/pocs_source.go` — `InstallPocSource`: registers the sdk neutron
  engine's template getter so `spray --poc` runs the instance POCs.

`zombie/`:

- `zombie/additions.go` — `InstallLiveSources` (the sdk fingers/neutron
  engines as the library's live sources) and `ReloadRules(ctx)`, the typed
  entry point the rule brick calls instead of the library's loader.
- `zombie/reload_test.go` — pins the typed reload, the error pass-through and
  the cancelled-context behavior.

`proton/` (root module):

- `proton/additions.go` — the instance template layer
  (`AddInstanceTemplate` / `RemoveInstanceTemplate` /
  `SetInstanceTemplates` / `InstanceTemplates`), the extension and directory
  filter layers (`AddInstanceFilterExt` / `RemoveInstanceFilterExt` /
  `SetInstanceFilterExts` / `InstanceFilterExts`, and the same for
  `…FilterDir`), and `ApplyFileFilters(provider)`, which merges the resource
  keys with the instance filters and calls `file.SetFilters`.
- `proton/additions_test.go` — the layer cover/restore/reload tests and the
  `ApplyFileFilters` wiring tests.

`root module, mirror branch only` (pre-date `4z/additions`; the upstream files
they patch are in the frozen table above):

- `AGENTS.md` — the fork's own description; it does not exist upstream.
- `fingers/additions_test.go` — pins `RemoveFingers` (configuration drop,
  reload applies it, unknown name is not an error).
- `neutron/additions_test.go` — pins `RemovePocs` (running set and
  configuration drop, empty-but-non-nil set, unknown id is not an error).

## Tests

```sh
go test ./...            # root module (proton/ etc.)
(cd gogo && go test ./...)
(cd spray && go test ./...)
(cd zombie && go test ./...)
```

State at the current branch tip (2026-12-01): all four commands pass. The root
command does not include the nested modules; run all four. The engine-side
proof tests that consume this fork live in cyber-harness under
`tools/proton/`, `tools/scan/engine/` (`hot_*_test.go`) and `exts/4zrules/`.

## Build

```sh
go build ./...           # root
(cd gogo && go build ./...)
(cd spray && go build ./...)
(cd zombie && go build ./...)
```

The engine and the shell build the four modules through their `replace`
directives.

## Rule

- Fork = upstream plus pure additions. Logic lives in fork-owned new files;
  an upstream file may carry a registered hook only: at most 20 added lines per
  file, listed by exact path above (tests, docs and manifests are registered
  without a budget). The two frozen `fingers/`/`neutron/` hooks predate the
  budget and are recorded in the frozen table; do not add to them.
- Never modify the mirror branch (`origin/master`); all work lands on
  `4z/additions`.
- Keep the exported surface additive: new files may export new types and
  functions; upstream declarations are not changed or removed.
- The root module and the nested modules are separate Go modules; run the
  affected module's tests before pushing, and the four commands above before a
  pin bump.
- Before pushing, compare the result with the recorded state; anything new is a
  regression.
