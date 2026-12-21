# Release v0.6.10

Status: Pending release.

## example-agent v0.6.10

Changes since example-agent v0.6.0.

### Changes

- Built against Commander framework and providers v0.11.6. The demo and
  integration stack and the mission examples use Commander v0.11.6.
- The agent reports its release version. Release builds stamp the tag into the
  native executables and the Docker image, which send it when they register
  with Commander; Admin shows it in the agent snapshot's **Version** field.
  `commander-example-agent --version` prints the same tag, and the release's
  `agent.yaml` and the image's `org.opencontainers.image.version` label carry
  it. Unstamped local builds report an empty version.

### Release process

- Version tags are the only version source. Every push to `main` is tagged
  with the next patch version, and releases run on the version tag.
- **Make release** has a single optional `version` input; left empty, it
  releases the newest tag plus one patch. Enter a new `vMAJOR.MINOR.PATCH` for
  a minor or major release, or an existing tag to rerun it. A new release is
  prepared from `docs/releases/next.md`, committed and tagged on `main`.
- The GitHub release description comes from the version's release note
  instead of generated notes.
- The release actions live in the repository under `.github/actions`. The
  `release-version` action blocks a release whose note is missing, whose
  version is written outside `docs/releases/`, or whose executables,
  `agent.yaml` or image label disagree with the tag.

### Upgrade

Redeploy the new image or restart the agent with the new executable. Use
Commander v0.9.0 or later.
