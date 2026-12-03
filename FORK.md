# This Fork

A fork of [migadu/alps](https://github.com/migadu/alps) that can have a reverse proxy sign users in ([docs/PROXY_AUTH.md](docs/PROXY_AUTH.md)), and publishes a container image.

| Branch | Holds |
| :--- | :--- |
| `trusted-proxy-oauth` | `upstream/main` and the feature, nothing else, so that it can be offered upstream. |
| `main` | `trusted-proxy-oauth` and the files of the fork: this one, `Dockerfile`, `.dockerignore`, the Release workflow with its script, and `scripts/sync-upstream.sh`. |

Changes to the feature go to `trusted-proxy-oauth` and are merged into `main`, never the other way.

## Taking Upstream's Changes

```
git remote add upstream https://github.com/migadu/alps   # once
git switch main && scripts/sync-upstream.sh
git push origin trusted-proxy-oauth main
```

The script merges `upstream/main` into `trusted-proxy-oauth`, and that into `main`, and builds `frontend/dist` again. It stops at a conflict anywhere else.

## Releasing

Once the Build workflow has passed on the head of `main`, run the Release workflow from `main` with a version such as `v1.2.0-sso.1`: the last upstream release `main` contains, and the number of our release on it. It tags the commit and pushes `ghcr.io/vbargl/alps:1.2.0-sso.1` for `linux/amd64`. The run's summary gives the digest to deploy.

The image runs as a non-root user and reads `/etc/alps/config.toml`.
