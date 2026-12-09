## Ticket

PIP-193 — https://linear.app/backpip/issue/PIP-193/pull-request-template-with-stable-headings-and-a-body-checker

## What changed

- Add a GitHub PR template with the seven stable headings.
- Add `scripts/check-pr-body.sh` plus a good and a bad sample body.

## Files touched

- `.github/pull_request_template.md`
- `scripts/check-pr-body.sh`
- `scripts/testdata/pr-body-good.md`
- `scripts/testdata/pr-body-bad.md`

Outside the ticket's Exact files: `scripts/check-pr-body.sh` and sample bodies — the ticket's acceptance criteria call for the checker; README/AGENTS.md left unchanged per this run.

## Schema change

No

## Tests

- `scripts/check-pr-body.sh scripts/testdata/pr-body-good.md`
- `scripts/check-pr-body.sh scripts/testdata/pr-body-bad.md` (expect exit 1)

## UI

None

## Blocked by / conflicts

None
