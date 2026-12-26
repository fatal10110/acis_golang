// Package playersave writes a live player to the database: as the periodic
// autosave does, as it changes class, and for the last time as its session
// ends. It decides what is copied, on which persistence lane each write runs, in what order and under
// which timeout; its callers only say when.
//
// Rows are copied on the caller's queue, before the call returns: the
// characters row with its subclasses, the skill state and the pets row. A
// container's items are not: FlushContainer's job reads them when it runs, so
// they must be in the container by then, and stay in it until then.
//
// The writes run on lanes, each in the order it was queued:
//
//   - The player's lane, in game (Autosave, Store): the writes held for the
//     player, the characters row marked online with its subclasses, then the
//     skill state, in one job.
//   - The player's lane, changing class (ChangeClass): the writes held for the
//     player, the subclass added or replaced with its starting skills, the
//     characters row and skill state of the class left, then the reads of the
//     class switched to, in one job. While a held write still fails the job
//     does nothing more and the change is refused.
//   - The player's lane, leaving (Leave, then FlushBelongings): the writes held
//     for the player and the characters row marked offline, in one job; the
//     skill state; then the inventory, the warehouse and the freight, a job
//     each. A freight held for another character goes on that character's lane.
//   - The control item's lane: the pets row (Autosave, SavePet), in no order
//     with the lane of the player who holds the item.
//   - The lane of a pet container's OwnerID, the player who summoned the pet:
//     the items of a pet that leaves the world (FlushContainer), in a job of
//     its own. When the pet leaves with its player, that is after Leave's jobs
//     and before those of FlushBelongings.
//
// Each of these writes lands whole or not at all, and a later one never waits
// for an earlier one to succeed. So a process killed between two of them leaves
// the rows written so far, and the older rows for the rest.
package playersave
