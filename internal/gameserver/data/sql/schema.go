package sql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// requiredSchema is every table of the shipped schema the server reads and
// writes, with its columns. The login server's own tables are not part of it,
// nor are the tables the server creates itself at boot.
var requiredSchema = []struct{ table, columns string }{
	{"auctions", "clanhall_id bidder_name clan_oid clan_name max_bid time_bid"},
	{"augmentations", "item_oid attributes skill_id skill_level"},
	{"bbs_favorite", "id player_id title bypass date"},
	{"bbs_forum", "id type access owner_id"},
	{"bbs_mail", "id receiver_id sender_id location recipients subject message sent_date is_unread"},
	{"bbs_post", "id owner_name owner_id date topic_id forum_id txt"},
	{"bbs_topic", "id forum_id name date owner_name owner_id"},
	{"bookmarks", "name obj_Id x y z"},
	{"buffer_schemes", "object_id scheme_name skills"},
	{"buylists", "buylist_id item_id count next_restock_time"},
	{"castle", "id currentTaxPercent nextTaxPercent treasury taxRevenue seedIncome siegeDate regTimeOver " +
		"certificates"},
	{"castle_doorupgrade", "doorId hp castleId"},
	{"castle_manor_procure", "castle_id crop_id amount start_amount price reward_type next_period"},
	{"castle_manor_production", "castle_id seed_id amount start_amount price next_period"},
	{"castle_trapupgrade", "castleId towerIndex level"},
	{"character_hennas", "char_obj_id symbol_id slot class_index"},
	{"character_macroses", "char_obj_id id icon name descr acronym commands"},
	{"character_memo", "charId var val"},
	{"character_quests", "charId name var value"},
	{"character_raid_points", "char_id boss_id points"},
	{"character_recipebook", "charId recipeId"},
	{"character_recommends", "char_id target_id"},
	{"character_relations", "char_id friend_id relation"},
	{"character_shortcuts", "char_obj_id slot page type id level class_index"},
	{"character_skills", "char_obj_id skill_id skill_level class_index"},
	{"character_skills_save", "char_obj_id skill_id skill_level effect_count effect_cur_time reuse_delay systime " +
		"restore_type class_index buff_index"},
	{"character_subclasses", "char_obj_id class_id exp sp level class_index"},
	{"characters", "account_name obj_Id char_name level maxHp curHp maxCp curCp maxMp curMp face hairStyle " +
		"hairColor sex heading x y z exp expBeforeDeath sp karma pvpkills pkkills clanid race classid " +
		"base_class deletetime title rec_have rec_left accesslevel online onlinetime lastAccess " +
		"wantspeace isin7sdungeon punish_level punish_timer power_grade nobless hero subpledge " +
		"lvl_joined_academy apprentice sponsor varka_ketra_ally clan_join_expiry_time " +
		"clan_create_expiry_time death_penalty_level"},
	{"clan_data", "clan_id clan_name clan_level reputation_score hasCastle ally_id ally_name leader_id " +
		"new_leader_id crest_id crest_large_id ally_crest_id auction_bid_at ally_penalty_expiry_time " +
		"ally_penalty_type char_penalty_expiry_time dissolving_expiry_time enabled notice " +
		"introduction"},
	{"clan_privs", "clan_id ranking privs"},
	{"clan_skills", "clan_id skill_id skill_level"},
	{"clan_subpledges", "clan_id sub_pledge_id name leader_id"},
	{"clan_wars", "clan1 clan2 expiry_time"},
	{"clanhall", "id ownerId paidUntil paid sellerBid sellerName sellerClanName endDate"},
	{"clanhall_flagwar_attackers", "clanhall_id flag npc clan_id"},
	{"clanhall_flagwar_members", "clanhall_id clan_id object_id"},
	{"clanhall_flagwar_owner_npcs", "clanhall_id npc_id clan_id"},
	{"clanhall_functions", "hall_id type lvl lease rate endTime"},
	{"clanhall_siege_attackers", "clanhall_id attacker_id"},
	{"cursed_weapons", "itemId playerId playerKarma playerPkKills nbKills currentStage numberBeforeNextStage " +
		"hungryTime endTime"},
	{"fishing_championship", "player_name fish_length rewarded"},
	{"games", "id idnr number1 number2 prize newprize prize1 prize2 prize3 enddate finished"},
	{"grandboss_list", "player_id zone"},
	{"heroes", "char_id class_id count played active message"},
	{"heroes_diary", "char_id time action param"},
	{"items", "owner_id object_id item_id count enchant_level loc loc_data custom_type1 custom_type2 " +
		"mana_left time"},
	{"items_on_ground", "object_id item_id count enchant_level x y z time"},
	{"mdt_bets", "lane_id bet"},
	{"mdt_history", "race_id first second odd_rate"},
	{"mods_wedding", "id requesterId partnerId"},
	{"olympiad_fights", "charOneId charTwoId charOneClass charTwoClass winner start time classed"},
	{"olympiad_nobles", "char_id class_id olympiad_points competitions_done competitions_won competitions_lost " +
		"competitions_drawn rewarded"},
	{"olympiad_nobles_eom", "char_id class_id olympiad_points competitions_done competitions_won competitions_lost " +
		"competitions_drawn"},
	{"petition", "oid type petitioner_oid submit_date content is_unread state rate feedback responders"},
	{"petition_message", "id petition_oid player_oid type player_name content"},
	{"pets", "item_obj_id name level curHp curMp exp sp fed"},
	{"rainbowsprings_attacker_list", "clanId war_decrees_count"},
	{"server_memo", "var value"},
	{"seven_signs", "char_obj_id cabal seal red_stones green_stones blue_stones ancient_adena_amount " +
		"contribution_score"},
	{"seven_signs_festival", "festivalId cabal cycle date score members"},
	{"seven_signs_status", "id current_cycle festival_cycle active_period date previous_winner dawn_stone_score " +
		"dawn_festival_score dusk_stone_score dusk_festival_score avarice_owner gnosis_owner " +
		"strife_owner avarice_dawn_score gnosis_dawn_score strife_dawn_score avarice_dusk_score " +
		"gnosis_dusk_score strife_dusk_score accumulated_bonus0 accumulated_bonus1 accumulated_bonus2 " +
		"accumulated_bonus3 accumulated_bonus4"},
	{"siege_clans", "castle_id clan_id type"},
	{"spawn_data", "name status current_hp current_mp loc_x loc_y loc_z heading db_value respawn_time"},
}

// CheckSchema refuses a database that lacks any table or column of
// requiredSchema, naming all of them in one error. It ignores any other table
// or column, and changes nothing.
func CheckSchema(ctx context.Context, db *sql.DB) error {
	present, err := columnsByTable(ctx, db)
	if err != nil {
		return fmt.Errorf("read database schema: %w", err)
	}
	var missing []string
	for _, t := range requiredSchema {
		columns, ok := present[t.table]
		if !ok {
			missing = append(missing, "table "+t.table)
			continue
		}
		for _, column := range strings.Fields(t.columns) {
			// Column names are matched without letter case, as MariaDB does.
			if !columns[strings.ToLower(column)] {
				missing = append(missing, "column "+t.table+"."+column)
			}
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("database schema lacks %s; add them as the datapack's sql/<table>.sql files define them",
			strings.Join(missing, ", "))
	}
	return nil
}

// columnsByTable returns the columns of each table of db, lower-cased.
func columnsByTable(ctx context.Context, db *sql.DB) (map[string]map[string]bool, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT table_name, column_name FROM information_schema.columns WHERE table_schema = DATABASE()`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tables := map[string]map[string]bool{}
	for rows.Next() {
		var table, column string
		if err := rows.Scan(&table, &column); err != nil {
			return nil, err
		}
		if tables[table] == nil {
			tables[table] = map[string]bool{}
		}
		tables[table][strings.ToLower(column)] = true
	}
	return tables, rows.Err()
}

// secondaryIndexes are the indexes the server's reads and writes need
// beyond the shipped schema, which keys items and characters by object id
// only: without them every read of a character's items, of an account's
// characters or of a character by name scans the whole table, and so does
// the clearing of a departing clan member's apprentice and sponsor links,
// which then locks every character row until it commits. Each index is
// named after its column.
var secondaryIndexes = []struct{ table, column string }{
	{"items", "owner_id"},
	{"characters", "account_name"},
	{"characters", "char_name"},
	{"characters", "apprentice"},
	{"characters", "sponsor"},
}

// EnsureIndexes adds each secondary index db lacks. A column that already
// leads an index, whatever its name, counts as indexed, so a database that
// has one, added at an earlier boot or by hand, is not altered again. The
// step only ever adds an index; it never drops or changes one. Adding one to
// a large table rebuilds it once, at the first boot that finds it missing.
// It refuses a database whose name columns tell letter cases apart
// (caseFoldedColumns), so no index is added to one.
func EnsureIndexes(ctx context.Context, db *sql.DB) error {
	if err := checkCaseFolded(ctx, db); err != nil {
		return err
	}
	for _, ix := range secondaryIndexes {
		var n int
		if err := db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM information_schema.statistics
			 WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ? AND seq_in_index = 1`,
			ix.table, ix.column).Scan(&n); err != nil {
			return fmt.Errorf("read indexes of %s: %w", ix.table, err)
		}
		if n > 0 {
			continue
		}
		stmt := fmt.Sprintf("CREATE INDEX IF NOT EXISTS `%s` ON `%s` (`%s`)", ix.column, ix.table, ix.column)
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("add index %s(%s): %w", ix.table, ix.column, err)
		}
	}
	return nil
}

// caseFoldedColumns are the name columns matched by their own comparison,
// which must ignore letter case: character and account names are
// case-insensitive, so a name differing only in case is the same name.
var caseFoldedColumns = []struct{ table, column string }{
	{"characters", "char_name"},
	{"characters", "account_name"},
}

// checkCaseFolded refuses a database where a caseFoldedColumns column has a
// collation that does not fold case (one not ending in _ci).
func checkCaseFolded(ctx context.Context, db *sql.DB) error {
	for _, col := range caseFoldedColumns {
		var collation sql.NullString
		if err := db.QueryRowContext(ctx,
			`SELECT collation_name FROM information_schema.columns
			 WHERE table_schema = DATABASE() AND table_name = ? AND column_name = ?`,
			col.table, col.column).Scan(&collation); err != nil {
			return fmt.Errorf("read collation of %s.%s: %w", col.table, col.column, err)
		}
		if !strings.HasSuffix(collation.String, "_ci") {
			return fmt.Errorf("%s.%s has collation %q, which tells letter cases apart; names need a case-insensitive (_ci) collation",
				col.table, col.column, collation.String)
		}
	}
	return nil
}
