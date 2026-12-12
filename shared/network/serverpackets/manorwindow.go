package serverpackets

import (
	"github.com/fatal10110/acis_golang/shared/opcode"
	"github.com/fatal10110/acis_golang/shared/wire"
)

// The wire sizes of one row of each manor information and setting window.
const (
	seedInfoSize    = 30
	cropInfoSize    = 31
	manorCropSize   = 26
	seedSettingSize = 50
	cropSettingSize = 52
)

// ManorSeedRewards is a seed's level and its two reward items.
type ManorSeedRewards struct {
	Level   int32
	Reward1 int32
	Reward2 int32
}

func writeSeedRewards(w *wire.Writer, s ManorSeedRewards) {
	w.WriteInt32(s.Level)
	w.WriteUint8(1)
	w.WriteInt32(s.Reward1)
	w.WriteUint8(1)
	w.WriteInt32(s.Reward2)
}

func (r *reader) seedRewards() ManorSeedRewards {
	s := ManorSeedRewards{Level: r.ReadInt32()}
	r.fixedByte(1)
	s.Reward1 = r.ReadInt32()
	r.fixedByte(1)
	s.Reward2 = r.ReadInt32()
	return s
}

// SeedInfo is one seed a castle sells over a manor period: StartAmount at
// Price, Amount of them left.
type SeedInfo struct {
	ID          int32
	Amount      int32
	StartAmount int32
	Price       int32
	Rewards     ManorSeedRewards
}

// EncodeSeedInfo writes one ExShowSeedInfo row.
func EncodeSeedInfo(w *wire.Writer, s SeedInfo) {
	w.WriteInt32(s.ID)
	w.WriteInt32(s.Amount)
	w.WriteInt32(s.StartAmount)
	w.WriteInt32(s.Price)
	writeSeedRewards(w, s.Rewards)
}

// CropInfo is one crop a castle buys over a manor period, paid with reward
// type RewardType.
type CropInfo struct {
	ID          int32
	Amount      int32
	StartAmount int32
	Price       int32
	RewardType  uint8
	Rewards     ManorSeedRewards
}

// EncodeCropInfo writes one ExShowCropInfo row.
func EncodeCropInfo(w *wire.Writer, c CropInfo) {
	w.WriteInt32(c.ID)
	w.WriteInt32(c.Amount)
	w.WriteInt32(c.StartAmount)
	w.WriteInt32(c.Price)
	w.WriteUint8(c.RewardType)
	writeSeedRewards(w, c.Rewards)
}

// ExShowSeedInfo is the seeds a castle sells over a period; HideButtons hides
// the window's purchase buttons.
type ExShowSeedInfo struct {
	ManorID     int32
	HideButtons bool
	Seeds       []SeedInfo
}

// EncodeExShowSeedInfo writes an ExShowSeedInfo payload.
func EncodeExShowSeedInfo(w *wire.Writer, p ExShowSeedInfo) {
	EncodeExShowSeedInfoHead(w, p.ManorID, p.HideButtons, len(p.Seeds))
	for _, s := range p.Seeds {
		EncodeSeedInfo(w, s)
	}
}

// EncodeExShowSeedInfoHead writes an ExShowSeedInfo up to its rows, which the
// sender then writes with EncodeSeedInfo.
func EncodeExShowSeedInfoHead(w *wire.Writer, manorID int32, hideButtons bool, rows int) {
	writeManorInfoHead(w, opcode.GameServerExShowSeedInfo, manorID, hideButtons, rows)
}

// DecodeExShowSeedInfo parses an ExShowSeedInfo payload.
func DecodeExShowSeedInfo(payload []byte) (ExShowSeedInfo, error) {
	r := newExtendedReader("ExShowSeedInfo", opcode.GameServerExShowSeedInfo, payload)
	p := ExShowSeedInfo{HideButtons: r.byteFlag(), ManorID: r.ReadInt32()}
	r.fixed(0)
	p.Seeds = rows(&r, seedInfoSize, func() SeedInfo {
		return SeedInfo{ID: r.ReadInt32(), Amount: r.ReadInt32(), StartAmount: r.ReadInt32(), Price: r.ReadInt32(), Rewards: r.seedRewards()}
	})
	return decoded(&r, p)
}

// ExShowCropInfo is the crops a castle buys over a period; HideButtons hides
// the window's sale buttons.
type ExShowCropInfo struct {
	ManorID     int32
	HideButtons bool
	Crops       []CropInfo
}

// EncodeExShowCropInfo writes an ExShowCropInfo payload.
func EncodeExShowCropInfo(w *wire.Writer, p ExShowCropInfo) {
	EncodeExShowCropInfoHead(w, p.ManorID, p.HideButtons, len(p.Crops))
	for _, c := range p.Crops {
		EncodeCropInfo(w, c)
	}
}

// EncodeExShowCropInfoHead writes an ExShowCropInfo up to its rows, which the
// sender then writes with EncodeCropInfo.
func EncodeExShowCropInfoHead(w *wire.Writer, manorID int32, hideButtons bool, rows int) {
	writeManorInfoHead(w, opcode.GameServerExShowCropInfo, manorID, hideButtons, rows)
}

// DecodeExShowCropInfo parses an ExShowCropInfo payload.
func DecodeExShowCropInfo(payload []byte) (ExShowCropInfo, error) {
	r := newExtendedReader("ExShowCropInfo", opcode.GameServerExShowCropInfo, payload)
	p := ExShowCropInfo{HideButtons: r.byteFlag(), ManorID: r.ReadInt32()}
	r.fixed(0)
	p.Crops = rows(&r, cropInfoSize, func() CropInfo {
		return CropInfo{ID: r.ReadInt32(), Amount: r.ReadInt32(), StartAmount: r.ReadInt32(), Price: r.ReadInt32(), RewardType: r.ReadUint8(), Rewards: r.seedRewards()}
	})
	return decoded(&r, p)
}

func writeManorInfoHead(w *wire.Writer, sub uint16, manorID int32, hideButtons bool, rows int) {
	writeExtended(w, sub)
	writeByteFlag(w, hideButtons)
	w.WriteInt32(manorID)
	w.WriteInt32(0)
	w.WriteInt32(int32(rows))
}

// ManorCrop is one crop of the manor: its level, the seed's and the crop's
// reference prices and the reward items.
type ManorCrop struct {
	CropID             int32
	Level              int32
	SeedReferencePrice int32
	CropReferencePrice int32
	Reward1            int32
	Reward2            int32
}

// EncodeManorCrop writes one ExShowManorDefaultInfo row.
func EncodeManorCrop(w *wire.Writer, c ManorCrop) {
	w.WriteInt32(c.CropID)
	w.WriteInt32(c.Level)
	w.WriteInt32(c.SeedReferencePrice)
	w.WriteInt32(c.CropReferencePrice)
	w.WriteUint8(1)
	w.WriteInt32(c.Reward1)
	w.WriteUint8(1)
	w.WriteInt32(c.Reward2)
}

// ExShowManorDefaultInfo is the manor's crops, one seed each; HideButtons
// hides the window's buttons.
type ExShowManorDefaultInfo struct {
	HideButtons bool
	Crops       []ManorCrop
}

// EncodeExShowManorDefaultInfo writes an ExShowManorDefaultInfo payload.
func EncodeExShowManorDefaultInfo(w *wire.Writer, p ExShowManorDefaultInfo) {
	EncodeExShowManorDefaultInfoHead(w, p.HideButtons, len(p.Crops))
	for _, c := range p.Crops {
		EncodeManorCrop(w, c)
	}
}

// EncodeExShowManorDefaultInfoHead writes an ExShowManorDefaultInfo up to its
// rows, which the sender then writes with EncodeManorCrop.
func EncodeExShowManorDefaultInfoHead(w *wire.Writer, hideButtons bool, rows int) {
	writeExtended(w, opcode.GameServerExShowManorDefaultInfo)
	writeByteFlag(w, hideButtons)
	w.WriteInt32(int32(rows))
}

// DecodeExShowManorDefaultInfo parses an ExShowManorDefaultInfo payload.
func DecodeExShowManorDefaultInfo(payload []byte) (ExShowManorDefaultInfo, error) {
	r := newExtendedReader("ExShowManorDefaultInfo", opcode.GameServerExShowManorDefaultInfo, payload)
	p := ExShowManorDefaultInfo{HideButtons: r.byteFlag()}
	p.Crops = rows(&r, manorCropSize, func() ManorCrop {
		c := ManorCrop{CropID: r.ReadInt32(), Level: r.ReadInt32(), SeedReferencePrice: r.ReadInt32(), CropReferencePrice: r.ReadInt32()}
		r.fixedByte(1)
		c.Reward1 = r.ReadInt32()
		r.fixedByte(1)
		c.Reward2 = r.ReadInt32()
		return c
	})
	return decoded(&r, p)
}

// SeedPeriod is what a castle set for a seed over one period; the zero value
// is nothing set.
type SeedPeriod struct {
	StartAmount int32
	Price       int32
}

// SeedSetting is one row of the seed setting window: the seed, how many the
// castle may sell, the reference price and price bounds, and the settings of
// the running and the next period.
type SeedSetting struct {
	SeedID         int32
	Rewards        ManorSeedRewards
	Limit          int32
	ReferencePrice int32
	MinPrice       int32
	MaxPrice       int32
	Current        SeedPeriod
	Next           SeedPeriod
}

// EncodeSeedSetting writes one ExShowSeedSetting row.
func EncodeSeedSetting(w *wire.Writer, s SeedSetting) {
	w.WriteInt32(s.SeedID)
	writeSeedRewards(w, s.Rewards)
	w.WriteInt32(s.Limit)
	w.WriteInt32(s.ReferencePrice)
	w.WriteInt32(s.MinPrice)
	w.WriteInt32(s.MaxPrice)
	w.WriteInt32(s.Current.StartAmount)
	w.WriteInt32(s.Current.Price)
	w.WriteInt32(s.Next.StartAmount)
	w.WriteInt32(s.Next.Price)
}

// ExShowSeedSetting is a castle's seed setting window.
type ExShowSeedSetting struct {
	ManorID int32
	Seeds   []SeedSetting
}

// EncodeExShowSeedSetting writes an ExShowSeedSetting payload.
func EncodeExShowSeedSetting(w *wire.Writer, p ExShowSeedSetting) {
	EncodeExShowSeedSettingHead(w, p.ManorID, len(p.Seeds))
	for _, s := range p.Seeds {
		EncodeSeedSetting(w, s)
	}
}

// EncodeExShowSeedSettingHead writes an ExShowSeedSetting up to its rows,
// which the sender then writes with EncodeSeedSetting.
func EncodeExShowSeedSettingHead(w *wire.Writer, manorID int32, rows int) {
	writeExtended(w, opcode.GameServerExShowSeedSetting)
	w.WriteInt32(manorID)
	w.WriteInt32(int32(rows))
}

// DecodeExShowSeedSetting parses an ExShowSeedSetting payload.
func DecodeExShowSeedSetting(payload []byte) (ExShowSeedSetting, error) {
	r := newExtendedReader("ExShowSeedSetting", opcode.GameServerExShowSeedSetting, payload)
	p := ExShowSeedSetting{ManorID: r.ReadInt32()}
	p.Seeds = rows(&r, seedSettingSize, func() SeedSetting {
		return SeedSetting{
			SeedID: r.ReadInt32(), Rewards: r.seedRewards(), Limit: r.ReadInt32(), ReferencePrice: r.ReadInt32(),
			MinPrice: r.ReadInt32(), MaxPrice: r.ReadInt32(),
			Current: SeedPeriod{StartAmount: r.ReadInt32(), Price: r.ReadInt32()},
			Next:    SeedPeriod{StartAmount: r.ReadInt32(), Price: r.ReadInt32()},
		}
	})
	return decoded(&r, p)
}

// CropPeriod is what a castle set for a crop over one period; the zero value
// is nothing set.
type CropPeriod struct {
	StartAmount int32
	Price       int32
	RewardType  uint8
}

// CropSetting is one row of the crop setting window: the crop, how many the
// castle may buy, the price bounds, and the settings of the running and the
// next period. The window shows no reference price.
type CropSetting struct {
	CropID   int32
	Rewards  ManorSeedRewards
	Limit    int32
	MinPrice int32
	MaxPrice int32
	Current  CropPeriod
	Next     CropPeriod
}

// EncodeCropSetting writes one ExShowCropSetting row.
func EncodeCropSetting(w *wire.Writer, c CropSetting) {
	w.WriteInt32(c.CropID)
	writeSeedRewards(w, c.Rewards)
	w.WriteInt32(c.Limit)
	w.WriteInt32(0)
	w.WriteInt32(c.MinPrice)
	w.WriteInt32(c.MaxPrice)
	writeCropPeriod(w, c.Current)
	writeCropPeriod(w, c.Next)
}

func writeCropPeriod(w *wire.Writer, p CropPeriod) {
	w.WriteInt32(p.StartAmount)
	w.WriteInt32(p.Price)
	w.WriteUint8(p.RewardType)
}

func (r *reader) cropPeriod() CropPeriod {
	return CropPeriod{StartAmount: r.ReadInt32(), Price: r.ReadInt32(), RewardType: r.ReadUint8()}
}

// ExShowCropSetting is a castle's crop setting window.
type ExShowCropSetting struct {
	ManorID int32
	Crops   []CropSetting
}

// EncodeExShowCropSetting writes an ExShowCropSetting payload.
func EncodeExShowCropSetting(w *wire.Writer, p ExShowCropSetting) {
	EncodeExShowCropSettingHead(w, p.ManorID, len(p.Crops))
	for _, c := range p.Crops {
		EncodeCropSetting(w, c)
	}
}

// EncodeExShowCropSettingHead writes an ExShowCropSetting up to its rows,
// which the sender then writes with EncodeCropSetting.
func EncodeExShowCropSettingHead(w *wire.Writer, manorID int32, rows int) {
	writeExtended(w, opcode.GameServerExShowCropSetting)
	w.WriteInt32(manorID)
	w.WriteInt32(int32(rows))
}

// DecodeExShowCropSetting parses an ExShowCropSetting payload.
func DecodeExShowCropSetting(payload []byte) (ExShowCropSetting, error) {
	r := newExtendedReader("ExShowCropSetting", opcode.GameServerExShowCropSetting, payload)
	p := ExShowCropSetting{ManorID: r.ReadInt32()}
	p.Crops = rows(&r, cropSettingSize, func() CropSetting {
		c := CropSetting{CropID: r.ReadInt32(), Rewards: r.seedRewards(), Limit: r.ReadInt32()}
		r.fixed(0)
		c.MinPrice, c.MaxPrice = r.ReadInt32(), r.ReadInt32()
		c.Current, c.Next = r.cropPeriod(), r.cropPeriod()
		return c
	})
	return decoded(&r, p)
}
