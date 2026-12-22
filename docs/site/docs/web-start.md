---
id: web-start
slug: /web-start
title: Your first assessment in Web
description: Explore a demo finding, check your own Git revision and save a report, all in the browser.
---

Open the GateProof address your team provides. You can explore the demo
right away. For your own assessment, you'll need an approved Go repository
and a trusted GateProof server.

**Help** opens these guides in a new tab in the language of the app.
Links beside a task take you straight to that section. Keep the original
tab open so you can return to your draft.

## 1. Trace a finding in the demo {#demo}

On **Home**, choose **View demo report**. No project commands run.
The demo has no download actions or access deadline.

![Demo Report marked as a fictional example and an incomplete report.](./images/en-demo.png)

Under **Scenario analysis**, set **Status** to `DETECTED` and **Gate** to
`tests`. One scenario remains. Why does the matrix say `TIMEOUT`?

![REL-001 has a DETECTED verdict and incomplete coverage. The tests column shows TIMEOUT.](./images/en-analysis.png)

*The status filter applies to the scenario. The selected column shows just
one gate.* Open **Details** for `REL-001`. The finding on line 42 of
`orders/store.go` came from `lint`. The timeout leaves the result of
`tests` uncertain. Choose **Reset filters** to see both scenarios again.
[Learn how the filters work](./web-filters.md).

## 2. Check your project {#project}

> Review the revision and commands first. Gates run natively with the
> host account's permissions. Use only a [trusted environment](./safety.md)
> without access to credentials or production systems.

Return to **Home** and choose **Set up an assessment** → **Set up project**.
The next screenshots show a simulated run with synthetic data. Substitute
your own approved repository for the example.

![Git repository form with a sample HTTPS URL and main in Git ref.](./images/en-git.png)

*Use a URL without credentials.* Enter a branch, tag or full commit SHA,
or leave **Git ref** empty for the default branch. Choose **Inspect project**.
Check the resolved SHA. The initial Go module list is provisional and
can change when configuration is validated. Inspection checks the whole
eligible tree and can hit acquisition limits. If access is denied, confirm
the URL and revision with the server operator.

If you see **Access ended**, enter the URL and choose **Inspect project**
again. If the message persists, try another browser profile. If you used
the local mock API, [check for an old cookie](./troubleshooting.md#setup).

## 3. Check what will run {#review}

1. Keep the repository's `.gateproof.yaml` or choose **Use my YAML**.
   Paste the full replacement into the editor or choose **Load file** to
   upload a UTF-8 YAML file. For a monorepo, use the [file selection example](./configuration.md#source)
   as a starting point. The server receives the entire document during
   validation. Keep secrets out of it.
2. Keep the configured scenarios or choose **Load catalog** to [change
   the selection](./assessment.md#selection). Check the [scenario
   prerequisites](./catalog.md) before widening the selection.
3. Choose **Validate configuration**. Correct any [YAML errors](./configuration.md#validate)
   and validate again after each change. Validation alone starts no run.

![Effective settings for api in services/api with scenarios REL-001 and REL-002 and gates vet and unit.](./images/en-review.png)

*Compare the SHA, target, gates and limits with your plan.* Here two gates
will run for each applicable scenario. If a target disappeared after a YAML
change, choose **Clear target**, validate, select the new target and validate again.

Validation uses files selected by the active YAML at the inspected SHA.
If a required path is missing, [correct the selection](./troubleshooting.md#setup)
and validate again. To assess a different Git ref, inspect that ref first.

For a [shared check](./configuration.md#common), validate without a target first.
If **Target directory** appears, enter `service2` and validate again.
Compare the manifest and gate directories under **Effective settings**.
Choosing a list item clears the path. After editing YAML, validate again
to refresh permission and reenter the path.

## 4. Launch and follow progress {#launch}

Save any edits separately. Launch clears the draft even if the server
refuses the request. Read **Native execution**, confirm trust and choose
**Launch assessment**. The baseline checks the unchanged project first.
For `BASELINE_FAILED`, fix that failure before retrying. No defect was injected.
If the server requests a [fresh review](./troubleshooting.md#setup),
inspect and validate the intended setup again before retrying.
If the server reports insufficient temporary storage, follow the
[storage recovery steps](./troubleshooting.md#storage) with the operator.
For an accepted run, check its status in the same browser session.
Save any available partial report before starting a new assessment.

In this example, `REL-001` and `REL-002` are both running `vet`.
Read the [execution log](./assessment.md#run) to distinguish the
command outcome from the scenario verdict.

![Assessment progress shows RUNNING, a count of zero out of two and Cancel assessment.](./images/en-progress.png)

*The count tracks finished scenarios.* If updates pause, choose **Check
status**. Closing the tab leaves the run active. To stop it, choose
**Cancel assessment** and wait for the final state.

## 5. Save and use the result {#report}

When available, choose **Open report**. Match the revision and target,
then check completeness before comparing [rates](./reports.md#metrics).

![Completed assessment with an incomplete report, an access deadline and HTML and JSON downloads.](./images/en-report.png)

*`COMPLETED` describes the run. Some evidence can still be missing.*
Investigate a missed or detected scenario under **Details**. Compare its
[evidence](./reports.md#investigate) with the catalog and repeat the
assessment on the same revision after improving a gate.

Before **Available until**, choose **Download HTML** for offline viewing
or **Download JSON** to [reopen the report](./reports.md#saved). Keep
the files private. If access ends, use your saved copy or run a new assessment.
