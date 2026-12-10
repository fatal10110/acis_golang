package formulas

import "testing"

// Each input below is one where a fused multiply-add gives a different float
// than rounding the product first, which is the required result. A build only
// fuses on arm64 or with GOAMD64=v3, so only those builds can fail here. The
// inputs come from table values so the compiler cannot fold them.
func TestFormulasRoundEveryProduct(t *testing.T) {
	cases := []struct {
		name string
		in   []float64
		eval func(in []float64) float64
		want float64
	}{
		{
			name: "critical attack adds the critical power to a rounded product",
			in:   []float64{2200, 1.44, 92, 300, 1},
			eval: func(in []float64) float64 {
				return PhysicalAttackDamage(PhysicalAttackInput{
					AttackPower: in[0], WeaponVulnMul: in[1], CritDamageAddBase: in[2], Defence: in[3], Crit: true,
					CritDamageMul: in[4], CritDamagePosMul: in[4], CritVulnMul: in[4],
					PosMul: in[4], RandomMul: in[4], RaceMul: in[4], PvPMul: in[4], ElementalMul: in[4],
				})
			},
			want: 1632.3007555555557,
		},
		{
			name: "fatal power",
			in:   []float64{2662, 0.12},
			eval: func(in []float64) float64 { return SkillPowerFor("FATAL", in[0], in[1]) },
			want: 10559.235595409293,
		},
		{
			name: "soulshot physical skill",
			in:   []float64{359, 553, 300, 1},
			eval: func(in []float64) float64 {
				return PhysicalSkillDamage(PhysicalSkillInput{
					AttackPower: in[0], SkillPower: in[1], Defence: in[2], SoulShot: true,
					RandomMul: in[3], RaceMul: in[3], PvPMul: in[3], ElementalMul: in[3], WeaponVulnMul: in[3],
				})
			},
			want: 329.9090666666667,
		},
		{
			name: "blow",
			in:   []float64{1922, 1771, 0.67, 841.51, 300, 1},
			eval: func(in []float64) float64 {
				return BlowDamage(BlowInput{
					AttackPower: in[0], SkillPower: in[1], DaggerVulnMul: in[2], CritDamageAddBase: in[3], Defence: in[4],
					CritDamageMul: in[5], RandomMul: in[5], CritDamagePosMul: in[5], PosMul: in[5], CritVulnMul: in[5],
				})
			},
			want: 1930.9982999999995,
		},
		{
			name: "magic landing on the threshold does not land",
			in:   []float64{746, 0.71, 1144, 0.0768658206706244},
			eval: func(in []float64) float64 {
				if MagicAffected(MagicAffectedInput{MAtk: in[0], VulnMul: in[1], MDef: in[2], Defended: true}, in[3]) {
					return 1
				}
				return 0
			},
			want: 0,
		},
		{
			name: "revive power with the bonus twenty",
			in:   []float64{1.95, 31},
			eval: func(in []float64) float64 { return RevivePower(in[0], in[1]) },
			want: 80.44999999999999,
		},
		{
			name: "cast break rate",
			in:   []float64{100, 20},
			eval: func(in []float64) float64 { return CastBreakRate(in[0], int(in[1]), nil) },
			want: 29.055512754639892,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.eval(c.in); got != c.want {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}
