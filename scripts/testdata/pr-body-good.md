## Ticket

PIP-193 — https://linear.app/backpip/issue/PIP-193/pull-request-template-with-stable-headings-and-a-body-checker

## What changed

- Keep the seven stable PR headings in `.github/pull_request_template.md`.
- Point AGENTS.md at the template and `scripts/check-pr-body.sh`.
- Add a good and a bad sample body for the checker.

## Files touched

- `.github/pull_request_template.md`
- `AGENTS.md`
- `scripts/check-pr-body.sh`
- `scripts/check-pr-body.test.sh`
- `scripts/testdata/pr-body-good.md`
- `scripts/testdata/pr-body-bad.md`

Outside the ticket's Exact files: `scripts/check-pr-body.sh` and sample bodies — the ticket's acceptance criteria call for the checker.

## Schema change

No

## Tests

- `scripts/check-pr-body.sh scripts/testdata/pr-body-good.md`
- `scripts/check-pr-body.sh scripts/testdata/pr-body-bad.md` (expect exit 1)
- `bash scripts/check-pr-body.test.sh`

## UI

None

## Blocked by / conflicts

None
