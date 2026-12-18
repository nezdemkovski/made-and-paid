# Publishing a release

1. Wait for CI to pass on the current tip of `main`.
2. Preview the changes since the last stable tag with `git cliff --unreleased`.
   [git-cliff](../../cliff.toml) includes direct pushes to `main`.
3. Tag that commit with the next stable version and push the tag, for example
   `git tag v1.2.3 && git push origin v1.2.3`. Keep `main` at that commit until
   the release checks finish.

**Release** verifies the commit and its CI result. It strips the leading `v` from
the tag and uses the version for the Docker image and both Helm version fields.
Leave [Chart.yaml](../../charts/made-and-paid/Chart.yaml) unchanged.

The workflow publishes Docker and Helm to GHCR, updates `latest` and creates a GitHub
Release. You can edit the notes under **Releases**. Rerunning the release job preserves
manual edits. Railway deployment remains separate.
