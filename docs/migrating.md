# Migrating from Codecov or Coveralls

This page compares Coverlint with a hosted coverage service and shows how to replace its upload step.

|                                 | Coverlint                                                                                                | Hosted service                                           |
| ------------------------------- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| Third-party account             | None                                                                                                     | Required                                                 |
| Coverage file                   | Stays on the runner                                                                                      | Uploaded                                                 |
| Credentials                     | `GITHUB_TOKEN`, only for [`min-patch`](thresholds.md#changed-lines) and [Coverage Insights](insights.md) | Codecov: upload token or OIDC. Coveralls: `GITHUB_TOKEN` |
| History, comments, source pages | On a branch of your repository, from the [publish action](insights.md)                                   | Hosted                                                   |
| Changed-line coverage           | [`min-patch`](thresholds.md#changed-lines)                                                               | A service feature, such as Codecov's patch coverage      |

A hosted service suits you better when you want one dashboard across several CI providers.

Keep the step that writes your coverage file, and replace `codecov/codecov-action` or `coverallsapp/github-action`:

```yaml
- uses: evansims/coverlint@v1
  with:
    format: cobertura
    path: coverage.xml
    min-line: 80
```

- `min-line` matches a hosted service's line percentage. `min-coverage` is Coverlint's [weighted score](thresholds.md#coverage-score).
- An allowed drop becomes `min-delta` with a [baseline](baselines.md). It compares the weighted score, so set `weight-branch: 0` and `weight-function: 0` to measure line coverage alone.
- The comment, history, and badge move to [Coverage Insights](insights.md) and [Badges](badges.md). Then delete the upload token.
