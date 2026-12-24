package gameservertest

import "github.com/fatal10110/acis_golang/internal/gameserver/killreward"

// WithRewardParties wraps the resolver the suite's hostiles share a kill's
// exp and sp through (default: the players' own parties), so a suite can
// reach a group shape no packet forms yet, such as a command channel,
// whose formation needs a clan.
func WithRewardParties(wrap func(own killreward.Parties) killreward.Parties) Option {
	return func(o *options) { o.rewardPartiesWrap = wrap }
}

func (o *options) rewardParties(own killreward.Parties) killreward.Parties {
	if o.rewardPartiesWrap == nil {
		return own
	}
	return o.rewardPartiesWrap(own)
}

// WithLootChannels wraps the resolver the suite's raid bosses find the
// command channel winning their loot rights through (default: the players'
// own channels), so a suite can reach a channel larger than any packet
// forms cheaply.
func WithLootChannels(wrap func(own killreward.LootChannels) killreward.LootChannels) Option {
	return func(o *options) { o.lootChannelsWrap = wrap }
}

func (o *options) lootChannels(own killreward.LootChannels) killreward.LootChannels {
	if o.lootChannelsWrap == nil {
		return own
	}
	return o.lootChannelsWrap(own)
}
