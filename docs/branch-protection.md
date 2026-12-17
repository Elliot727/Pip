# Branch protection for `main`

Agents do not apply this. Elliot applies it in GitHub. Do not use the API or a ruleset YAML in this repo.

Required check names (CI job `name:` in `.github/workflows/ci.yml`): **`backend`**, **`frontend`**. Do not require `review-marker`.

`ci.yml` already runs on `pull_request`, `push` to `main`, and `merge_group` (merge queue).

## Settings → Rules → Rulesets

New ruleset, **Enforcement status:** Active.

**Target branches:** Include default branch (`main`).

In **Branch protections**, tick these rules. Names are the GitHub checkboxes.

| Checkbox | Setting |
|----------|---------|
| **Require a pull request before merging** | On. Leave **Required approvals** at 0 unless Elliot turns on GitHub reviews (see Optional). |
| **Require status checks to pass before merging** | On. |
| **Require branches to be up to date before merging** | On (Additional settings under the status-checks rule). |
| Status checks | Add **`backend`** and **`frontend`**. Click the plus after each name. The picker only lists checks seen in the last week. |
| **Block force pushes** | On. |
| **Restrict deletions** | On. |

Leave **Bypass list** empty except for Elliot if he needs an escape hatch.

## Optional

| Checkbox | Notes |
|----------|-------|
| **Require merge queue** | On only if Elliot wants a merge queue. The workflow already has `merge_group:`. |
| **Required approvals** = 1 | Under **Require a pull request before merging**. Swarm reviews are issue comments (`GROK REVIEW: …`, PIP-126), not GitHub review events, so this would wait on a human GitHub approval. |

Do not tick **Allow force pushes** / **Allow deletions** (classic UI). Do not require **Require linear history** unless squash/rebase is already the only merge method.

## Classic path (Settings → Branches)

If using a branch protection rule instead of a ruleset, pattern `main`, then the same names:

- **Require a pull request before merging**
- **Require status checks to pass before merging**
- **Require branches to be up to date before merging**
- Search and add **`backend`**, **`frontend`**
- Leave **Allow force pushes** and **Allow deletions** off

## Confirm

After it is Active, a PR with red `backend` or `frontend` must refuse Merge. Confirm that on Linear PIP-128 (agents do not write Linear).
