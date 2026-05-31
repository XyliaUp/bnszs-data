package game

import (
	"bnszs-data/models"
)

// Skillshow3 模型
type Skillshow3 struct {
	models.Record
	Id                         int32 `bns:"id;key:true;required:true;min:1;max:200000000" json:"id" xml:"id,attr"`
	VariationId                int8 `bns:"variation-id;key:true;required:true;min:-128;max:127" json:"variation-id" xml:"variation-id,attr"`
	PlayPlayerShow             bool `bns:"play-player-show;max:0;default:n" json:"play-player-show" xml:"play-player-show,attr"`
	ForcePlayHitShow           bool `bns:"force-play-hit-show;max:0;default:n" json:"force-play-hit-show" xml:"force-play-hit-show,attr"`
	PlayerCastShow             string `bns:"player-cast-show;max:256" json:"player-cast-show" xml:"player-cast-show,attr"`
	PlayerExecShow1            string `bns:"player-exec-show-1;max:256" json:"player-exec-show-1" xml:"player-exec-show-1,attr"`
	PlayerExecShow2            string `bns:"player-exec-show-2;max:256" json:"player-exec-show-2" xml:"player-exec-show-2,attr"`
	PlayerExecShow3            string `bns:"player-exec-show-3;max:256" json:"player-exec-show-3" xml:"player-exec-show-3,attr"`
	PlayerExecShow4            string `bns:"player-exec-show-4;max:256" json:"player-exec-show-4" xml:"player-exec-show-4,attr"`
	PlayerExecShow5            string `bns:"player-exec-show-5;max:256" json:"player-exec-show-5" xml:"player-exec-show-5,attr"`
	PlayerFireShow1            string `bns:"player-fire-show-1;max:256" json:"player-fire-show-1" xml:"player-fire-show-1,attr"`
	PlayerFireShow2            string `bns:"player-fire-show-2;max:256" json:"player-fire-show-2" xml:"player-fire-show-2,attr"`
	PlayerFireShow3            string `bns:"player-fire-show-3;max:256" json:"player-fire-show-3" xml:"player-fire-show-3,attr"`
	PlayerFireShow4            string `bns:"player-fire-show-4;max:256" json:"player-fire-show-4" xml:"player-fire-show-4,attr"`
	PlayerFireShow5            string `bns:"player-fire-show-5;max:256" json:"player-fire-show-5" xml:"player-fire-show-5,attr"`
	PlayerStopShow             string `bns:"player-stop-show;max:256" json:"player-stop-show" xml:"player-stop-show,attr"`
	ChainType                  Skillshow3ChainType `bns:"chain-type;max:0;default:none-chain" json:"chain-type" xml:"chain-type,attr"`
	CreatePhantomType          Skillshow3CreatePhantomType `bns:"create-phantom-type;max:0;default:none" json:"create-phantom-type" xml:"create-phantom-type,attr"`
	PhantomShootType           Skillshow3PhantomShootType `bns:"phantom-shoot-type;max:0;default:phantom-shoot-right" json:"phantom-shoot-type" xml:"phantom-shoot-type,attr"`
	LynPhantomCount            int8 `bns:"lyn-phantom-count;min:-128;max:127;default:0" json:"lyn-phantom-count" xml:"lyn-phantom-count,attr"`
	SuccessionNextSkill        bool `bns:"succession-next-skill;max:0;default:n" json:"succession-next-skill" xml:"succession-next-skill,attr"`
	ShowKeyResultDamageSignal  bool `bns:"show-key-result-damage-signal;max:0;default:n" json:"show-key-result-damage-signal" xml:"show-key-result-damage-signal,attr"`
	WeaponPrefix               string `bns:"weapon-prefix;max:60" json:"weapon-prefix" xml:"weapon-prefix,attr"`
	CastDurationZeroShowOff    bool `bns:"cast-duration-zero-show-off;max:0;default:n" json:"cast-duration-zero-show-off" xml:"cast-duration-zero-show-off,attr"`
	RangeDecal                 bool `bns:"range-decal;max:0;default:n" json:"range-decal" xml:"range-decal,attr"`
	UseBerserkRangeDecal       bool `bns:"use-berserk-range-decal;max:0;default:n" json:"use-berserk-range-decal" xml:"use-berserk-range-decal,attr"`
	CastShow                   string `bns:"cast-show;max:256" json:"cast-show" xml:"cast-show,attr"`
	ExecShowPlayEnd            bool `bns:"exec-show-play-end;max:0;default:n" json:"exec-show-play-end" xml:"exec-show-play-end,attr"`
	DecalShow1                 string `bns:"decal-show-1;max:256" json:"decal-show-1" xml:"decal-show-1,attr"`
	FireShow1                  string `bns:"fire-show-1;max:256" json:"fire-show-1" xml:"fire-show-1,attr"`
	FireMissShow1              string `bns:"fire-miss-show-1;max:256" json:"fire-miss-show-1" xml:"fire-miss-show-1,attr"`
	ExecShow1                  string `bns:"exec-show-1;max:256" json:"exec-show-1" xml:"exec-show-1,attr"`
	ExecHitShow1               string `bns:"exec-hit-show-1;max:256" json:"exec-hit-show-1" xml:"exec-hit-show-1,attr"`
	ExecImmuneShow1            string `bns:"exec-immune-show-1;max:256" json:"exec-immune-show-1" xml:"exec-immune-show-1,attr"`
	ExecDodgeShow1             string `bns:"exec-dodge-show-1;max:256" json:"exec-dodge-show-1" xml:"exec-dodge-show-1,attr"`
	ExecParryShow1             string `bns:"exec-parry-show-1;max:256" json:"exec-parry-show-1" xml:"exec-parry-show-1,attr"`
	ExecBounceShow1            string `bns:"exec-bounce-show-1;max:256" json:"exec-bounce-show-1" xml:"exec-bounce-show-1,attr"`
	ExecBounceCasterShow1      string `bns:"exec-bounce-caster-show-1;max:256" json:"exec-bounce-caster-show-1" xml:"exec-bounce-caster-show-1,attr"`
	ExecCounterShow1           string `bns:"exec-counter-show-1;max:256" json:"exec-counter-show-1" xml:"exec-counter-show-1,attr"`
	ExecCriticalShow1          string `bns:"exec-critical-show-1;max:256" json:"exec-critical-show-1" xml:"exec-critical-show-1,attr"`
	ReturnShow1                string `bns:"return-show-1;max:256" json:"return-show-1" xml:"return-show-1,attr"`
	DecalShow2                 string `bns:"decal-show-2;max:256" json:"decal-show-2" xml:"decal-show-2,attr"`
	FireShow2                  string `bns:"fire-show-2;max:256" json:"fire-show-2" xml:"fire-show-2,attr"`
	FireMissShow2              string `bns:"fire-miss-show-2;max:256" json:"fire-miss-show-2" xml:"fire-miss-show-2,attr"`
	ExecShow2                  string `bns:"exec-show-2;max:256" json:"exec-show-2" xml:"exec-show-2,attr"`
	ExecHitShow2               string `bns:"exec-hit-show-2;max:256" json:"exec-hit-show-2" xml:"exec-hit-show-2,attr"`
	ExecImmuneShow2            string `bns:"exec-immune-show-2;max:256" json:"exec-immune-show-2" xml:"exec-immune-show-2,attr"`
	ExecDodgeShow2             string `bns:"exec-dodge-show-2;max:256" json:"exec-dodge-show-2" xml:"exec-dodge-show-2,attr"`
	ExecParryShow2             string `bns:"exec-parry-show-2;max:256" json:"exec-parry-show-2" xml:"exec-parry-show-2,attr"`
	ExecBounceShow2            string `bns:"exec-bounce-show-2;max:256" json:"exec-bounce-show-2" xml:"exec-bounce-show-2,attr"`
	ExecBounceCasterShow2      string `bns:"exec-bounce-caster-show-2;max:256" json:"exec-bounce-caster-show-2" xml:"exec-bounce-caster-show-2,attr"`
	ExecCounterShow2           string `bns:"exec-counter-show-2;max:256" json:"exec-counter-show-2" xml:"exec-counter-show-2,attr"`
	ExecCriticalShow2          string `bns:"exec-critical-show-2;max:256" json:"exec-critical-show-2" xml:"exec-critical-show-2,attr"`
	ReturnShow2                string `bns:"return-show-2;max:256" json:"return-show-2" xml:"return-show-2,attr"`
	DecalShow3                 string `bns:"decal-show-3;max:256" json:"decal-show-3" xml:"decal-show-3,attr"`
	FireShow3                  string `bns:"fire-show-3;max:256" json:"fire-show-3" xml:"fire-show-3,attr"`
	FireMissShow3              string `bns:"fire-miss-show-3;max:256" json:"fire-miss-show-3" xml:"fire-miss-show-3,attr"`
	ExecShow3                  string `bns:"exec-show-3;max:256" json:"exec-show-3" xml:"exec-show-3,attr"`
	ExecHitShow3               string `bns:"exec-hit-show-3;max:256" json:"exec-hit-show-3" xml:"exec-hit-show-3,attr"`
	ExecImmuneShow3            string `bns:"exec-immune-show-3;max:256" json:"exec-immune-show-3" xml:"exec-immune-show-3,attr"`
	ExecDodgeShow3             string `bns:"exec-dodge-show-3;max:256" json:"exec-dodge-show-3" xml:"exec-dodge-show-3,attr"`
	ExecParryShow3             string `bns:"exec-parry-show-3;max:256" json:"exec-parry-show-3" xml:"exec-parry-show-3,attr"`
	ExecBounceShow3            string `bns:"exec-bounce-show-3;max:256" json:"exec-bounce-show-3" xml:"exec-bounce-show-3,attr"`
	ExecBounceCasterShow3      string `bns:"exec-bounce-caster-show-3;max:256" json:"exec-bounce-caster-show-3" xml:"exec-bounce-caster-show-3,attr"`
	ExecCounterShow3           string `bns:"exec-counter-show-3;max:256" json:"exec-counter-show-3" xml:"exec-counter-show-3,attr"`
	ExecCriticalShow3          string `bns:"exec-critical-show-3;max:256" json:"exec-critical-show-3" xml:"exec-critical-show-3,attr"`
	ReturnShow3                string `bns:"return-show-3;max:256" json:"return-show-3" xml:"return-show-3,attr"`
	DecalShow4                 string `bns:"decal-show-4;max:256" json:"decal-show-4" xml:"decal-show-4,attr"`
	FireShow4                  string `bns:"fire-show-4;max:256" json:"fire-show-4" xml:"fire-show-4,attr"`
	FireMissShow4              string `bns:"fire-miss-show-4;max:256" json:"fire-miss-show-4" xml:"fire-miss-show-4,attr"`
	ExecShow4                  string `bns:"exec-show-4;max:256" json:"exec-show-4" xml:"exec-show-4,attr"`
	ExecHitShow4               string `bns:"exec-hit-show-4;max:256" json:"exec-hit-show-4" xml:"exec-hit-show-4,attr"`
	ExecImmuneShow4            string `bns:"exec-immune-show-4;max:256" json:"exec-immune-show-4" xml:"exec-immune-show-4,attr"`
	ExecDodgeShow4             string `bns:"exec-dodge-show-4;max:256" json:"exec-dodge-show-4" xml:"exec-dodge-show-4,attr"`
	ExecParryShow4             string `bns:"exec-parry-show-4;max:256" json:"exec-parry-show-4" xml:"exec-parry-show-4,attr"`
	ExecBounceShow4            string `bns:"exec-bounce-show-4;max:256" json:"exec-bounce-show-4" xml:"exec-bounce-show-4,attr"`
	ExecBounceCasterShow4      string `bns:"exec-bounce-caster-show-4;max:256" json:"exec-bounce-caster-show-4" xml:"exec-bounce-caster-show-4,attr"`
	ExecCounterShow4           string `bns:"exec-counter-show-4;max:256" json:"exec-counter-show-4" xml:"exec-counter-show-4,attr"`
	ExecCriticalShow4          string `bns:"exec-critical-show-4;max:256" json:"exec-critical-show-4" xml:"exec-critical-show-4,attr"`
	ReturnShow4                string `bns:"return-show-4;max:256" json:"return-show-4" xml:"return-show-4,attr"`
	DecalShow5                 string `bns:"decal-show-5;max:256" json:"decal-show-5" xml:"decal-show-5,attr"`
	FireShow5                  string `bns:"fire-show-5;max:256" json:"fire-show-5" xml:"fire-show-5,attr"`
	FireMissShow5              string `bns:"fire-miss-show-5;max:256" json:"fire-miss-show-5" xml:"fire-miss-show-5,attr"`
	ExecShow5                  string `bns:"exec-show-5;max:256" json:"exec-show-5" xml:"exec-show-5,attr"`
	ExecHitShow5               string `bns:"exec-hit-show-5;max:256" json:"exec-hit-show-5" xml:"exec-hit-show-5,attr"`
	ExecImmuneShow5            string `bns:"exec-immune-show-5;max:256" json:"exec-immune-show-5" xml:"exec-immune-show-5,attr"`
	ExecDodgeShow5             string `bns:"exec-dodge-show-5;max:256" json:"exec-dodge-show-5" xml:"exec-dodge-show-5,attr"`
	ExecParryShow5             string `bns:"exec-parry-show-5;max:256" json:"exec-parry-show-5" xml:"exec-parry-show-5,attr"`
	ExecBounceShow5            string `bns:"exec-bounce-show-5;max:256" json:"exec-bounce-show-5" xml:"exec-bounce-show-5,attr"`
	ExecBounceCasterShow5      string `bns:"exec-bounce-caster-show-5;max:256" json:"exec-bounce-caster-show-5" xml:"exec-bounce-caster-show-5,attr"`
	ExecCounterShow5           string `bns:"exec-counter-show-5;max:256" json:"exec-counter-show-5" xml:"exec-counter-show-5,attr"`
	ExecCriticalShow5          string `bns:"exec-critical-show-5;max:256" json:"exec-critical-show-5" xml:"exec-critical-show-5,attr"`
	ReturnShow5                string `bns:"return-show-5;max:256" json:"return-show-5" xml:"return-show-5,attr"`
	FinishShow                 string `bns:"finish-show;max:256" json:"finish-show" xml:"finish-show,attr"`
	BombShow                   string `bns:"bomb-show;max:256" json:"bomb-show" xml:"bomb-show,attr"`
	CancelShow                 string `bns:"cancel-show;max:256" json:"cancel-show" xml:"cancel-show,attr"`
	StopShow                   string `bns:"stop-show;max:256" json:"stop-show" xml:"stop-show,attr"`
	TriggeredShow              string `bns:"triggered-show;max:256" json:"triggered-show" xml:"triggered-show,attr"`
	TriggerCastShow            string `bns:"trigger-cast-show;max:256" json:"trigger-cast-show" xml:"trigger-cast-show,attr"`
	TriggeredEnemyShow         string `bns:"triggered-enemy-show;max:256" json:"triggered-enemy-show" xml:"triggered-enemy-show,attr"`
	TriggerShow                string `bns:"trigger-show;max:256" json:"trigger-show" xml:"trigger-show,attr"`
	TriggerHitShow             string `bns:"trigger-hit-show;max:256" json:"trigger-hit-show" xml:"trigger-hit-show,attr"`
	TriggerImmuneShow          string `bns:"trigger-immune-show;max:256" json:"trigger-immune-show" xml:"trigger-immune-show,attr"`
	TriggerDodgeShow           string `bns:"trigger-dodge-show;max:256" json:"trigger-dodge-show" xml:"trigger-dodge-show,attr"`
	TriggerParryShow           string `bns:"trigger-parry-show;max:256" json:"trigger-parry-show" xml:"trigger-parry-show,attr"`
	TriggerBounceShow          string `bns:"trigger-bounce-show;max:256" json:"trigger-bounce-show" xml:"trigger-bounce-show,attr"`
	TriggerCounterShow         string `bns:"trigger-counter-show;max:256" json:"trigger-counter-show" xml:"trigger-counter-show,attr"`
	TriggerCriticalShow        string `bns:"trigger-critical-show;max:256" json:"trigger-critical-show" xml:"trigger-critical-show,attr"`
	SkillskinId                int16 `bns:"skillskin-id;key:true;required:true;max:200000000" json:"skillskin-id" xml:"skillskin-id,attr"`
	SkillSkinDesc              string `bns:"skill-skin-desc;max:100" json:"skill-skin-desc" xml:"skill-skin-desc,attr"`
}

// 指定表名
func (Skillshow3) TableName() string {
	return "Skillshow3Data.xml"
}

// 指定版本
func (Skillshow3) TableVersion() string {
	return "2.10"
}


// Skillshow3ChainType 枚举类型定义
type Skillshow3ChainType string

const (
	Skillshow3ChainType_NONE_CHAIN Skillshow3ChainType = "none-chain"
	Skillshow3ChainType_CHAIN Skillshow3ChainType = "chain"
	Skillshow3ChainType_CHAIN_LOOP Skillshow3ChainType = "chain-loop"
)

func (t *Skillshow3ChainType) UnmarshalText(text []byte) error {
	*t = Skillshow3ChainType(string(text))
	return nil
}


// Skillshow3CreatePhantomType 枚举类型定义
type Skillshow3CreatePhantomType string

const (
	Skillshow3CreatePhantomType_NONE Skillshow3CreatePhantomType = "none"
	Skillshow3CreatePhantomType_CAST_START_STANCE Skillshow3CreatePhantomType = "cast-start-stance"
	Skillshow3CreatePhantomType_FIRE_START_STANCE Skillshow3CreatePhantomType = "fire-start-stance"
	Skillshow3CreatePhantomType_CAST_START_INSTANCE Skillshow3CreatePhantomType = "cast-start-instance"
	Skillshow3CreatePhantomType_FIRE_START_INSTANCE Skillshow3CreatePhantomType = "fire-start-instance"
)

func (t *Skillshow3CreatePhantomType) UnmarshalText(text []byte) error {
	*t = Skillshow3CreatePhantomType(string(text))
	return nil
}


// Skillshow3PhantomShootType 枚举类型定义
type Skillshow3PhantomShootType string

const (
	Skillshow3PhantomShootType_PHANTOM_SHOOT_RIGHT Skillshow3PhantomShootType = "phantom-shoot-right"
	Skillshow3PhantomShootType_PHANTOM_SHOOT_LEFT Skillshow3PhantomShootType = "phantom-shoot-left"
	Skillshow3PhantomShootType_PHANTOM_SHOOT_DOUBLE_SIDE Skillshow3PhantomShootType = "phantom-shoot-double-side"
	Skillshow3PhantomShootType_PHANTOM_SHOOT_BIT_FLAGS_INDEX Skillshow3PhantomShootType = "phantom-shoot-bit-flags-index"
)

func (t *Skillshow3PhantomShootType) UnmarshalText(text []byte) error {
	*t = Skillshow3PhantomShootType(string(text))
	return nil
}

