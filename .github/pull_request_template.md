## Ticket

PIP-N — https://linear.app/backpip/issue/PIP-N

## What changed

- Two to five bullets. What a reviewer should verify.

## Files touched

- `path`

Outside the ticket's Exact files: none

## Schema change

No

<!-- Yes: Elliot approved in PIP-N comment — link -->

## Tests

- `go test -short ./...` (never a full `go test` without `-short`)
- `npm test` / `npm run check` when frontend changed
- paste `scripts/precheck.sh` output when that script exists

## UI

None

<!-- behaviour-only — design supplied by Elliot: link -->
<!-- or screenshots of the changed flow -->

## Blocked by / conflicts

None

### Swarm review

Cloud agents cannot submit GitHub PR reviews (HTTP 403). The reviewer is the same identity that opened the PR, so GitHub also rejects self-approval. Do not change token or app scopes.

Reviewer posts **one issue comment** (not a GitHub review event). First line and SHA:

```
GROK REVIEW: APPROVE
SHA: <head sha>
```

or `GROK REVIEW: CHANGES_REQUESTED` plus `SHA:`. `REVIEW: APPROVE` is also accepted. Coordinator merges only on APPROVE whose SHA equals the PR head.

### Merge checklist

Coordinator (PIP-127). Merge only when: APPROVE `SHA:` equals head, `backend` and `frontend` are green on that SHA, and the branch contains latest `main`. A push voids approval. If `main` is red, stop.

- [ ] Linked ticket
- [ ] `-short` tests run
- [ ] Schema change? No / Elliot OK in PIP-N
- [ ] Files touched match the ticket's Exact files
- [ ] Conflicts checked
