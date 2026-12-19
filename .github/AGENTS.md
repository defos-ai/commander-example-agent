# Working on release tooling and CI

Follow the root `AGENTS.md`. Keep reusable release jobs and their safeguards intact.

## Manifest generation

- `scripts/release.go` derives `commander-<AgentType>` package names from the
  repository owner and the literal `AgentType` in `../agent.go`.
- Render/validate YAML through `framework/agent/manifest.Render`, supplying the
  version, computed checksums of all six native binaries and the pushed Docker
  image digest. Do not add a local template or `--template` flag, hand-maintained
  checksums or moving image tag.
- Retain the comment-only root `agent.yaml.tmpl` marker for the released v0.2.0
  builder's package checks. The generated manifest contains delivery assets and
  static responsibilities/action descriptions and optional dependency declarations,
  never host commands, privileges, networks or secrets.
- Read the module path from `go.mod` for the temporary Go metadata exporter.
  Export only static names/descriptions/dependencies with bounded output and an
  environment excluding release/model tokens. Keep the four-field `metadata` command stable;
  only `manifest` reads exported descriptions.
- Share `Dependencies()` with runtime registration. Keep it empty when no external
  software is needed; declarations do not install prerequisites or establish readiness.
- `go mod tidy` skips this hidden directory. Restore renderer dependencies with
  `go get github.com/defos-ai/commander/framework/agent/manifest@v0.9.2` and explicitly
  test/vet `.github/scripts` and `.github/tests` from the repository root.

## Release workflow

- Version tags are the only version source. [bump-version.yml](workflows/bump-version.yml)
  tags every push to `main` with the next patch version through
  the [version-tags](actions/version-tags) action; never create, move or delete
  version tags by hand.
- `make-release.yml` has one input, `version`, defaulting to `next` (the
  newest version tag plus one patch). Run from `main` with a new version, its
  `resolve` job prepares the release (`docs/releases/next.md` becomes the
  version's note, internal Go requirements become the version), has GitHub
  commit it on top of the starting `main` commit, tags that commit and
  dispatches the release on the tag; `latest` or an existing tag reruns a
  tagged release. The release itself runs only on the tag: `prepare` starts
  with the `Verify release tag` step, every other job depends on `prepare`,
  and every checkout uses `github.sha`. Commander's builder validates this shape and
  dispatches releases directly on the tag; never bypass preparation through
  conditions or ignored errors.
- Run `test.yml` (unit then integration), `build-binaries.yml` (native test/build/
  help on six platforms), then `push.yml`. Build/push remain reusable-only.
- `build-binaries.yml` stamps native binaries and `push.yml` passes `VERSION`
  as the Docker build argument, both via
  `-X github.com/defos-ai/commander-example-agent.Version`, and sets the OCI
  source, revision and version labels. Local builds and scripts never stamp a
  version. The [release-version](actions/release-version) action blocks a release without its release note, with a version
  default in a workflow, with the version written outside `docs/releases/`,
  with an unbumped requirement on the repository's own Go modules or a
  module tag on another commit, or whose executable `--version`, `agent.yaml` or image label
  disagrees.
- Write release notes in `docs/releases/next.md` with `vNEXT` for the version;
  Make release turns it into `docs/releases/note-<version>.md`. `push.yml` uses
  its `## example-agent <version>` section as the GitHub release description; see
  [docs/releases/AGENTS.md](../docs/releases/AGENTS.md).
- Publish with `GITHUB_TOKEN`. Push the image under a run-specific build tag,
  generate its digest-pinned manifest, attach binaries/manifest/LICENSE to a draft,
  then assign the version image tag and publish. Only complete publication may
  trigger `push-stable.yml` to promote Docker `stable` and GitHub `Latest`.
- Serialize releases separately from test concurrency. Existing Git tags must
  match the tested SHA; reject an existing Docker version tag before reserving
  a release. Never overwrite published versions/assets. Retries reuse identical
  draft assets and reject differing bytes. Retry failed jobs in the same run so
  binaries and image digest remain paired. Reject backward stable/latest moves.

## Test-stack boundary

- CI unit checks gate Docker integration. Keep fixtures and test-only services in
  `composes/compose.test.yaml`, not the demo Compose file. Use a dedicated stack;
  `framework/testing/missiontest` cancels only operations created by its driver and
  waits for saved task outcomes and matching agent work. Do not use global cleanup.
- Always tear down test containers and volumes, including on failure; keep
  failure logs free of secrets. The exact local workflow is in
  [../tests/AGENTS.md](../tests/AGENTS.md).
