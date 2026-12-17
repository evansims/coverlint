# Languages

This page lists the test command and `format` for each language, and where Coverlint looks for a coverage file.

| Language               | Test command                                         | `format`    |
| ---------------------- | ---------------------------------------------------- | ----------- |
| Go                     | `go test -coverprofile=cover.out ./...`              | `gocover`   |
| Rust                   | `cargo llvm-cov --lcov --output-path lcov.info`      | `lcov`      |
| TypeScript, JavaScript | `npx vitest run --coverage --coverage.reporter=lcov` | `lcov`      |
| Python                 | `pytest --cov --cov-report=xml:coverage.xml`         | `cobertura` |
| PHP                    | `vendor/bin/phpunit --coverage-clover=coverage.xml`  | `clover`    |
| Java (Gradle)          | `./gradlew test jacocoTestReport`                    | `jacoco`    |

Run the command, then the Coverlint step:

```yaml
- run: go test -coverprofile=cover.out ./...

- uses: evansims/coverlint@v1
  with:
    format: gocover
    min-coverage: 80
```

Gradle writes only the HTML report by default. Turn on the XML report in `build.gradle`:

```groovy
jacocoTestReport {
    reports {
        xml.required = true
    }
}
```

## Finding the coverage file

With `path` omitted, Coverlint reads every file it finds under `working-directory` in the rows below, or only in the rows of the formats you set, and merges them into one result.

| Format      | Searched Paths                                                                                  |
| ----------- | ----------------------------------------------------------------------------------------------- |
| `lcov`      | `coverage/lcov.info`, `lcov.info`, `coverage.lcov`                                              |
| `gocover`   | `cover.out`, `coverage.out`, `c.out`                                                            |
| `cobertura` | `coverage.xml`, `cobertura.xml`, `cobertura-coverage.xml`                                       |
| `clover`    | `coverage.xml`, `clover.xml`                                                                    |
| `jacoco`    | `build/reports/jacoco/test/jacocoTestReport.xml`, `target/site/jacoco/jacoco.xml`, `jacoco.xml` |

Without `format`, each file goes to the parsers in this order until one accepts it: `gocover`, `lcov`, `jacoco`, `cobertura`, `clover`. The step exits 2 when it finds no file, or when no parser accepts one. A metric counts only when the file has data for it. Coverlint rejects an XML file that declares entities.
