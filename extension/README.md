# Modwatch CurseForge export

CurseForge's API has no revenue, so this extension reads the rewards ledger from the author console you are signed in to and saves it as a file that Modwatch imports.

## Install

1. Open `chrome://extensions` and turn on Developer mode.
2. Choose Load unpacked and pick this `extension/` folder.
3. Open the Transactions page of the CurseForge author console (`authors.curseforge.com`). A small "Modwatch export" box appears in the bottom right corner.

## Export

Pick JSON (the default; Modwatch imports this) or CSV (one row per project, for a spreadsheet), then press Export transactions. Leave "Newest only" empty for the whole history, or set a number to export only the newest transactions.

The extension asks the console's own `/_api/` endpoints for the list and for each day's per-project breakdown, four requests at a time, with your session cookie. It reads the transactions and the balance shown as My Balance, and sends nothing anywhere. Those endpoints are internal to CurseForge and can change without notice.

## Import into Modwatch

Open Settings, Revenue, and choose the file. Importing the same file again changes nothing. A transaction already stored with the same numbers is left alone, a changed one is updated, and nothing is deleted, so a newer or shorter file can be imported on top of an older one.

## What the file holds

The file also carries `balance_points`, the balance CurseForge showed when you exported, and `balance_at`, when. Modwatch checks its own total against it. Every transaction has CurseForge's own id, its date in UTC, a type, and the points. A points day (types 1 and 13) lists the points each project earned. An order carries the item, the quantity, and `points_change` per unit, so the points spent are `points_change` times `quantity`. An order appears once for each status (placed, sent to accounting, fulfilled); Modwatch counts it once.

Tests: `node --test extension/lib.test.js`.
