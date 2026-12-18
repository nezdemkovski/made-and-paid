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
manual edits.

## Railway production

To enable deployment, create a Railway project token scoped to the production environment.
Save it as the `RAILWAY_TOKEN` secret in the GitHub `production` environment and set the
repository variable `RAILWAY_DEPLOY_ENABLED` to `true`. Restrict the environment to the
`main` branch and release tags matching `v*.*.*`.

After GitHub Release succeeds, the workflow checks that `latest` matches the published
digest. It deploys `web` first so migrations and the health check finish before `worker`,
`scheduler` and `reverb` start updating. Each deployment must succeed with that digest.
A failed deployment stops the rollout. Already updated services keep running.

To retry the current image manually, run **Deploy to Railway** from `main`. Select
**Apply .railway configuration before deploying** only for infrastructure changes.
