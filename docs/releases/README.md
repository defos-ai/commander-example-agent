# Releases

| Version | Notes |
| --- | --- |
| [v0.7.0](note-v0.7.0.md) | Pending release. Commander v0.9.2 and release version reporting. |

Earlier versions: [GitHub release history](https://github.com/defos-ai/commander-example-agent/releases)

## Publish

Commit `note-<version>.md` with a `## example-agent <version>` section and
link it in the table above. The workflow uses that section as the GitHub
release description.

Every push to `main` is tagged with the next patch version. To publish one,
commit its `note-<version>.md` first: write the note for the next patch so the
push that adds it receives that tag. Then run **Make release** from `main`; its
only input, `version`, defaults to `latest`, the newest tag. Enter a new
`vMAJOR.MINOR.PATCH` instead for a minor or major release; the workflow tags
`main` with it first. The release runs on the version tag, stamps the
executables, the image and `agent.yaml`, and
the [release-version](https://github.com/defos-ai/gh-actions) action blocks it if the
note is missing, the version is written outside `docs/releases/`, or an asset
disagrees. Agent and Commander versions are independent.

```sh
gh workflow run make-release.yml --ref main
```

If a run fails, rerun its failed jobs. A draft retry uses the notes from
the same commit.
