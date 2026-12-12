package serverpackets

import (
	"github.com/fatal10110/acis_golang/internal/gameserver/model/manor"
	layout "github.com/fatal10110/acis_golang/shared/network/serverpackets"
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// Extended sub-opcodes of the manor information and setting windows.
const (
	OpcodeExShowSeedInfo         = opcode.GameServerExShowSeedInfo
	OpcodeExShowCropInfo         = opcode.GameServerExShowCropInfo
	OpcodeExShowManorDefaultInfo = opcode.GameServerExShowManorDefaultInfo
	OpcodeExShowSeedSetting      = opcode.GameServerExShowSeedSetting
	OpcodeExShowCropSetting      = opcode.GameServerExShowCropSetting
)

// ManorListing is one seed a castle sells, or one crop it buys, over a
// manor period: StartAmount at Price, Amount of them left, a crop paid
// with reward item Reward of its seed. Seed is the seed it belongs to, the
// zero Seed when the manor table holds none.
type ManorListing struct {
	ID, Amount, StartAmount, Price, Reward int32
	Seed                                   manor.Seed
}

// ManorPeriodSetting is what a castle set for one seed or crop over a
// period: StartAmount at Price, a crop paid with reward type Reward. The
// zero value is nothing set.
type ManorPeriodSetting struct {
	StartAmount, Price, Reward int32
}

// ManorSetting is one row of a castle's seed or crop setting window: the
// seed, the most the castle may sell or buy of it over a period, and what
// it set for the running and the next period.
type ManorSetting struct {
	Seed          manor.Seed
	Limit         int32
	Current, Next ManorPeriodSetting
}

// FrameExShowSeedInfo is the seeds castle manorID sells over a period,
// each with its seed's level and reward items; hideButtons hides the
// window's purchase buttons.
func FrameExShowSeedInfo(manorID int32, hideButtons bool, seeds []ManorListing) wire.Frame {
	w := newWriter()
	layout.EncodeExShowSeedInfoHead(w, manorID, hideButtons, len(seeds))
	for _, s := range seeds {
		layout.EncodeSeedInfo(w, layout.SeedInfo{ID: s.ID, Amount: s.Amount, StartAmount: s.StartAmount, Price: s.Price, Rewards: seedRewards(s.Seed)})
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExShowCropInfo is the crops castle manorID buys over a period, each
// with its reward type and its seed's level and reward items; hideButtons
// hides the window's sale buttons.
func FrameExShowCropInfo(manorID int32, hideButtons bool, crops []ManorListing) wire.Frame {
	w := newWriter()
	layout.EncodeExShowCropInfoHead(w, manorID, hideButtons, len(crops))
	for _, c := range crops {
		layout.EncodeCropInfo(w, layout.CropInfo{ID: c.ID, Amount: c.Amount, StartAmount: c.StartAmount, Price: c.Price, RewardType: byte(c.Reward), Rewards: seedRewards(c.Seed)})
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// seedRewards is s's level and its two reward items.
func seedRewards(s manor.Seed) layout.ManorSeedRewards {
	return layout.ManorSeedRewards{Level: int32(s.Level), Reward1: int32(s.Reward1), Reward2: int32(s.Reward2)}
}

// FrameExShowManorDefaultInfo is the manor's crops, one seed each: the
// crop, its level, the seed's and the crop's reference prices and the
// reward items. hideButtons hides the window's buttons.
func FrameExShowManorDefaultInfo(hideButtons bool, crops []manor.Seed) wire.Frame {
	w := newWriter()
	layout.EncodeExShowManorDefaultInfoHead(w, hideButtons, len(crops))
	for _, s := range crops {
		layout.EncodeManorCrop(w, layout.ManorCrop{
			CropID: int32(s.CropID), Level: int32(s.Level),
			SeedReferencePrice: s.SeedReferencePrice, CropReferencePrice: s.CropReferencePrice,
			Reward1: int32(s.Reward1), Reward2: int32(s.Reward2),
		})
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExShowSeedSetting is castle manorID's seed setting window: per
// seed of its manor the seed, its level and reward items, how many the
// castle may sell, the seed's reference price and price bounds, and the
// amount and price set for the running and the next period.
func FrameExShowSeedSetting(manorID int32, rows []ManorSetting) wire.Frame {
	w := newWriter()
	layout.EncodeExShowSeedSettingHead(w, manorID, len(rows))
	for _, r := range rows {
		layout.EncodeSeedSetting(w, layout.SeedSetting{
			SeedID: int32(r.Seed.SeedID), Rewards: seedRewards(r.Seed), Limit: r.Limit,
			ReferencePrice: r.Seed.SeedReferencePrice, MinPrice: r.Seed.SeedMinPrice(), MaxPrice: r.Seed.SeedMaxPrice(),
			Current: layout.SeedPeriod{StartAmount: r.Current.StartAmount, Price: r.Current.Price},
			Next:    layout.SeedPeriod{StartAmount: r.Next.StartAmount, Price: r.Next.Price},
		})
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

// FrameExShowCropSetting is castle manorID's crop setting window: per seed
// of its manor the crop, its level and reward items, how many the castle
// may buy, the crop's price bounds, and the amount, price and reward type
// set for the running and the next period. The window shows no reference
// price: that field is 0.
func FrameExShowCropSetting(manorID int32, rows []ManorSetting) wire.Frame {
	w := newWriter()
	layout.EncodeExShowCropSettingHead(w, manorID, len(rows))
	for _, r := range rows {
		layout.EncodeCropSetting(w, layout.CropSetting{
			CropID: int32(r.Seed.CropID), Rewards: seedRewards(r.Seed), Limit: r.Limit,
			MinPrice: r.Seed.CropMinPrice(), MaxPrice: r.Seed.CropMaxPrice(),
			Current: cropPeriod(r.Current), Next: cropPeriod(r.Next),
		})
	}
	return wire.OwnedFrame(w.Frame(), w, releaseFrameWriter)
}

func cropPeriod(p ManorPeriodSetting) layout.CropPeriod {
	return layout.CropPeriod{StartAmount: p.StartAmount, Price: p.Price, RewardType: byte(p.Reward)}
}
