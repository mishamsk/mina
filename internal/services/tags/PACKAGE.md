# github.com/mishamsk/mina/internal/services/tags

## Purpose

- Owns tag lifecycle, hierarchy behavior, and reference validation.

## Implicit Contracts

- Each service instance keeps a process-local reference snapshot for FQN hierarchy and reference checks. Tag mutations hold the app-wide exclusive reference lease through persistence and cache publication; dependent writes use the corresponding shared lease, and direct persistence changes must invalidate the snapshot.
- Active tag FQNs cannot prefix one another. Restructure atomically rewrites an active subtree, rejecting destination conflicts and moves into a group’s own subtree.
- Both ID and exact-FQN validation require callers to explicitly allow hidden active tags. Returned references retain FQN for dependent projections.
- Groups and flow selections derive from every active leaf, including hidden leaves; a group is hidden only when all its leaves are hidden.
- Featured state belongs only to leaves; groups neither store nor derive it.
- Path hide/unhide changes active leaves at or below the path and invalidates the reference snapshot.
- Active journal, template, and recurring records block tombstoning. List deleteability uses the same predicate, and tombstoned tags are never deletable.
- Display labels are derived at the service boundary through the shared rule; restructure preserves stored overrides while automatic labels follow rewritten FQNs.
- Tag lists intersect visibility, featured, and shared fuzzy membership filters before totals and pagination, while preserving the requested canonical sort. Matches on active implicit groups retain their eligible descendant leaves; tombstoned rows match only their own terms.
- Search reads use the reference snapshot, apply navigation, record-assignment, or transaction-filter context, retain literal exact-FQN matches, exclude requested leaf IDs, derive navigation-only groups, and return caller-bounded backend-ranked rows with `has_more`.
- Creation availability is an advisory read over the same FQN validity and active path-conflict checks repeated authoritatively by Create.

## Boundaries

- Owns: tag lifecycle rules, FQN hierarchy validation and derivation, display-label handling, ranked search contexts, creation availability, active-reference validation, and tag error mapping.
- Does not own: fuzzy text primitives, persistence, or transport details.
