# Behavioral porting playbook

Use this workflow for issue-scoped implementation. Scale the ceremony to uncertainty and risk.

## 1. Establish current scope

1. If no issue number is given, shortlist locally with `python3
   scripts/agent-tools/issue_search.py '<milestone or scope terms>' --state open --milestone
   '<milestone>' --limit 20`. Do not list/search live issues or refresh the cache first. Query at most
   three plausible candidates live; use bounded live discovery only if the cache cannot supply one.
2. Fetch the known or shortlisted issue from `fatal10110/acis_golang`; read its current body,
   comments, labels, milestone, parent/child context, and state. Local snapshots are never status
   authority.
3. Read the relevant section of `aCis_gameserver/GO_REWRITE_PLAN.md` and the behavioral documents
   under `aCis_gameserver/docs/go-rewrite/`.
4. Search `.agent-cache/INDEX.md` and linked reports. Treat cached findings as hints until their
   evidence and revision are verified.
5. State the bounded deliverable and any adjacent subsystem that is deliberately out of scope.

Routine work following an established package pattern may use a short plan and proceed. Require
explicit design approval before introducing a new package boundary, public API, concurrency ownership
model, persistence representation, significant dependency, or major cross-system design.

## 2. Run one bounded investigation

Do not scatter a feature's research across many trivial agents or repeated broad reads.

- Use `rg` for known identifiers, constants, opcodes, filenames, and strings.
- Use grepai semantic search when the implementation location is unknown, and grepai trace for call
  relationships. Constrain path, output format, and result count.
- Use `gopls` for Go definitions, references, implementations, diagnostics, and call hierarchy.
- Use ast-grep for syntax-shaped matches or structural rewrites.
- Read only the returned ranges. Expand to a full file when control flow cannot be understood safely
  from targeted ranges.
- Do not use `find`, POSIX `grep`, or `sed` as a discovery loop. After one exact `rg`
  miss, switch to grepai, `gopls`, or ast-grep according to the question.
- Use `java-lookup` for one exact lookup. Use `java-researcher` once for a feature-level multi-file
  investigation. An ordinary issue gets at most one research agent.

The investigation reports observable behavior, not source architecture:

- inputs and preconditions;
- state transitions;
- outputs and packet order;
- every rejection branch;
- persistence effects;
- constants, formulas, rounding, and overflow;
- exact evidence paths and symbols;
- uncertainties and conflicts in the evidence.

Never paste complete methods or large source excerpts into reports.

## 3. Check the client-visible surface

For any client-visible behavior, inspect both inbound handlers and outbound sends before coding.
Identify opcodes, field layout, state gates, send order, broadcasts, and every early return. Read
[`../../internal/gameserver/network/AGENTS.md`](../../internal/gameserver/network/AGENTS.md) for the
packet-impact and silent-rejection contract.

If required behavior depends on a later system, document the exact dependency and integration point.
Do not leave an unported opcode as a quiet no-op; a ported branch is silent only where the reference
is.

**Parity exception: JDK Unicode quirks are not ported.** Client and data text follows the Go standard
library (`unicode`, `strings`, `strconv`, `unicode/utf8`, `unicode/utf16`): an unpaired UTF-16
surrogate decodes to U+FFFD at the wire, case mapping uses the toolchain's Unicode tables (no
Unicode-version case tables, no final-sigma or U+0130 special cases), and integers parse ASCII digits
only. Do not open issues to emulate these. UTF-16 length counting (`internal/commons/utf16` `Len`/`Cut`)
stays a core rule, and stdlib behavior must never accept input the server would otherwise reject for
abuse (length, name validity, duplicate names).

**Parity exception: joining a party takes the joiner off the party-match waiting list** (#5000). The
reference adds a player who accepts a room leader's party invitation to the room but leaves it on the
waiting list. Entry into a room checks only the waiting list, so a listed player could then enter a
second room. Go removes the joiner from the waiting list (`partymatch.Registry.PartyJoined`). Pinned by
`TestPartyJoinedTakesJoinerOffWaitingList` (`internal/gameserver/partymatch`).

**Parity exception: quick join records the real room id** (#5000). The reference stores the requested
id, 0, on a player who quick-joins the first available room. The party-room byte in UserInfo/CharInfo
then stays 0, the player's room chat is dropped, the leader cannot oust it, and logging out does not
take it out of the room. Go records the id of the room actually entered (`partymatch.Registry.Join`).
Pinned by `TestPartyRoomOpenBrowseEnterLeave` (`tests/party`): the quick-join entrant's room line
reaches the room and its withdrawal is shown to the leader.

**Parity exception: a disconnecting party leader always hands over to the first remaining member**
(#5000). The reference refuses to promote a member who is in a duel, so when that member is first in
line the party keeps the leader who just disconnected. Go promotes the first remaining member
regardless (`party.Registry.Leave`); the party duel is cancelled in both. Pinned by
`TestDisconnectingLeaderHandsOverToDuelingMember` (`internal/gameserver/party`).

**Parity exception: an unsold clan hall sale is dropped** (#5018, #5356). The reference keeps the seller and
the end date of a sale that ended without a bid, arms no new end and leaves the hall listed. Go tells
the selling clan the hall was not sold, then drops the sale, clears the end date and takes the hall
off the listing (`clanhall.Halls.endAuctionLocked`, also reached by the admin auction end). The
deposit stays spent. Pinned by `TestAuctionEndsWithNoBidOnAHallForSale` (`tests/npcs`).

**Parity exception: re-confirming a registered clan hall sale takes no second deposit** (#5018). The
reference takes the lease deposit again, overwrites the sale terms and answers as for a new sale. Go
leaves the registered sale and its deposit as they are and answers with the sale's page alone
(`clanhall.SaleAlreadyRegistered`). Pinned by `TestAuctionSaleReconfirmTakesNoSecondDeposit`
(`tests/npcs`).

**Parity exception: siege registration and clan dissolution exclude each other, and a destroyed clan
leaves no headquarters or castle behind** (#5145). The reference checks a clan's registration and its
pending dissolution under different locks, so a registration and a dissolution request racing each
other can both pass; a dissolution then coming due mid-siege forgets the registration but leaves the
clan's siege headquarters standing and, when the clan took the castle meanwhile, the destroyed clan's
id as the castle's owner, which removing the owner cannot clear. Go holds the sieges' registrations
still from the dissolution request's check to its write (`siege.Engine.HoldRegistration`) and rechecks
the dissolution under that lock as the clan registers (`siege.Siege.canRegisterLocked`); destroying a
clan drops its headquarters and releases a castle it still owns (`network.GameClientLink.destroyClan`,
`castle.Manager.ReleaseOwner`), and `castle.Manager.RemoveOwner` clears an owner id naming no clan.
Pinned by `TestDissolutionAgainstSiegeRegistration` (`tests/clan`),
`TestDueDissolutionDropsHeadquartersAndCastle` (`tests/skills`) and
`TestRemoveOwnerClearsAnUnknownOwner` (`internal/gameserver/castle`).

**Parity exception: a clan hall sale's terms wait for the deposit** (#5018). The reference writes the
seller, minimum bid and end date into the live auction when the sale is drafted, before the deposit
is paid. Go keeps them in a draft until the deposit lands and times the end from the confirmed sale
(`clanhall.Halls.DraftSale`, `ConfirmSale`). Pinned by `TestAuctionSaleRegistersOnDeposit`
(`tests/npcs`).

**Parity exception: clan hall function fees stop with the functions** (#5018). On a change of owner
the reference drops a hall's functions but leaves their fee tasks running, so they charge the new
owner, and cancelling a function the hall does not rent creates a level-0, fee-0 function whose term
re-runs forever. Go stops the fees with the functions (`clanhall.Functions.RemoveAll`) and creates
nothing for such a cancel (`Functions.Update`). Pinned by `TestRemoveAllStopsFees`,
`TestUpdateLevelZeroRentsNothing` and `TestFunctionWithoutTermChargedOnce`
(`internal/gameserver/clanhall`).

**Parity exception: clan hall auctions resolve clans by id** (#5113). The reference resolves the
seller, the winner and each refunded bidder by clan name and keeps a destroyed clan's bid, so a
namesake founded later is refunded or awarded, and a sale whose highest bidder was destroyed still
pays the seller. Go resolves every one by id, and destroying a clan withdraws its bid as a
cancellation does; the refund finds the clan gone and pays nothing (`clanhall.Halls.ForgetClan`).
Pinned by `TestAuctionDestroyedLoserRefundsNoNamesake`, `TestAuctionSaleWithADestroyedHighestBidder`
(`tests/clan`) and `TestAuctionWinnerIsTheBiddingClanByID` (`tests/npcs`).

**Parity exception: a lure with no grade is refused** (#5118). The reference casts a line baited with
an equippable lure its grade table does not list (6528, 7067-7070, 8496-8504), uses one up and holds
the caster in place with no bite to come and no way out but a relog. Go refuses the cast before
anything is used up, with the bait notice (`fishing.RefuseUngradedLure`). Pinned by
`TestCastRefusalUngradedLure` (`internal/gameserver/fishing`) and
`TestFishingCastRefusesUngradedLure` (`tests/items`).

**Parity exception: a race ticket sells only while sales are open** (#5119). The reference checks
that sales are open, then later takes the adena and adds the stake, so a purchase straddling the
close is sold after it and left out of the odds. Go checks, takes the adena and stakes in one hold of
the track's lock (`derby.Track.Bypass`); a purchase that finds sales closed takes nothing. Pinned by
`TestBuyTicketStakesBeforeTheSalesClose` (`internal/gameserver/derby`) and
`TestDerbyTicketBoughtDuringTheClosingTick` (`tests/npcs`).

**Parity exception: a lottery drawing waits for its ticket read** (#4698). The reference settles a
round on whatever tickets it read before a read error, even none: it announces the drawing, stores
the round finished and rolls the jackpot over, so winning tickets of a failed read pay nothing. Go
settles nothing on a failed or partial read (or a read the persistence lane refused): the round stays
unfinished with its jackpot, and the read is retried a minute later with the same numbers until it
succeeds, when the round settles and its winners pay (`lottery.Lottery.draw`). A shutdown while
postponed leaves the round unfinished, and the next boot draws it again. Pinned by
`TestLotteryDrawingWaitsForTheTicketRead` (`tests/lottery`).

**Parity exception: admin commands follow the access-level hierarchy** (#5155). The reference checks
one access level per command word and never compares the caller's level with the level it grants or
the target's, so any holder of `admin_set` may raise itself or anyone to the top level, and any holder
of `//ban`, `//jail` or `//kick` may punish a higher-level game master. Go refuses a `//set access`
level above the caller's own, to itself or another, and `//set access`, `//ban` (account, chat,
player), `//jail` and `//kick` of a character above the caller's level, online or offline (`//kick
all` passes over such players, not only game masters); an account ban is refused while the account
holds such a character (`admin.AccessLevel.Covers`, `mayGrantAccess`, `mayActOn`, `adminOnAccount`).
An online character inside a `//gmoff` window is ranked at the level the window gives back
(`livePlayer.rankLevel`). Equal and lower levels keep working. `//set access`, typed or clicked,
checks its own command word, `admin_set_access`, before it is audited, falling back to `admin_set`
while the table does not list it, so the shipped table keeps its levels (`adminAllowed`,
`admin.Data.HasAccessOr`). Pinned by `TestAdminHierarchySetAccess`,
`TestAdminHierarchySetAccessOwnWord`, `TestAdminHierarchyPunish`, `TestAdminHierarchyRank`
(`tests/admin`) and
`TestHasAccessOrFallsBackWhileUndefined`, `TestCoversComparesLevels`
(`internal/gameserver/model/admin`).

**Parity exception: a quoted dollar sign in an HTML value still sends the page** (#4718). The
reference refuses a placeholder value with an odd run of backslashes before `$` (`a\$`, `a\$1`) and
never sends the page. The player-text callers are a clan notice, petition content and feedback
(`internal/gameserver/network/admin_petition.go`) and a buffer scheme name
(`internal/gameserver/schemebuffer/dialog.go`); any of them holding `\$` fails the page, so a clan
notice fails every member's entry. Go reads the backslash as quoting the `$` like any other
character and sends the page showing `a$` (`htmltext.Value`). Pinned by `TestHTMLValue`
(`internal/gameserver/htmltext`).

**Parity exception: a missing or malformed `.properties` file stops boot** (#4772). The reference logs
the error and carries on: a missing file gives every key its default, and a malformed one keeps the
keys read before the bad line. Go returns the error (`config.LoadFile`) and the server stops booting.
Pinned by `TestLoadFileRefusesMissingAndMalformedFiles` (`internal/config`).

**Parity exception: the default path search is bidirectional and any-angle** (#4791). The reference
runs plain A* over cells: one frontier ordered by f alone, each step parented on the expanding cell, a
queued or expanded cell never revisited. Go's default (`PathfindMode = bidirectional`, also when the
key is absent) searches from both ends, stops at the first frontier meet, and lets a step take a
bounded straight-line shortcut from its grandparent. Waypoints and cost differ (of the 174 routed
found-path oracle queries, 124 differ in cost and 52 in waypoints); the oracle agrees 100% on height,
canmove and found. Connectivity is the same, but a search that nears `MaxIterations` can end with a
different found answer, since the default spends the cap on two frontiers: of 1,000 starting-village
walks (`BenchmarkFinderVillage` sample) the reference search routed 64 the default gave up on and the
default routed 9 the reference gave up on, every one reachable under a higher cap. `PathfindMode = reference` in
`geoengine.properties` runs the reference search, which matches the oracle exactly. Pinned by
`TestFoundPathOracleReferenceModeMatchesExactly` and
`TestFoundPathOracleDefaultModeAgreesOnReachability` (`cmd/geoprobe`, local only).

**Parity exception: a blank line in `banned_ips.properties` is skipped silently** (#4909). The
reference reports a blank line as an invalid ban address. Go skips blank and whitespace-only lines
without a log (`manager.LoadIPBanList`); a bad address is still reported. Pinned by
`TestLoadIPBanList_SkipsBlankLinesSilently` (`internal/loginserver/data/manager`).

**Parity exception: `//reload zone` drops what the old zones raised** (#4801). The reference drops its
zones without their exit rules but leaves the flags they raised on the creatures inside, so a player in
town stays peaceful after leaving it until a relog. Go drops every hold of the old zones with them and
enters the new zones around each creature (`zone.zoneSet.sync`); boat holds and boss grants are kept
across the reload (#5198). Pinned by `TestReloadMovesMembersWithoutExitRules`
(`internal/gameserver/model/zone`).

**Parity exception: the wyvern countdown re-arms after it runs** (#4802). The reference never clears a
spent forced-dismount countdown, so after the first forced dismount a rider entering a no-landing zone
or a siege again only gets the warning and flies on. Go clears the countdown once it has run, so every
entry starts a new one (`network.armWyvernDismount`). Pinned by `TestWyvernDismountedAgainOnNextSiege`
(`tests/pets`).

**Parity exception: a pet stack's count change reaches the pet window** (#4813). The reference queues an
item update only for the player's inventory and paperdoll, so a count change on a pet's stack (feeding,
a merge from give-to-pet or pickup, a partial take-back or destroy) leaves the pet window stale. Go
sends a `PetInventoryUpdate` listing the stack with its new count
(`network.petInventoryDelivery.QueueInventoryUpdate`). Pinned by
`TestPartialPetStackMoveListsModifiedEntries` (`tests/pets`).

**Parity exception: the summoned pet's collar never drops on death** (#4973). The death drop skips the
control item of the pet the player has out or rides, matched by object id. The reference compares an
object id with a template id there, so only the configured kept-pet-items list protects a collar. With
the stock list nothing differs. With a list that leaves out a collar, the reference drops it and Go
keeps it. Pinned by `tests/pets` `TestDeathDropKeepsSummonedPetCollar`.

**Parity exception: crafted private store and trade requests are refused** (#4826). The reference lets
a buyer take more units than a sell row lists (it checks only what the owner holds), take part of a
package sale, sell into a buy row an item of another enchant or more units than the row wants, and put
a worn item on a sell list or in a trade offer. Go refuses each with nothing moved
(`privatestore.Store` deal and list fills, `trade.manipulableItem`). Pinned by `TestDealDivergences`
(`internal/gameserver/privatestore`) and `TestEquippedItemRefusedOnSellListAndTradeOffer`
(`tests/trade`).

**Parity exception: `FreightChar` opens only the account's own characters** (#4826). The reference opens
the freight of whatever character id the command names. Go opens nothing for a character outside the
player's account (`network` warehouse `FreightCharacter` reply). Pinned by
`TestFreightCharDepositsIntoAccountCharacter` (`tests/npcs`).

**Parity exception: region-based freight is tagged with a stable region key** (#4826). The reference
tags region-based freight with an identity hash of the region object, which changes on every run and
cannot be reproduced. Go tags it with `world.RegionKey`, a positive number the same on every boot.
Pinned by `TestPackageSendNeedsKeeperAndTagsItsRegion` (`tests/npcs`).

**Parity exception: merchant lists refuse a GM list and an overflowing sale** (#4829). The reference
opens a buy list no NPC sells (npc id 0 or below) to any client that names it, and a sale whose payment
passes the largest int32 destroys the rows before the overflowing one and pays nothing. Go refuses
such a list to a player who is not a GM (`network` merchant buy) and refuses an overflowing sale whole
with nothing taken (`inventory.Service.Sell`). Pinned by `TestMerchantRefusesGMListToPlayer` and
`TestSellItemRefusals` (`tests/npcs`).

**Parity exception: `//enchant` updates the enchanted player's inventory window** (#5042). The reference
queues the enchanted item's `InventoryUpdate` on the GM's inventory, so the target's client gets none.
Go queues it on the owner's inventory (`network` admin enchant). Pinned by
`TestAdminEnchantSelectedPlayerInventoryUpdate` (`tests/admin`).

**Parity exception: an oversized mail counts toward the daily limit** (#5010). The reference fails
the whole batch on a mail wider than its columns (message over 3000, recipients over 200), so nothing
is filed and nothing counts. Go delivers it to its recipients for the run, files no sent-box copy and
counts it against the 10-a-day limit like a stored mail (`bbs.Mailbox.Send`), so the limit cannot be
dodged with unstorable mail. Pinned by `TestUnstoredSendsCountForADay` (`internal/gameserver/bbs`).

**Parity exception: a malformed petition type is answered with `ActionFailed`** (#5010). The reference
throws on a type outside the petition types and the client gets nothing. Go logs the refusal and
sends `ActionFailed` so the petition window is not left waiting (`network` petition submit). Pinned
by `TestPetitionSubmit` (`tests/petition`).

**Parity exception: the GM petition window strips link words** (#5010). The reference shows the
player-written petition text and feedback raw. Go strips link words from both before they reach a
GM's window (`network` admin petition page, `htmltext.StripLinkWords`). Pinned by
`TestPetitionTextCannotCarryLinks` (`tests/petition`).

**Parity exception: the petition save is one transaction, with feedback cut to 512** (#5010). The
reference empties the petition tables and then inserts row by row, so one over-long feedback loses
every petition at shutdown. Go cuts a feedback to the 512 characters its column holds and saves in
one transaction, so a failed save leaves the previous rows in place (`sql.PetitionStore.Save`).
Pinned by `TestPetitionSaveIsOneTransaction` (`tests/petition`).

**Parity exception: a wedding accept re-checks the spouses and takes payment first** (#5010). The
reference makes the couple first and ignores a failed adena deduction, so a spouse short of adena
marries for free and a requester who asked two players ends up in two couples. Go refuses a spouse
married since the request, takes both payments before the couple exists and refunds one when the
other fails (`wedding.Manager.marry`). Pinned by `TestWeddingAcceptRechecksSpouses` (`tests/wedding`).

**Parity exception: `//siege end` then `//siege start` runs one countdown** (#5016). The reference
does not stop the siege clock at the end, so a siege started again within the old clock's wait gets
every countdown message twice. Go stops the clock with the siege and the new siege arms its own
(`siege.Siege.endLocked`). Pinned by `TestAdminSiegeRestartRunsOneCountdown` (`tests/admin`).

**Parity exception: Rainbow Springs passes over a surplus clan whose leader is away** (#5022). With
more than four clans registered, the reference fails on a clan left over whose leader is offline or
which no longer exists, before telling it, and stops choosing: no countdown, no game and no next
date until a restart. Go passes such a clan over without a word and goes on with the four chosen
(`rainbowspringschateau` `setFinalAttackers`). Pinned by
`TestRainbowSpringsPassesOverSurplusClanWithLeaderAway` (`tests/clan`).

**Parity exception: a hall siege date set anew at boot stores the real owner** (#5022). The
reference sets a past siege date anew and writes the hall row before it restores the owner, so the
row stores no owner and a second restart in that window frees the hall. Go restores the owner first
(`clanhall.Halls` restore). Pinned by `TestHallSiegeDateSetAnewAtBoot` (`tests/clan`).

**Parity exception: one festival schedule runs after a boot in the recruiting period** (#5024,
#5026). The reference starts a festival schedule at boot and, as the overdue recruiting end begins
the competition, a second one without cancelling the first, so two run every cycle until a restart;
a schedule still in its signup loop at the competition end likewise survives into the next
competition. Go cancels the running schedule, signup loop included, before it starts another
(`festival.Manager.CompetitionBegun`); a festival already under way runs to its end and takes its
party back out. Pinned by `TestBootInRecruitingRunsOneSchedule`,
`TestNoticeKeepsCountingFromCompetitionEndToNextCompetition` and
`TestReplacingSignupEndsEmptyWhileTheFestivalRuns` (`internal/gameserver/festival`).

**Parity exception: the hero election dethrones outgoing heroes by object id** (#5027). The reference
finds an outgoing hero online by the name recorded at the last election, so after a rename the hero
keeps its status, skills and items until it relogs, or another character holding the old name is
dethroned instead. Go reaches the outgoing heroes by object id (`hero.Manager.Elect`). Pinned by
`TestHeroElectionDethronesRenamedHero` (`tests/olympiad`).

**Parity exception: a party duel cancelled by a party edit stops ticking** (#5029). The reference
ends the duel but keeps its one-second task running, so later ticks can teleport the players again,
start the duel on players already out of it, or end it a second time with another tie message,
`ExDuelEnd` and restore. Go ends it once and its next tick finds it gone (`duel.Manager.PartyEdit`).
Pinned by `TestPartyDuelEditCancels` (`tests/duel`).

**Parity exception: the scheme buffer keeps an unoffered skill out of the fee and opens the page**
(#5033, #5034). The reference adds any skill id the editor names and then fails on it computing the
fee, so `support` and `deletescheme` answer nothing and `createscheme` opens no page until a restart.
Go adds no skill the buffer does not offer, drops one on load, and leaves one out of the fee, so the
schemes page always opens (`schemebuffer.Manager.fee`). Pinned by
`TestSchemeBufferUnofferedSkillKeepsPagesAnswering` (`tests/npcs`).

**Parity exception: a failed `spawn_data` read stops boot and `//respawnall`** (#4785). The reference
logs the failure and goes on with no spawn rows, so every boss and stored spawn restarts from scratch
and the next save overwrites the table. Go fails the boot (`manager.LoadSpawns` error out of the boot
graph), and `//respawnall` stops after the despawn with the old spawn list kept, nothing respawned
and no notice to the game masters. Pinned by `TestBootAbortsWhenSpawnDataCannotBeRead` and
`TestSpawnListReloadFailsWhenSpawnDataCannotBeRead` (`cmd/gameserver`), and
`TestAdminRespawnAllAbortsOnUnreadableSpawnList` (`tests/admin`).

**Parity exception: a bypass link with an empty prefix is dropped** (#4976). The reference records
the text before a link's `$` as a prefix even when it is empty, and an empty prefix admits every
command, so such a page whitelists any `npc_`, `admin_` or `Quest` command. Go drops the link
(`network` bypass whitelist `record`), so the page admits nothing through it. Pinned by
`TestBypassEmptyPrefixLinkIsDropped` (`tests/npcs`) and `TestBypassWhitelistRecord`
(`internal/gameserver/network`).

**Parity exception: a learned skill's cost is stored with the skill** (#4674). The reference takes a
skill's SP (and an enchant's exp) in memory, stores the `character_skills` row at once and leaves the
cost to the next character save, so a lost save hands the cost back while the skill stays. Go writes
the paying class's level, exp and sp in the same transaction, in the same lane job, as the skill row
(`skill.Persistence.SetPaidSkill`, `sql.CharacterSkillStore.SetKnownSkillPaid`). Pinned by
`TestLearnedSkillAndItsSPAgreeAfterFailedLogoutSave` (`tests/skills`).

**Parity exception: a failed logout character save is held and retried** (#4674). The reference logs
a failed character store on logout and drops it, so the next login loads the last saved row. Go holds
the save (`manager.CharacterSaves`) and writes it again on a one-minute tick, before the next selection
of the character reads its row, and at shutdown. A retry that fails at selection is logged and the
selection goes on from the row as stored, the held copy dropped, since that session's saves own the
row from then on; only a wait that gives up, or another write of the character still held (#5734
below), refuses. An edit of the row through the admin write path (ban, access level, jail, character
edits) writes the held save ahead of itself and waits for it (`CharacterSaves.WriteFirst`), so a later
retry cannot undo the edit; the writers outside that path are #5619. Pinned by `TestFailedLogoutSaveIsRetriedAndLands`,
`TestLearnedSkillAndItsSPAgreeAfterFailedLogoutSave` (`tests/skills`),
`TestOfflineJailOutlivesAHeldLogoutSave` (`tests/admin`) and
`TestDBOutageMidSessionSavesFailSilently` (`tests/lifecycle`).

**Parity exception: a failed clan, castle, siege, clan hall, manor, couple, community board,
relation, petition, scheme, pet, raid point, cursed weapon, festival, fishing championship, Seven
Signs, spawn row, merchant stock, shortcut, recipe, macro, henna, recommendation, bookmark, tutorial
memo, learned skill, skill state, admin character edit, lottery, hero or Olympiad write is held and
retried** (#5734). The reference runs these statements as the change is made, logs a failure and drops it, so memory keeps a change the next
restart loses. Go queues them on the persistence lanes; one that fails its three attempts is held by
the worker (`persist.QueueWrite`, `persist.RetryWrite`) and run again on a one-minute tick, when its
owner's next write is queued, before a wait that names the owner (a selection of the character), and
as the worker closes. Its owner's later writes of this kind wait behind it in order, while other
owners of the lane go on, so a statement the database refuses for good holds back that one owner's
writes until shutdown. A buffer scheme refused for its data (two names the table's collation reads
as one) is logged and left out, not held, since a player can cause that at will; so is a board or
clan hall row whose key is stored already or whose data its columns refuse, a shortcut with a
negative slot or action id, which stays on the bar for the session, and a macro or bookmark whose
text its columns refuse, which stays in the list for the session. A couple's id is freed
once its row's delete has landed, and the adena a clan hall refunds is paid once the row it settles
is written, however late. The close is bounded: a write that fails its last attempt, or that the
budget does not reach, is logged as `write lost at shutdown`. A paid clan level-up held over a newer
save of the character stores the level alone, since that save carries the SP; a cursed weapon's
release held over a newer save of the whole row takes the weapon and leaves the karma and PK kills.
Every write of a pets row, its autosave included, is queued this way on the control item's lane, so
none lands ahead of an older held one; until they land, a summon restores the pet as they leave its
row, and a new pet name stays taken. A destroyed collar's pets row is deleted once more behind them.
The game-wide services share one lane but hold their writes apart, each under its own owner id
(`persist.RaidPointsOwner` and the ids after it). Their saves of whole state (festival, fishing, Seven
Signs, spawn rows) store it as it stands when they run; a Seven Signs period change goes on after its
save's first attempt, once; and `//reload buylist` is refused while a stock row is held, since the
rows it reads would lack it. The Olympiad and the heroes share one owner id
(`persist.OlympiadOwner`), so an election waits for the nobles' records saved before it. An election
that fails is held too: the era keeps its heroes, none of them claiming its status once the election
was tried, until it lands, and one lost at shutdown, or whose records save was, is run by the next
boot (`olympiad_electing` stays set). A noblesse pass claim is the one write not held, since a
failed one pays nothing and stays open; it waits behind the held ones while its caller does.
`heroes_diary` and `olympiad_fights` have no key, so their inserts skip a row stored already: two
diary entries alike in hero, millisecond, action and parameter are stored as one. A lottery drawing
reads its tickets without waiting for the round's held writes, and counts the tickets the item
persistence has yet to store with the stored ones, so an outage from a ticket's sale to the drawing
does not leave it out; one whose write the pending cap dropped (`task.ItemInstancePendingCap`) is
still missed. A recommendation stores the count its
target then held, unless a higher one is stored, and one still held when the daily refresh is stored
is counted in by the refresh and stores nothing itself. The stored half of the daily refresh is held
too. It subtracts, so it names its day in `server_memo` (`recommend_refresh`) in the same
transaction, and one that landed unreported is not stored again. Until it lands, every
recommendation given is held behind it, and a character entering the world gets the refresh its row
still lacks; a character created or raised a level by then is refreshed as stored when it lands. A paid
skill held over a newer save of the character stores the skill alone, as the paid clan level-up does. An autosave and an admin
full save run the character's held writes first and leave the skill state out while one still fails,
since an older copy of it may be among them. Rows are not read or deleted past a held write: while
one of the character still fails, a selection answers with the character list, a class change ends
with its closing `ActionFailed` and no class changed, an immediate deletion fails with
deletion-failed, and a deletion that falls due leaves the character out of the list and purges it
with a later one. An offline `//set access` level that has to be held, refused itself or behind an
older save or write of the character, is answered then and still lands later. Pinned by
`internal/gameserver/persist/held_test.go`, `tests/clan/held_writes_test.go`,
`TestFailingResidenceWritesAreHeld` (`tests/clan`), `TestHeldInsertsRunAgain` (`data/sql`),
`TestFailedMailAndFavoriteWritesAreHeld` and `TestFailedForumWritesAreHeld` (`tests/bbs`),
`TestRefusedSaleHoldsNothing` (`tests/npcs`), `TestFlagWarRowRefusedByItsKeyHoldsNothing`,
`TestFlagWarNPCWaitsForAHeldRegistration` (`tests/clan`), `TestFailedCoupleDropIsHeld`
(`tests/wedding`), `TestFailedBidWritesAreHeld` and `TestFailedManorSaveIsHeld` (`tests/npcs`),
`TestHeldPetitionWriteKeepsItsChatLines` (`tests/petition`), `TestRefusedSchemeNameHoldsNothing`
(`tests/npcs`), `tests/pets/held_writes_test.go`, `TestPetWritesRunAgain` (`data/sql`),
`tests/character/held_writes_test.go`, `tests/duel/held_state_test.go`,
`tests/skills/held_paid_skill_test.go`, `tests/items/held_recipe_writes_test.go`,
`tests/npcs/held_class_change_test.go`, `tests/admin/held_edits_test.go`,
`held_row_writes_test.go` (`tests/character`, `tests/npcs`), `tests/admin/held_bookmark_test.go`,
`TestHeldPlayerWritesRunAgain` (`data/sql`),
`TestHeldWritesLandAtShutdown` (`tests/lifecycle`), and for the services
`tests/lifecycle/held_service_writes_test.go`, `tests/npcs/held_spawn_stock_test.go`,
`tests/admin/held_cursed_writes_test.go`, `tests/skills/held_release_learn_test.go`,
`tests/olympiad/held_writes_test.go`, `TestHeroElectionReadFailure` (`tests/olympiad`),
`tests/lottery/held_writes_test.go`, `TestLotteryDrawingCountsUnsavedTickets` (`tests/npcs`),
`tests/character/recommendation_refresh_hold_test.go`, `TestHeldServiceWritesRunAgain` and
`TestHeldRecordWritesRunAgain` (`data/sql`).

**Parity exception: an unread skill state is never overwritten** (#5075). When the read of a
character's saved effects and reuse timers fails at selection or at a class change, the reference logs
it, carries on, and its next store replaces the rows with the empty state the session has. Go also lets
the selection or change go on, but marks that class index unread
(`player.Character.MarkSkillStateUnread`): every later save of it this session (autosave, logout,
class change, admin store) leaves the stored rows untouched, until a read of that class index
succeeds. Pinned by `TestFailedSkillStateReadKeepsStoredRows` (`tests/skills`) and
`TestSubclassChangeWithUnreadSkillStateKeepsStoredRows` (`tests/npcs`).

**Parity exception: friend and block lists, petitions and couples are written as they change**
(#4706). The reference keeps them in memory and writes them only at shutdown, so a crash loses every
change of the run. Go queues each change on the persistence lanes when it is made: a relation pair's
row under its lower id (`relation.Manager.writeLocked`), each petition a call changed or dropped under
the petition's id (`petition.Manager.unlock`), and a couple's row under its id. A marriage stores the
couple's row, and waits for it, before either spouse pays, and drops it again when a payment fails,
so a crash never leaves the price paid without the couple (`wedding.Manager.marry`); a row that
cannot be stored marries nobody. The shutdown save stays as a final flush of memory, which holds no
dropped row to put back. Pinned by `TestRelationsWrittenAsChanged` (`tests/social`),
`TestPetitionsWrittenAsChanged`, `TestPetitionDropAndReadWrittenAsChanged` (`tests/petition`),
`TestCouplesWrittenAsMadeAndDissolved`
(`tests/wedding`) and `TestMarriageStoresCoupleBeforePayment` (`internal/gameserver/wedding`).

**Parity exception: a failed petition read stops boot** (#5072). The reference logs the failure and
goes on with the petitions read before it, and its shutdown save then replaces both petition tables
with them, losing every row it never read. Go fails the boot (`app.NewPetitions` returns the load
error), so the stored rows stay as they were. Pinned by `TestBootAbortsWhenPetitionsCannotBeRead` and
`TestPetitionsCleanLoadSavedAtShutdown` (`cmd/gameserver`).

**Parity exception: one-shot script latches and counters are claimed atomically** (#5095). The
reference reads a latch or counter in script memory, acts, and only then sets it, with no
synchronisation, so two hooks raised together on different queues (two talkers, two attackers, two
party deaths) both pass the check: two keys, two fees, two spawn sets, an entrant count past its cap
or short of its entrants. Go claims each such latch before acting, in one step
(`CompareAndExchangeInt`, `AddInt`, `AddIntBounded`, `CompareAndSwapSlot`,
`CompareAndSwapScriptValue`, `BoolCell.CompareAndSwap`, `NPCCell.Reserve`, `NPCMapCell.Reserve`,
`QuestState.CompareAndSetInt`), so the later hook takes the refusal a later sequential talk gets.
A single hook, and later hooks after the latch resets, behave as before; the effect order is kept.
Sites: the Baium stone, the Sailren statue, the Royal Rush key and trigger boxes, the Saint Ninja,
split, summon and Freya secretary leaders, the Frintezza teleporter, Vervato, both Hearts, the Freya
deacon, the LV3 and Elcroki replacement budgets (Elcroki's two counters claimed together), the alone
summon-private respawn budget, berserker roars, the Royal Rush room boss stages, the Freya gardener
debuffs, the LV3 stun steps, Orfen's retreat, Zaken's quarters, the Valakas and Baium damage sums,
the hall keeper counters, Benom's marks, and Q021, Q022, Q023, Q025, Q114,
Q223, Q225, Q227, Q229, Q337, Q348, Q501, Q609/Q615 and the third-class tablets. Pinned by
`TestHeartOfWardingCountsRacingEntrantsOnce`, `TestHeartOfVolcanoRacingEntrantsStopAtTheCap`,
`TestElcrokiRacingPartyDeathsKeepTheBudget`, `TestAttackedSpawnLatchesHoldUnderRacingHits`,
`TestRoyalRushKeyBoxRacingTalksGiveOneKey`, `TestStatueOfShilenRacingLeadersAdmitOneParty`,
`TestFreyaDeaconRacingLeadersPayOnce`, `TestBenomRacingSightingsMarkOnce` (`tests/ai`),
`TestFrintezzaTeleporterRacingLeadersAdmitOneChannel` (`tests/party`),
`TestPrimevalSummonerRacingPayersPayOnce`, `TestQ022RacingWakesCallOneSoul`,
`TestQ025RacingWakesCallOnePawn`, `TestQ501RacingAsksPlaceOneSetOfBoxes`,
`TestThirdClassTabletsRacingTalksCallOneFight` (`tests/quest`), and the primitives' race tests in
`internal/gameserver/model/actor/npc`, `internal/gameserver/model/questlog` and
`internal/gameserver/script`.

**Parity exception: the boss zone permission save is all or nothing** (#4684). The reference empties
`grandboss_list` with `TRUNCATE` and then inserts each zone's players on autocommit, so a save that
fails or times out part way leaves an empty or partial table, and the next boot restores fewer
permissions than the server held. Go clears the table with `DELETE` and writes the rows with
multi-row inserts in one transaction (`BossZoneStore.Save`): a failed or cancelled save commits
nothing and the previous rows stay. Pinned by `TestBossZoneFailedSaveKeepsStoredRows` and
`TestBossZoneSavedPermissionsRestoreAfterRestart` (`tests/character`).

**Parity exception: an Olympiad spectator's ObserverReturn leaves through the stadium path**
(#4955). The reference answers `ObserverReturn` with the observation-tower leave for every observer,
stadium spectators included: it sends `ObserverEnd` and teleports the spectator back, but keeps its
stadium id and sends no `ExOlympiadMode 0`, so the client stays in spectating mode. The spectator
window itself sends `RequestOlympiadObserverEnd`, so only a crafted packet reaches this. Go sends a
stadium spectator's `ObserverReturn` through the same leave as `RequestOlympiadObserverEnd`
(`GameClientLink.observerReturn`): the stadium id is cleared, `ExOlympiadMode 0` is sent, no
`ObserverEnd`, and the player returns to where it left. Tower observers keep the reference path.
Pinned by `TestOlympiadSpectatorObserverReturnLeavesStadium` (`tests/olympiad`).

**Parity exception: manor refund and cost products are 64-bit** (#5115). The reference multiplies two
32-bit values for each crop's rollover refund (amount left times price) and for each product of the
manor cost (seed reference price or crop price times start amount), so above crop rate ~190 the
biggest shipped crop wraps negative: the castle's seed income drops the whole refund, and the admin
manor page shows a negative cost. Go takes each product in 64 bits (`castlemanor.Manager.rolloverLocked`,
`listCost`); seed income still caps at the 32-bit maximum. The wrapped reference values stay in
`testdata/manor.golden`, with Go's expectations in `costDivergences` and the `30000/30000/100000`
rollover case. Pinned by `TestManorCostIsExactPastThe32BitRange` and
`TestRolloverRefundsPastThe32BitRange` (`internal/gameserver/castlemanor`).

**Parity exception: the kill exp/sp level falloff is configurable** (#5638, owner request). The
reference hard-codes it: once the killer (a party: its highest member in range) is more than 5 levels
above the monster, exp and sp are multiplied by 5/6 for every further level. Go reads the gap and the
factor from `server.properties` `KillLevelPenaltyLevelGap` and `KillLevelPenaltyFactor`
(`player.KillLevelFalloff`), validated at load (gap 0 or more, factor in (0, 1]) and taken up by
`//reload config`; missing keys and the shipped values are exactly 5 and 5/6, so a stock config pays
what the reference pays. The drop and spoil level penalty is unchanged. Pinned by
`TestKillFalloffDefaultsKeepStockRewards`, `TestKillFalloffCustomGapAndFactor` (`tests/party`) and
`TestAdminReloadConfigKillFalloffTakesReloadedSettings` (`tests/admin`).

**Parity exception: a ground mover off every layer steps onto the floor it stands over** (#5637).
The reference reads a ground step's floor at the mover's height plus 16 and checks the line from the
layer nearest its own height, so a mover standing on no layer whose biased read finds the layer above
(a swimmer risen past its water zone's top under a deck: seabed -3904, deck -3568, rising to -3751)
fails every step and stays stranded until it teleports. Go applies it to every ground mover that is
off every layer (`Height` at its own height differs from it) and whose biased step is closed: the step
retries on the layer nearest its own height, capped like any step, and goes only when that line is
open too; a step that ends the leg keeps that floor (`walk.Step`, `shared/geo/walk`). A mover standing
on a layer keeps the closed step. Pinned by `TestSwimmerRisenUnderADeckWalksOnTheFloor`,
`TestSwimmerRisenUnderADeckStaysBlockedByWalls` (`tests/character`) and
`TestOffLayerReachedStepEndsOnTheFloor` (`internal/gameserver/model/actor/move`).

**Parity exception: config values are range-checked and missing keys take the shipped values** (#4705,
owner decision). The reference takes any number for the login server's ports, limits and times and
for the game server's `LoginPort`; Go fails boot with an error naming the key when one is out of
range. For a missing `PlayerRateDrop`, `PlayerRateDropItem`, `PlayerRateDropEquip`,
`PlayerRateDropEquipWeapon`, `PlayerDropLimit`, `KarmaRateDrop`, `MaximumWarehouseSlotsForClan` or
`DaysBeforeJoinAClan`, the reference falls back to a value other than the shipped file's; Go takes the
shipped one (0, 0, 0, 0, 0, 40, 200, 1) and still warns. A bool value that is neither `true` nor
`false` still reads false, as in the reference, and is now logged. Pinned by
`TestLoginServerConfigRangeChecksNumericKeys` (`cmd/loginserver`),
`TestGameServerConfigRangeChecksLoginPort`, `TestMissingKeysTakeShippedValues` (`cmd/gameserver`) and
`TestBoolWarnsOnValuesOtherThanTrueOrFalse` (`internal/config`).

**Parity exception: `gsregister` stops on a failed SQL write or delete** (#4705, owner decision). The
reference logs the error and carries on: a registration still writes the hexid file and prints
success, and `clean` and `cleanall` still report the servers dropped. Go ends the session with the
error and a non-zero exit, and prints no success line and writes no hexid file after it. Pinned by
`TestSQLFailureStopsWithError` (`cmd/gsregister`).

**Parity exception: a second `GameServerAuth` on a registered link drops it** (#4671, owner
decision). The reference handles it again: one for another id registers a second server on the same
connection and leaves the first marked online until the login server restarts, so its real owner is
told it is already logged in. Go closes the link without an answer, for the same id or another: the
registered server goes offline and nothing new is registered or stored
(`GameServerLink.onGameServerAuth`). Pinned by `TestGameServerLinkDropsSecondAuth`
(`internal/loginserver`).

**Parity exception: with auto-create off, an unknown account answers like a wrong password** (#4671,
owner decision). The reference counts the attempt and answers `REASON_USER_OR_PASS_WRONG` without a
password check, so the reply and its timing say which accounts exist. Go answers
`REASON_PASS_WRONG`, counts the attempt the same way and checks the password against a fixed hash of
the same bcrypt cost (`ClientLink.refuseUnknownAccount`). A failed account lookup and a
collation-equal spelling of another account's name take the same path. This exception does not apply
with auto-create on. Pinned by `TestClientLinkUnknownAccountAnswersAsWrongPassword`,
`TestNewClientLinkDecoyHashAtPasswordCost` and `TestClientLinkCollationEqualSpellingRefused`
(`internal/loginserver`).

**Parity exception: a macro name or acronym longer than its column is refused** (#4671, owner
decision). The reference checks neither length, so a macro with a name over 40 characters or an
acronym over 4 is listed and then fails to save. Go answers "Invalid macro" before the list holds
it, counting characters as the columns do, not UTF-16 units (`macro.List.Check`). Pinned by
`TestMacroNameAndAcronymFitTheirColumns` (`tests/character`).

**Parity exception: a transfer that would overflow a stack is refused** (#4704, owner decision). The
reference clamps the receiving stack at the 32-bit limit and destroys the excess on private store
deals, warehouse deposits and withdrawals, freight packages and multisell exchanges. Go judges every
row and the adena paid before the first change, rows landing on one stack summed, and refuses the
whole transfer, so nothing moves and nothing is paid (`itemcontainer.Incoming`): silently on private
store, warehouse and freight, with the quantity-exceeded message on multisell. NPC shop sales,
rewards and pickups still stop at the limit. Pinned by
`TestPrivateSellStoreBuyRefusedPastStackLimit`, `TestPrivateBuyStoreSaleRefusedPastStackLimit`
(`tests/trade`), `TestWarehouseDepositRefusedPastStackLimit`,
`TestWarehouseWithdrawRefusedPastStackLimit`, `TestPackageSendRefusedPastStackLimit`,
`TestMultisellRefusedPastStackLimit` and `TestMultisellStackLimitJudgedUnderItemHold`
(`tests/npcs`).

**Parity exception: the Strategy Guide is taken only for a command channel that forms** (#4713,
owner decision). The reference destroys the guide and then forms the channel. Go takes it as the
channel forms, under the party registry's lock and after every other condition holds: a party that
breaks up in between costs nothing, no channel forms unpaid, and of two answers racing to form one
channel only one pays (`party.Registry.JoinChannel`). Pinned by
`TestJoinChannelPaysOnlyAsTheChannelForms`, `TestJoinChannelRacingAnswersPayOnce`
(`internal/gameserver/party`) and `TestChannelGuideDroppedAsTheAnswerLands` (`tests/party`).

**Parity exception: `//petition view` needs only the command's access level** (#4714, owner
decision). The reference also returns without a word unless the viewer is a game master. Go drops
that second gate: the command's access level already decides who may run it, so any level granted
the command opens the petition. Pinned by `TestAdminPetitionViewNeedsOnlyTheCommandRights`
(`tests/petition`).

**Parity exception: `//set tcolor` sets the title color** (#4714, owner decision). The reference
reads the value from the space before it, which never parses, so every call on a player answers the
usage and the command cannot work. Go parses the value as `//set color` does. Pinned by
`TestAdminSetPlayerFields` (`tests/admin`).

**Parity exception: a bad game duration fails the load** (#4687, owner decision). The reference
reads a spawn or private respawn duration with a missing or unknown unit as 0 and clamps a negative
one to 0, so both mean "never respawns", and silently wraps a minute or hour count whose seconds
overflow 32 bits. Go reports each as a data error: a missing or unknown unit, a negative value, and
a duration above `math.MaxInt32` seconds (`textfmt.ParseGameDuration`). `no` still means never, and
an absent or empty value is still 0. The shipped datapack has none of the rejected values. Pinned by
`TestParseGameDuration` (`shared/commons/textfmt`), `TestLoadSpawnlistReportsBadRespawn` and
`TestBuildNPCPrivateReportsBadRespawn` (`shared/data/xml`).

**Parity exception: a new IP ban replaces an expired entry** (#4705, owner decision). The reference
adds a ban only when the address has no entry, so an expired entry still in the list swallows the
new ban. Go replaces it; a ban in force keeps its expiry (`manager.IPBanList.Ban`). Pinned by
`TestIPBanListBanReplacesOnlyExpiredEntry` (`internal/loginserver/data/manager`) and
`TestClientLinkBanReplacesExpiredBanOnOpenConnections` (`internal/loginserver`).

## 4. Design the native Go shape

Search the Go repository for existing domain types, helpers, constructors, fixtures, and package
patterns before creating anything. Reuse the smallest existing mechanism that holds.

Extract the required behavior, then design native Go packages and APIs. Do not preserve class graphs,
singleton patterns, getter walls, or control flow merely because the behavior was discovered there.
Keep interfaces at their consumers and keep network packages limited to orchestration.

Classify the task with [`process-skills.md`](process-skills.md). A routine established-pattern port is
Class B; behavior-critical work uses the concise Class C test-first flow; only a real architecture
choice or ambiguity needs the Class D design and approval flow.

## 5. Implement the bounded unit

- Keep shared datapack assets read-only. Correct the parser or consumer.
- Preserve integer width, byte order, formula order, rejection behavior, and persistence effects.
- When a dependency is not ported, do not hardcode its data or absorb the neighboring subsystem.
  Defer the member only when the remaining unit is still useful and correct; otherwise stop and fix
  the scope.
- Return errors from library code. Let composition roots decide whether boot-time failure is fatal.
- Search `cmd/loginserver/main.go` and `cmd/gameserver/main.go` for the relevant Fx provider, invoke,
  data load, listener, lifecycle hook, or runbook entry. Wire boot behavior when the component must be
  live; otherwise document why it is library-only.

## 6. Verify against the contract

- Non-trivial logic leaves the smallest standard-library test that would fail if the behavior
  regressed.
- Exact formulas use expected values produced by an independent reference probe.
- Loaders compare counts and representative field dumps from the same asset.
- Protocol uses byte fixtures or `cmd/packetdiff`; geodata uses `cmd/geoprobe` where applicable.
- Concurrent code gets a focused race test.
- Run focused checks during implementation, then the final gates in
  [`verification.md`](verification.md).

## 7. Resolve gaps immediately and audit before delivery

Do not postpone this workflow until implementation is complete. When a gap, deferral, divergence, or
out-of-scope item is first identified, pause and complete steps 1–5 before continuing. Repeat the
audit against the final diff before delivery.

For every implementation gap, deferral, divergence, or deliberately out-of-scope item that will
ship:

1. From the outer workspace root, run
   `python3 scripts/agent-tools/issue_search.py '<specific terms>' --state all --limit 10`. The cache
   search covers issue numbers, titles, bodies, comments, labels, states, and milestones; comments
   are evidence, not optional metadata.
2. Fetch each plausible match live with
   `gh issue view <number> -R fatal10110/acis_golang --comments --json number,title,body,comments,state,milestone,labels,url`.
   Cached content is discovery-only.
3. When a live issue covers the gap, reuse it. If its body or milestone is incomplete, amend it in
   place while preserving useful history; never create a duplicate. If it is closed but appears
   unresolved, inspect the closure reason and ask before reopening it.
4. When no issue covers the gap, create one containing: source issue or PR context; observed and
   expected behavior; evidence paths and symbols; why the work is deferred; dependency and Go
   integration point; bounded scope and explicit non-scope; acceptance criteria; verification; and
   related issue, PR, and specification links.
5. Reuse the current issue's milestone when the follow-up belongs to the same workstream. Otherwise
   inspect live open milestones and select the one whose documented scope owns the work. Ask instead
   of creating an unassigned or guessed issue when ownership is ambiguous.

Link the existing, amended, or created issue from the current issue or pull request and report its
number in the completion summary. Creating and amending required follow-ups is authorized by the
repository instructions; closing, reopening, or changing unrelated issues still requires explicit
authorization.

Record exactly one compact result in the pull request and final response:

- `Gap audit: no shipped gaps`; or
- `Gap audit: <gap> -> #<issue> (OPEN, comments checked, milestone <name>)` for every shipped gap.

Update `.agent-cache/` only for reusable confirmed findings that future work cannot recover cheaply
from the issue, pull request, code, or specifications. Update an existing report instead of creating
a duplicate.

## 8. Deliver issue implementations

Unless the user explicitly requests local-only work, an issue implementation is incomplete until it
is delivered. After all required gates pass, use a non-`main` branch (default `codex/` prefix), stage
only in-scope files, create a buildable commit, push it, and open a draft pull request against `main`.
Include tests and oracle evidence, the issue-closing keyword, and links for deferred gaps. If branch
safety, credentials, network access, or a required gate blocks delivery, report that exact blocker
instead of claiming completion. Never close the issue directly or merge the pull request without
explicit authorization.
