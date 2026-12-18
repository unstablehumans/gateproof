---
id: web-filters
slug: /web-filters
title: Filter a report in Web
description: Use the demo to see why a scenario can show DETECTED while a gate shows TIMEOUT.
---

How do you find one row among hundreds of results? Practice combining
filters in the [demo report](./web-start.md#demo) without a repository
or a running assessment.

## Isolate one gate {#filter}

1. Under **Scenario analysis**, choose **Reset filters** and set
   **Status** to `DETECTED`. Only
   `REL-001` remains. The status describes the whole scenario.
2. Set **Gate** to `tests`. In **Scenario × Gate**, the `tests` cell
   shows `TIMEOUT`. The filter keeps scenarios where this gate ran,
   regardless of its verdict.
3. Change **Gate** to `lint`. Its cell shows `DETECTED`. Open **Details**
   in **Scenario results** and find the evidence from `errcheck` at
   line 42 of `orders/store.go`. This finding explains the detection.
   The timeout still makes the result incomplete.

In your own report, check the target path before filtering. If you selected
a package under a named service, only repository and common checks appear
unless the package itself matched a declaration.

## Recover a missing row {#reset}

Keep **Status** set to `DETECTED` and choose category `QLT`. The table
disappears because no scenario matches both filters. Choose **Reset
filters** to see both scenarios again. Set only **Category** to `QLT`.
You now see one miss, `QLT-001`. On a large report, use **Severity** to
isolate the most serious misses in the selected category.

Filters change the matrix and scenario table. The totals and saved reports
still cover the full assessment. In your own report, [check the evidence](./reports.md#investigate)
before changing a gate.
