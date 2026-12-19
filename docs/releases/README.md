# Releases

| Version | Notes |
| --- | --- |
| [v0.7.0](note-v0.7.0.md) | Pending release. Commander v0.9.2 and release version reporting. |

Earlier versions: [GitHub release history](https://github.com/defos-ai/commander-example-agent/releases)

## Publish

Commit `note-<version>.md` with a `## example-agent <version>` section and
link it in the table above. The workflow uses that section as the GitHub
release description.

Run **Make release** on the default branch and enter an unused agent version
in `vMAJOR.MINOR.PATCH` form. That input is the only source of the version:
the workflow stamps it into the executables, the image and `agent.yaml`, and
[release-version.sh](../../.github/scripts/release-version.sh) fails the
release if the version is written anywhere outside `docs/releases/` or if an
asset disagrees with it. Agent and Commander versions are independent.

```sh
gh workflow run make-release.yml --ref main -f version=vX.Y.Z
```

If a run fails, rerun its failed jobs. A draft retry uses the notes from
the same commit.
