# Badges

This page shows how to put a coverage badge in your README.

The [publish action](insights.md) keeps the default branch's badge on the data branch:

```markdown
![Coverage](https://raw.githubusercontent.com/OWNER/REPO/coverlint/coverage.svg)
```

The badge shows the weighted score rounded down to a whole percent: bright green from 90, green from 80, yellow-green from 70, yellow from 60, orange from 50, and red below. For [shields.io](https://shields.io) styling, use `coverage.json`:

```markdown
![Coverage](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/OWNER/REPO/coverlint/coverage.json)
```

With the [coverage report](insights.md#the-coverage-report) on, link the badge to `https://github.com/OWNER/REPO/blob/coverlint/README.md`.

Without the publish action, store the `badge-svg` or `badge-json` output of a passing push to your default branch.

## Branch badges

The publish action also keeps a badge for each branch it records, once a push to that branch passes its checks, at `branches/<directory>/coverage.svg` and `coverage.json`. The directory keeps ASCII letters, digits, `-`, `_`, and each `.` that is not first, last, or after another `.`, and writes every other byte as `~` and two uppercase hex digits, so `release/1.x` becomes `release~2F1.x`:

```markdown
![Coverage](https://raw.githubusercontent.com/OWNER/REPO/coverlint/branches/release~2F1.x/coverage.svg)
```

Branch badges need the publish action at v1.6.0 or later and `record: true` on pushes to that branch. A deleted branch's badge is removed on the next push to the default branch.
