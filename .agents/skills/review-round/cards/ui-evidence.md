Review the UI evidence in the pull request description against the diff and the stated intent. First read `docs/webui-design.md`.

Download each screenshot in the description into `$TMPDIR`, view it, and read its one-line scenario. Flag problems when:

- The pull request changes what the UI shows but states `UI impact: no`, or gives no reason for it.
- A changed screen, state or variant named by the intent has no screenshot, or a screenshot does not show the changed state.
- A screenshot cannot be fetched, or no longer matches what the current diff renders.
- A screenshot contradicts the intent, `docs/webui-design.md` or its scenario, such as overflow, truncated amounts, a missing control or a wrong value.
- A screenshot shows anything other than the demo dataset: real names, accounts, amounts, local paths, hostnames or a personal deployment.

Anchor each finding to the changed UI file whose screen it concerns. Do not request before-and-after pairs, extra viewports or exhaustive state coverage.

Report problems only - no positive observations.
