Review the UI evidence block in the PR description against the diff and the stated intent. First read `docs/webui-design.md`.

Download each screenshot in the block into `$TMPDIR`, view it, and read its one-line demo scenario. Flag problems when:

- The PR changes what the UI shows but states `UI impact: no`, or gives no reason for it.
- A changed screen, state or variant named by the intent has no screenshot, or a screenshot does not show the changed state.
- A screenshot contradicts the intent, `docs/webui-design.md` or the scenario text, such as overflow, truncated amounts, a missing control or a wrong value.
- A screenshot shows anything other than the demo dataset: real names, accounts, amounts, local paths, hostnames or a personal deployment.
- The capture SHA is not the reviewed head.

Anchor each finding to the changed UI file whose screen it concerns. Do not request before-and-after pairs, extra viewports or exhaustive state coverage. Broken or unfetchable images are checked by `just pr-review state --reconcile`, not here.

Report problems only - no positive observations.
