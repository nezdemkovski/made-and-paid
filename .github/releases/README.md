# Publishing a release

1. Set `version` and `appVersion` in [Chart.yaml](../../charts/made-and-paid/Chart.yaml)
   to the same stable version. Wait for CI on `main`.
2. Review the [1.0.0 notes](v1.0.0.md) for the first release. For later versions, preview
   the notes with `git cliff --unreleased`. [git-cliff](../../cliff.toml) groups commits
   since the previous stable tag, including direct pushes to `main`.
3. Push the matching tag, such as `v1.2.3`, at the tip of `main`. Keep `main` at that
   commit until the release checks finish.

**Release** verifies that the latest push to `main` passed CI at the tagged commit.
If you tagged early, rerun **Release** once CI passes.

The workflow publishes Docker and Helm to GHCR, updates `latest` and creates a GitHub
Release. You can edit the notes under **Releases**. Rerunning the release job preserves
manual edits. Railway deployment remains separate.
