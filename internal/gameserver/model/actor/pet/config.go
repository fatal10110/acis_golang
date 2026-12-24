package pet

import (
	"github.com/fatal10110/acis_golang/internal/config"
	"github.com/fatal10110/acis_golang/shared/skill/statbonus"
)

const baseWeightLimit = 34500

// Config holds the operator-tuned pet rates and inventory limits.
type Config struct {
	ExpRate               float64
	SinEaterExpRate       float64
	WeightLimitMultiplier float64
	InventorySlots        int
	FoodRate              int
}

// DefaultConfig returns the shipped pet configuration defaults.
func DefaultConfig() Config {
	return Config{
		ExpRate:               1,
		SinEaterExpRate:       1,
		WeightLimitMultiplier: 1,
		InventorySlots:        12,
		FoodRate:              1,
	}
}

// ConfigFromProperties reads pet configuration from server.properties and
// players.properties; weightLimit is the players' weight limit multiplier,
// which pets share.
func ConfigFromProperties(serverProps, playersProps *config.Properties, weightLimit float64) (Config, error) {
	cfg := DefaultConfig()

	server := config.NewFields(serverProps, "pet server config")
	cfg.ExpRate = server.Float64("PetXpRate", cfg.ExpRate)
	cfg.SinEaterExpRate = server.Float64("SinEaterXpRate", cfg.SinEaterExpRate)
	cfg.FoodRate = server.Int("PetFoodRate", cfg.FoodRate)
	if err := server.Err(); err != nil {
		return Config{}, err
	}

	players := config.NewFields(playersProps, "pet player config")
	cfg.InventorySlots = players.Int("MaximumSlotsForPet", cfg.InventorySlots)
	cfg.WeightLimitMultiplier = weightLimit
	if err := players.Err(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// ScaledExpGain applies cfg's configured experience rate to rawExp.
func (c Config) ScaledExpGain(npcID int, rawExp int64) int64 {
	return ScaledExpGain(npcID, rawExp, c.ExpRate, c.SinEaterExpRate)
}

// BaseWeightLimit returns the carried-weight limit of a pet with CON con
// before its weightLimit stat modifiers apply.
func (c Config) BaseWeightLimit(con int) float64 {
	return baseWeightLimit * statbonus.CONBonus[statbonus.ClampIndex(con)] * c.WeightLimitMultiplier
}
