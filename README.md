# vesper-demo

A live demo of [Vesper](https://github.com/eventide-oss/vesper): every pull
request of this repository gets its own preview environment, on a small
k3s server, and Vesper comments its URL on the pull request.

Each preview is a stack of three components, as of Vesper v0.3:

- [`web/`](web): the page, served by nginx, which shows the pull request
  and commit it runs and passes `/api/` to the api. It gets the URL of the
  preview.
- [`api/`](api): a small Go service that reaches the database by its name,
  `postgres`, with a password Vesper generates for each preview, and counts
  the visits of the page.
- `postgres`: the official `postgres:17.2` image, not built here.
- [`.github/workflows/preview.yml`](.github/workflows/preview.yml): builds
  the web and api images of each pull request and pushes them to GHCR,
  tagged `web-pr-<number>-<head commit>` and `api-pr-<number>-<head commit>`.
- On the cluster, a `PreviewSource` allows this repository and describes
  the stack; the GitHub App
  of Vesper sends its events to `vesper-github`.

Open a pull request to try it. Add the label `no-preview` to stop its
preview.

Apache-2.0.
