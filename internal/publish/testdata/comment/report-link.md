<!-- coverlint -->
### Coverage 96.7% ▼ 1.0 from `main`

> [!CAUTION]
> `coverage: changed lines 65.5% < 80.0% required (30 of 87 not covered)`

Passes the 90.0% minimum. `main` was 97.7% at `7622c8c`.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://github.com/evansims/coverlint/blob/dddddddddddddddddddddddddddddddddddddddd/pulls/39/trend-dark.svg?raw=true">
  <img alt="Coverage on main: ▃▃▃▃▃▃▃▃▇▇▇▇▇▇▇▇▇▇▇▇▇▇▇▇▇▇▇▇▇▇ now 97.7%. This pull request: 96.7%." src="https://github.com/evansims/coverlint/blob/dddddddddddddddddddddddddddddddddddddddd/pulls/39/trend-light.svg?raw=true">
</picture>

| File | Coverage | Change | Changed lines not covered |
| --- | ---: | ---: | --- |
| `internal/coverage/validate.go` | 78.6% | new file | [7–8](https://github.com/evansims/coverlint/pull/39/files#diff-5826e0b6b94e902d05737bb5203c9bc6420c6b61370c04115c3d1b3c0cb5a038R7-R8), [11–12](https://github.com/evansims/coverlint/pull/39/files#diff-5826e0b6b94e902d05737bb5203c9bc6420c6b61370c04115c3d1b3c0cb5a038R11-R12), [27–28](https://github.com/evansims/coverlint/pull/39/files#diff-5826e0b6b94e902d05737bb5203c9bc6420c6b61370c04115c3d1b3c0cb5a038R27-R28) |
| `internal/coverage/parse_jacoco.go` | 93.9% | ▼ 6.1 | [50–51](https://github.com/evansims/coverlint/pull/39/files#diff-377e566518f4d2d96ac96bdd41b1a9d586631492b84a826f9343d882091570c0R50-R51), [78–79](https://github.com/evansims/coverlint/pull/39/files#diff-377e566518f4d2d96ac96bdd41b1a9d586631492b84a826f9343d882091570c0R78-R79), [115–116](https://github.com/evansims/coverlint/pull/39/files#diff-377e566518f4d2d96ac96bdd41b1a9d586631492b84a826f9343d882091570c0R115-R116), [153–154](https://github.com/evansims/coverlint/pull/39/files#diff-377e566518f4d2d96ac96bdd41b1a9d586631492b84a826f9343d882091570c0R153-R154), [207–208](https://github.com/evansims/coverlint/pull/39/files#diff-377e566518f4d2d96ac96bdd41b1a9d586631492b84a826f9343d882091570c0R207-R208) |
| `internal/coverage/parse_gocover.go` | 95.7% | ▼ 4.3 | [46–47](https://github.com/evansims/coverlint/pull/39/files#diff-c84d0100554e70ed28d1dd9fb88dab5cd8a5a65ccfdd4e0bde1ebaabd22d8457R46-R47), [88–89](https://github.com/evansims/coverlint/pull/39/files#diff-c84d0100554e70ed28d1dd9fb88dab5cd8a5a65ccfdd4e0bde1ebaabd22d8457R88-R89) |
| `internal/coverage/parse_clover.go` | 96.7% | ▼ 3.3 | [71–72](https://github.com/evansims/coverlint/pull/39/files#diff-a7b4e0524d667da9eb6b69faeb48f8ae2ae5c5f3d124befbc61982bc785595ebR71-R72), [155–156](https://github.com/evansims/coverlint/pull/39/files#diff-a7b4e0524d667da9eb6b69faeb48f8ae2ae5c5f3d124befbc61982bc785595ebR155-R156) |
| `internal/coverage/parse_cobertura.go` | 98.4% | ▼ 1.6 | [56–57](https://github.com/evansims/coverlint/pull/39/files#diff-812d18f521c157967103349fda9ad492803adbff8992c4387e30f46997fc95f3R56-R57) |
| `internal/coverage/parse_lcov.go` | 98.7% | ▼ 1.3 | [236–237](https://github.com/evansims/coverlint/pull/39/files#diff-b56290d7ad442365de5c6fbaeb234b1d9dce44bca3668005d2f217de3b9fcb49R236-R237), [264–265](https://github.com/evansims/coverlint/pull/39/files#diff-b56290d7ad442365de5c6fbaeb234b1d9dce44bca3668005d2f217de3b9fcb49R264-R265) |

<details><summary>All 21 files</summary>

| File | Coverage | Change |
| --- | ---: | ---: |
| `annotations.go` | 100.0% |  |
| `badge.go` | 100.0% |  |
| `baseline.go` | 100.0% |  |
| `config.go` | 100.0% |  |
| `coverage.go` | 100.0% |  |
| `discover.go` | 100.0% |  |
| `errors.go` | 100.0% |  |
| `merge.go` | 100.0% |  |
| `output.go` | 100.0% |  |
| `parse_clover.go` | 96.7% | ▼ 3.3 |
| `parse_cobertura.go` | 98.4% | ▼ 1.6 |
| `parse_gocover.go` | 95.7% | ▼ 4.3 |
| `parse_jacoco.go` | 93.9% | ▼ 6.1 |
| `parse_lcov.go` | 98.7% | ▼ 1.3 |
| `parser.go` | 100.0% |  |
| `patch.go` | 100.0% |  |
| `sarif.go` | 100.0% |  |
| `suggestions.go` | 78.4% | ▲ 11.4 |
| `threshold.go` | 100.0% |  |
| `types.go` | 100.0% |  |
| `validate.go` | 78.6% | new file |

</details>

<sub>Compared `7622c8c` (`main`) with `37a4e26` · [Workflow run](https://github.com/evansims/coverlint/actions/runs/123) · [Coverage report](https://github.com/evansims/coverlint/blob/coverlint/README.md) · Coverlint</sub>
