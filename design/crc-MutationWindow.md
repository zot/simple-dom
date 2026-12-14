# MutationWindow
**Requirements:** R31-33, R47-56, R120, R125, R257, R456

The bracket around a set of edits. **Edits are direct** — the window's whole
mechanism is that nothing can observe the document while they land.

## Knows
- whether a mutation is in progress
- the window state it saved on entry, to restore on exit
- whether the document has been poisoned
- **the editing list**, while a window is editing: the node sequence as a doubly
  linked list, with each node's element found through a map. Built from the array on
  the first structural edit, dropped when the array is next assembled

## Does
- `Mutate(f) error`: opens the window, runs `f`, closes it
- refuses every read that could observe a half-edited document: `Prev`, `Next`,
  the position lookup, the line lookup, and **reading the structural generation**
- converts the typed navigation sentinel into an error; **re-raises any other
  panic unchanged**, so real bugs keep their stack
- rebuilds the derived indices **once**, at the exit
- makes every structural edit find its node through the editing list's map and
  relink its neighbours, so an edit costs the same however large the document is
- assembles the array from the editing list when anything reads it — `Nodes`,
  `Render`, the rebuild at the exit — into a fresh slice, never one a caller holds
- counts the nodes each whole-sequence walk passes over (building the list,
  assembling the array), so a test can see what a window's edits cost without timing it
- `Split(n, at)` and `Merge(a, b)`: membership changes, which is why they are
  `Doc` methods rather than node methods
- `Insert(before, n)`: the third membership verb beside `Replace` and `Remove`, by
  which a schema's synthetic material enters a document — before a node, or at the end
- checks `Merge`'s adjacency **when both operands are faithful**, from their two
  locations at the call site, and not at all otherwise
- `Replace(old, new)`: swaps one node for another, keeping its position. Membership
  changes, so it bumps the generation and needs the window like its siblings. It is
  what turns a split-off `*Text` into a typed node, and it is a `Doc` method because
  Go does not permit one to be declared from another package

## Constraints
- **Resolve targets before entering.** Navigation is legal outside; node
  references survive whatever the mutation does, and positions do not
- **No rollback.** Edits landed as they were made, so there is nothing to restore
  to, and a partial restore would produce a plausible wrong state
- **Saves and restores rather than counting**, so a nested call is a pass-through
- **An escaping error or panic poisons the document.** What was applied by then is
  unknown. There is no reset; recovery is to re-parse
- **Refusal, not a stale answer.** Rebuilding an index mid-window would not rescue
  a caller whose node was removed: a position lookup returning −1 and a `Next`
  returning nothing are indistinguishable from end-of-document
- **No operation log, queued plan, transaction or undo** — and none of them is
  prevented. This window is the seam a later layer would attach one to, and
  identity-keyed edits are already the primitive such a system needs

- **Edits cost what they touch.** A window making k edits to a document of n nodes
  costs O(n + k): one walk to build the list, one to assemble the array, and constant
  work per edit. Measured before this held (2026-12-14): every declaration pass grew
  3.2–4.6x per doubling of its input, because each edit scanned for its node and
  shifted the rest of the array. Alternating a read and an edit costs O(n) a round,
  which is what every edit used to cost
- **The list is a representation, not a deferral.** Each edit lands in the list when
  it is made; nothing is queued. The guard is what makes the representation
  unobservable, which is the room it was built to leave

## Collaborators
- Doc: the document it brackets, and whose indices it rebuilds
- Node: edited directly, through each kind's own doors
- Loc: supplies the merged-location rules and the adjacency arithmetic

## Sequences
- seq-mutate.md
