package game

import (
	"bnszs-data/models"
)

// Stance 模型
type Stance struct {
	models.Record
	StanceType                                    models.StanceSeq `bns:"stance-type;key:true;required:true;max:0" json:"stance-type" xml:"stance-type,attr"`
	Name2                                         string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Initialize                                    bool `bns:"initialize;max:0;default:y" json:"initialize" xml:"initialize,attr"`
	DefaultSp                                     int16 `bns:"default-sp;max:200;default:0" json:"default-sp" xml:"default-sp,attr"`
	MaxSp                                         int16 `bns:"max-sp;max:200;default:0" json:"max-sp" xml:"max-sp,attr"`
	Effect                                        []string `bns:"effect;repeat:4;max:0" json:"effect" xml:"effect,attr"`
	ImpossibleEquip                               bool `bns:"impossible-equip;max:0;default:n" json:"impossible-equip" xml:"impossible-equip,attr"`
	HideWeapon                                    bool `bns:"hide-weapon;max:0;default:n" json:"hide-weapon" xml:"hide-weapon,attr"`
	CloneWeaponAppearanceToLeft                   bool `bns:"clone-weapon-appearance-to-left;max:0;default:n" json:"clone-weapon-appearance-to-left" xml:"clone-weapon-appearance-to-left,attr"`
	TargetAngle                                   []float32 `bns:"target-angle;repeat:4;max:0;default:16" json:"target-angle" xml:"target-angle,attr"`
	TargetBeamWidth                               []float32 `bns:"target-beam-width;repeat:4;max:0;default:1.4" json:"target-beam-width" xml:"target-beam-width,attr"`
	TargetBandFirst                               []float32 `bns:"target-band-first;repeat:4;max:0;default:5.0" json:"target-band-first" xml:"target-band-first,attr"`
	TargetBandSecond                              []float32 `bns:"target-band-second;repeat:4;max:0;default:15.0" json:"target-band-second" xml:"target-band-second,attr"`
	BandCheckLimit                                []int16 `bns:"band-check-limit;repeat:4;min:1;max:3;default:3" json:"band-check-limit" xml:"band-check-limit,attr"`
	TargetChangeDelay                             []float32 `bns:"target-change-delay;repeat:4;max:0;default:1.0" json:"target-change-delay" xml:"target-change-delay,attr"`
	ThresholdMin                                  []float32 `bns:"threshold-min;repeat:4;max:0;default:0.0" json:"threshold-min" xml:"threshold-min,attr"`
	ThresholdMax                                  []float32 `bns:"threshold-max;repeat:4;max:0;default:0.0" json:"threshold-max" xml:"threshold-max,attr"`
	EmptyDelay                                    []float32 `bns:"empty-delay;repeat:4;max:0;default:1.0" json:"empty-delay" xml:"empty-delay,attr"`
	TargetGatherAngle                             float32 `bns:"target-gather-angle;max:0;default:30" json:"target-gather-angle" xml:"target-gather-angle,attr"`
	StunDelay                                     float32 `bns:"stun-delay;max:0;default:1.0" json:"stun-delay" xml:"stun-delay,attr"`
	KneelDelay                                    float32 `bns:"kneel-delay;max:0;default:1.0" json:"kneel-delay" xml:"kneel-delay,attr"`
	DownDelay                                     float32 `bns:"down-delay;max:0;default:1.0" json:"down-delay" xml:"down-delay,attr"`
	MidAirDelay                                   float32 `bns:"mid-air-delay;max:0;default:1.0" json:"mid-air-delay" xml:"mid-air-delay,attr"`
	SwoonDelay                                    float32 `bns:"swoon-delay;max:0;default:1.0" json:"swoon-delay" xml:"swoon-delay,attr"`
	SecondgaugeName                               StanceSecondgaugeName `bns:"secondgauge-name;max:0;default:none" json:"secondgauge-name" xml:"secondgauge-name,attr"`
	SecondgaugeUseType                            StanceSecondgaugeUseType `bns:"secondgauge-use-type;max:0;default:none" json:"secondgauge-use-type" xml:"secondgauge-use-type,attr"`
	CombatModeParticle                            string `bns:"combat-mode-particle;max:256" json:"combat-mode-particle" xml:"combat-mode-particle,attr"`
	CombatModeParticleFollowupTimeMin             float32 `bns:"combat-mode-particle-followup-time-min;max:0;default:0.0" json:"combat-mode-particle-followup-time-min" xml:"combat-mode-particle-followup-time-min,attr"`
	CombatModeParticleFollowupTimeMax             float32 `bns:"combat-mode-particle-followup-time-max;max:0;default:0.0" json:"combat-mode-particle-followup-time-max" xml:"combat-mode-particle-followup-time-max,attr"`
	CombatModeParticleReleaseShow                 string `bns:"combat-mode-particle-release-show;max:256" json:"combat-mode-particle-release-show" xml:"combat-mode-particle-release-show,attr"`
	SoulFighterWeaponParticle                     string `bns:"soul-fighter-weapon-particle;max:256" json:"soul-fighter-weapon-particle" xml:"soul-fighter-weapon-particle,attr"`
	SoulFighterWeaponParticleFollowupTimeMin      float32 `bns:"soul-fighter-weapon-particle-followup-time-min;max:0;default:0.0" json:"soul-fighter-weapon-particle-followup-time-min" xml:"soul-fighter-weapon-particle-followup-time-min,attr"`
	SoulFighterWeaponParticleFollowupTimeMax      float32 `bns:"soul-fighter-weapon-particle-followup-time-max;max:0;default:0.0" json:"soul-fighter-weapon-particle-followup-time-max" xml:"soul-fighter-weapon-particle-followup-time-max,attr"`
	SoulFighterWeaponBuffParticle                 string `bns:"soul-fighter-weapon-buff-particle;max:256" json:"soul-fighter-weapon-buff-particle" xml:"soul-fighter-weapon-buff-particle,attr"`
	SoulFighterWeaponBuffParticleFollowupTimeMin  float32 `bns:"soul-fighter-weapon-buff-particle-followup-time-min;max:0;default:0.0" json:"soul-fighter-weapon-buff-particle-followup-time-min" xml:"soul-fighter-weapon-buff-particle-followup-time-min,attr"`
	SoulFighterWeaponBuffParticleFollowupTimeMax  float32 `bns:"soul-fighter-weapon-buff-particle-followup-time-max;max:0;default:0.0" json:"soul-fighter-weapon-buff-particle-followup-time-max" xml:"soul-fighter-weapon-buff-particle-followup-time-max,attr"`
	SoulFighterWeaponParticleReleaseShow          string `bns:"soul-fighter-weapon-particle-release-show;max:256" json:"soul-fighter-weapon-particle-release-show" xml:"soul-fighter-weapon-particle-release-show,attr"`
	PhantomNotCombatModeParticle                  string `bns:"phantom-not-combat-mode-particle;max:256" json:"phantom-not-combat-mode-particle" xml:"phantom-not-combat-mode-particle,attr"`
	PhantomNotCombatModeParticleFollowupTimeMin   float32 `bns:"phantom-not-combat-mode-particle-followup-time-min;max:0;default:0.0" json:"phantom-not-combat-mode-particle-followup-time-min" xml:"phantom-not-combat-mode-particle-followup-time-min,attr"`
	PhantomNotCombatModeParticleFollowupTimeMax   float32 `bns:"phantom-not-combat-mode-particle-followup-time-max;max:0;default:0.0" json:"phantom-not-combat-mode-particle-followup-time-max" xml:"phantom-not-combat-mode-particle-followup-time-max,attr"`
	PhantomNotCombatModeParticleReleaseShow       string `bns:"phantom-not-combat-mode-particle-release-show;max:256" json:"phantom-not-combat-mode-particle-release-show" xml:"phantom-not-combat-mode-particle-release-show,attr"`
	KungfuFighterWeaponMeshId                     string `bns:"kungfu-fighter-weapon-mesh-id;max:256" json:"kungfu-fighter-weapon-mesh-id" xml:"kungfu-fighter-weapon-mesh-id,attr"`
	KungfuFighterWeaponMeshCol                    []string `bns:"kungfu-fighter-weapon-mesh-col;repeat:3;max:256" json:"kungfu-fighter-weapon-mesh-col" xml:"kungfu-fighter-weapon-mesh-col,attr"`
	KungfuFighterWeaponParticle                   string `bns:"kungfu-fighter-weapon-particle;max:256" json:"kungfu-fighter-weapon-particle" xml:"kungfu-fighter-weapon-particle,attr"`
	KungfuFighterWeaponParticleFollowupTimeMin    float32 `bns:"kungfu-fighter-weapon-particle-followup-time-min;max:0;default:0.0" json:"kungfu-fighter-weapon-particle-followup-time-min" xml:"kungfu-fighter-weapon-particle-followup-time-min,attr"`
	KungfuFighterWeaponParticleFollowupTimeMax    float32 `bns:"kungfu-fighter-weapon-particle-followup-time-max;max:0;default:0.0" json:"kungfu-fighter-weapon-particle-followup-time-max" xml:"kungfu-fighter-weapon-particle-followup-time-max,attr"`
	KungfuFighterWeaponParticleReleaseShow        string `bns:"kungfu-fighter-weapon-particle-release-show;max:256" json:"kungfu-fighter-weapon-particle-release-show" xml:"kungfu-fighter-weapon-particle-release-show,attr"`
	SpGaugeStyle                                  StanceSpGaugeStyle `bns:"sp-gauge-style;max:0;default:none" json:"sp-gauge-style" xml:"sp-gauge-style,attr"`
	SpGaugeNumericVisible                         bool `bns:"sp-gauge-numeric-visible;max:0;default:n" json:"sp-gauge-numeric-visible" xml:"sp-gauge-numeric-visible,attr"`
	SpGaugeFullParticleRef                        string `bns:"sp-gauge-full-particle-ref;max:256" json:"sp-gauge-full-particle-ref" xml:"sp-gauge-full-particle-ref,attr"`
	SpGaugeFullParticleScale                      float32 `bns:"sp-gauge-full-particle-scale;max:0;default:1.0" json:"sp-gauge-full-particle-scale" xml:"sp-gauge-full-particle-scale,attr"`
	SpGaugeChargeParticleRef                      string `bns:"sp-gauge-charge-particle-ref;max:256" json:"sp-gauge-charge-particle-ref" xml:"sp-gauge-charge-particle-ref,attr"`
	SpGaugeChargeParticleScale                    float32 `bns:"sp-gauge-charge-particle-scale;max:0;default:1.0" json:"sp-gauge-charge-particle-scale" xml:"sp-gauge-charge-particle-scale,attr"`
	SpGaugeConsumeParticleRef                     string `bns:"sp-gauge-consume-particle-ref;max:256" json:"sp-gauge-consume-particle-ref" xml:"sp-gauge-consume-particle-ref,attr"`
	SpGaugeConsumeParticleScale                   float32 `bns:"sp-gauge-consume-particle-scale;max:0;default:1.0" json:"sp-gauge-consume-particle-scale" xml:"sp-gauge-consume-particle-scale,attr"`
	SpGaugeChargeObserverParticleRef              string `bns:"sp-gauge-charge-observer-particle-ref;max:256" json:"sp-gauge-charge-observer-particle-ref" xml:"sp-gauge-charge-observer-particle-ref,attr"`
	SpGaugeChargeObserverParticleScale            float32 `bns:"sp-gauge-charge-observer-particle-scale;max:0;default:1.0" json:"sp-gauge-charge-observer-particle-scale" xml:"sp-gauge-charge-observer-particle-scale,attr"`
	SpGaugeConsumeObserverParticleRef             string `bns:"sp-gauge-consume-observer-particle-ref;max:256" json:"sp-gauge-consume-observer-particle-ref" xml:"sp-gauge-consume-observer-particle-ref,attr"`
	SpGaugeConsumeObserverParticleScale           float32 `bns:"sp-gauge-consume-observer-particle-scale;max:0;default:1.0" json:"sp-gauge-consume-observer-particle-scale" xml:"sp-gauge-consume-observer-particle-scale,attr"`
	SummonedFlyingshipAttachmentMeshId            string `bns:"summoned-flyingship-attachment-mesh-id;max:256" json:"summoned-flyingship-attachment-mesh-id" xml:"summoned-flyingship-attachment-mesh-id,attr"`
	SummonedFlyingshipAttachmentMeshCol           []string `bns:"summoned-flyingship-attachment-mesh-col;repeat:3;max:256" json:"summoned-flyingship-attachment-mesh-col" xml:"summoned-flyingship-attachment-mesh-col,attr"`
	SummonedFlyingshipAttachmentMeshAnimset       string `bns:"summoned-flyingship-attachment-mesh-animset;max:256" json:"summoned-flyingship-attachment-mesh-animset" xml:"summoned-flyingship-attachment-mesh-animset,attr"`
	SummonedPresetBodyShapePartValue              int8 `bns:"summoned-preset-body-shape-part-value;max:50;default:0" json:"summoned-preset-body-shape-part-value" xml:"summoned-preset-body-shape-part-value,attr"`
}

// 指定表名
func (Stance) TableName() string {
	return "StanceData.xml"
}

// 指定版本
func (Stance) TableVersion() string {
	return "0.295"
}


// StanceSecondgaugeName 枚举类型定义
type StanceSecondgaugeName string

const (
	StanceSecondgaugeName_NONE StanceSecondgaugeName = "none"
	StanceSecondgaugeName_BLADE StanceSecondgaugeName = "blade"
	StanceSecondgaugeName_SOUL StanceSecondgaugeName = "soul"
	StanceSecondgaugeName_FIGHTING_SPIRIT StanceSecondgaugeName = "fighting-spirit"
	StanceSecondgaugeName_FORCE_ENERGY StanceSecondgaugeName = "force-energy"
	StanceSecondgaugeName_FURY StanceSecondgaugeName = "fury"
	StanceSecondgaugeName_CHAKRA StanceSecondgaugeName = "chakra"
)

func (t *StanceSecondgaugeName) UnmarshalText(text []byte) error {
	*t = StanceSecondgaugeName(string(text))
	return nil
}


// StanceSecondgaugeUseType 枚举类型定义
type StanceSecondgaugeUseType string

const (
	StanceSecondgaugeUseType_NONE StanceSecondgaugeUseType = "none"
	StanceSecondgaugeUseType_USE_SP StanceSecondgaugeUseType = "use-sp"
	StanceSecondgaugeUseType_USE_FP StanceSecondgaugeUseType = "use-fp"
)

func (t *StanceSecondgaugeUseType) UnmarshalText(text []byte) error {
	*t = StanceSecondgaugeUseType(string(text))
	return nil
}


// StanceSpGaugeStyle 枚举类型定义
type StanceSpGaugeStyle string

const (
	StanceSpGaugeStyle_NONE StanceSpGaugeStyle = "none"
	StanceSpGaugeStyle_BALL StanceSpGaugeStyle = "ball"
	StanceSpGaugeStyle_BAR_1 StanceSpGaugeStyle = "bar-1"
	StanceSpGaugeStyle_BAR_2 StanceSpGaugeStyle = "bar-2"
)

func (t *StanceSpGaugeStyle) UnmarshalText(text []byte) error {
	*t = StanceSpGaugeStyle(string(text))
	return nil
}

