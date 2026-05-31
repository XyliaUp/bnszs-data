package game

import (
	"bnszs-data/models"
)

// SkillArcaneInfo 模型
type SkillArcaneInfo struct {
	models.Record
	Alias                                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Skill3                                    string `bns:"skill3;max:0" json:"skill3" xml:"skill3,attr"`
	ArcaneScore                               int16 `bns:"arcane-score;max:10000;default:0" json:"arcane-score" xml:"arcane-score,attr"`
	DefaultArcaneScore                        int16 `bns:"default-arcane-score;max:10000;default:0" json:"default-arcane-score" xml:"default-arcane-score,attr"`
	ReferenceValueArcaneScore                 []int32 `bns:"reference-value-arcane-score;repeat:6;min:-2147483647;default:0" json:"reference-value-arcane-score" xml:"reference-value-arcane-score,attr"`
	ReferenceValueArcaneScoreTotalCount       int8 `bns:"reference-value-arcane-score-total-count;min:-128;max:127;default:0" json:"reference-value-arcane-score-total-count" xml:"reference-value-arcane-score-total-count,attr"`
	ApplySkillModifys                         []string `bns:"apply-skill-modifys;repeat:6;max:0" json:"apply-skill-modifys" xml:"apply-skill-modifys,attr"`
	ApplySkillModifyPerArcaneScore            []string `bns:"apply-skill-modify-per-arcane-score;repeat:6;max:0" json:"apply-skill-modify-per-arcane-score" xml:"apply-skill-modify-per-arcane-score,attr"`
	ApplySkillModifyPerArcaneScoreTotalCount  int8 `bns:"apply-skill-modify-per-arcane-score-total-count;min:-128;max:127;default:0" json:"apply-skill-modify-per-arcane-score-total-count" xml:"apply-skill-modify-per-arcane-score-total-count,attr"`
	PerArcaneScoreSection                     []int32 `bns:"per-arcane-score-section;repeat:6;min:-2147483647;default:0" json:"per-arcane-score-section" xml:"per-arcane-score-section,attr"`
	CastEffect                                []string `bns:"cast-effect;repeat:6;max:0" json:"cast-effect" xml:"cast-effect,attr"`
	CastEffectTotalCount                      int8 `bns:"cast-effect-total-count;min:-128;max:127;default:0" json:"cast-effect-total-count" xml:"cast-effect-total-count,attr"`
	ExecEffect1                               []string `bns:"exec-effect-1;repeat:6;max:0" json:"exec-effect-1" xml:"exec-effect-1,attr"`
	ExecEffect2                               []string `bns:"exec-effect-2;repeat:6;max:0" json:"exec-effect-2" xml:"exec-effect-2,attr"`
	ExecEffect3                               []string `bns:"exec-effect-3;repeat:6;max:0" json:"exec-effect-3" xml:"exec-effect-3,attr"`
	ExecEffect4                               []string `bns:"exec-effect-4;repeat:6;max:0" json:"exec-effect-4" xml:"exec-effect-4,attr"`
	ExecEffect5                               []string `bns:"exec-effect-5;repeat:6;max:0" json:"exec-effect-5" xml:"exec-effect-5,attr"`
	ExecEffect1TotalCount                     int8 `bns:"exec-effect-1-total-count;min:-128;max:127;default:0" json:"exec-effect-1-total-count" xml:"exec-effect-1-total-count,attr"`
	ExecEffect2TotalCount                     int8 `bns:"exec-effect-2-total-count;min:-128;max:127;default:0" json:"exec-effect-2-total-count" xml:"exec-effect-2-total-count,attr"`
	ExecEffect3TotalCount                     int8 `bns:"exec-effect-3-total-count;min:-128;max:127;default:0" json:"exec-effect-3-total-count" xml:"exec-effect-3-total-count,attr"`
	ExecEffect4TotalCount                     int8 `bns:"exec-effect-4-total-count;min:-128;max:127;default:0" json:"exec-effect-4-total-count" xml:"exec-effect-4-total-count,attr"`
	ExecEffect5TotalCount                     int8 `bns:"exec-effect-5-total-count;min:-128;max:127;default:0" json:"exec-effect-5-total-count" xml:"exec-effect-5-total-count,attr"`
	SwingCasterEffect1                        []string `bns:"swing-caster-effect-1;repeat:6;max:0" json:"swing-caster-effect-1" xml:"swing-caster-effect-1,attr"`
	SwingCasterEffect2                        []string `bns:"swing-caster-effect-2;repeat:6;max:0" json:"swing-caster-effect-2" xml:"swing-caster-effect-2,attr"`
	SwingCasterEffect3                        []string `bns:"swing-caster-effect-3;repeat:6;max:0" json:"swing-caster-effect-3" xml:"swing-caster-effect-3,attr"`
	SwingCasterEffect4                        []string `bns:"swing-caster-effect-4;repeat:6;max:0" json:"swing-caster-effect-4" xml:"swing-caster-effect-4,attr"`
	SwingCasterEffect5                        []string `bns:"swing-caster-effect-5;repeat:6;max:0" json:"swing-caster-effect-5" xml:"swing-caster-effect-5,attr"`
	SwingCasterEffect1TotalCount              int8 `bns:"swing-caster-effect-1-total-count;min:-128;max:127;default:0" json:"swing-caster-effect-1-total-count" xml:"swing-caster-effect-1-total-count,attr"`
	SwingCasterEffect2TotalCount              int8 `bns:"swing-caster-effect-2-total-count;min:-128;max:127;default:0" json:"swing-caster-effect-2-total-count" xml:"swing-caster-effect-2-total-count,attr"`
	SwingCasterEffect3TotalCount              int8 `bns:"swing-caster-effect-3-total-count;min:-128;max:127;default:0" json:"swing-caster-effect-3-total-count" xml:"swing-caster-effect-3-total-count,attr"`
	SwingCasterEffect4TotalCount              int8 `bns:"swing-caster-effect-4-total-count;min:-128;max:127;default:0" json:"swing-caster-effect-4-total-count" xml:"swing-caster-effect-4-total-count,attr"`
	SwingCasterEffect5TotalCount              int8 `bns:"swing-caster-effect-5-total-count;min:-128;max:127;default:0" json:"swing-caster-effect-5-total-count" xml:"swing-caster-effect-5-total-count,attr"`
	ExecCasterEffect1                         []string `bns:"exec-caster-effect-1;repeat:6;max:0" json:"exec-caster-effect-1" xml:"exec-caster-effect-1,attr"`
	ExecCasterEffect2                         []string `bns:"exec-caster-effect-2;repeat:6;max:0" json:"exec-caster-effect-2" xml:"exec-caster-effect-2,attr"`
	ExecCasterEffect3                         []string `bns:"exec-caster-effect-3;repeat:6;max:0" json:"exec-caster-effect-3" xml:"exec-caster-effect-3,attr"`
	ExecCasterEffect4                         []string `bns:"exec-caster-effect-4;repeat:6;max:0" json:"exec-caster-effect-4" xml:"exec-caster-effect-4,attr"`
	ExecCasterEffect5                         []string `bns:"exec-caster-effect-5;repeat:6;max:0" json:"exec-caster-effect-5" xml:"exec-caster-effect-5,attr"`
	ExecCasterEffect1TotalCount               int8 `bns:"exec-caster-effect-1-total-count;min:-128;max:127;default:0" json:"exec-caster-effect-1-total-count" xml:"exec-caster-effect-1-total-count,attr"`
	ExecCasterEffect2TotalCount               int8 `bns:"exec-caster-effect-2-total-count;min:-128;max:127;default:0" json:"exec-caster-effect-2-total-count" xml:"exec-caster-effect-2-total-count,attr"`
	ExecCasterEffect3TotalCount               int8 `bns:"exec-caster-effect-3-total-count;min:-128;max:127;default:0" json:"exec-caster-effect-3-total-count" xml:"exec-caster-effect-3-total-count,attr"`
	ExecCasterEffect4TotalCount               int8 `bns:"exec-caster-effect-4-total-count;min:-128;max:127;default:0" json:"exec-caster-effect-4-total-count" xml:"exec-caster-effect-4-total-count,attr"`
	ExecCasterEffect5TotalCount               int8 `bns:"exec-caster-effect-5-total-count;min:-128;max:127;default:0" json:"exec-caster-effect-5-total-count" xml:"exec-caster-effect-5-total-count,attr"`
	ExecCasterEffectSkillResult1              SkillArcaneInfoExecCasterEffectSkillResult1 `bns:"exec-caster-effect-skill-result-1;repeat:6;max:0;default:all" json:"exec-caster-effect-skill-result-1" xml:"exec-caster-effect-skill-result-1,attr"`
	ExecCasterEffectSkillResult2              SkillArcaneInfoExecCasterEffectSkillResult2 `bns:"exec-caster-effect-skill-result-2;repeat:6;max:0;default:all" json:"exec-caster-effect-skill-result-2" xml:"exec-caster-effect-skill-result-2,attr"`
	ExecCasterEffectSkillResult3              SkillArcaneInfoExecCasterEffectSkillResult3 `bns:"exec-caster-effect-skill-result-3;repeat:6;max:0;default:all" json:"exec-caster-effect-skill-result-3" xml:"exec-caster-effect-skill-result-3,attr"`
	ExecCasterEffectSkillResult4              SkillArcaneInfoExecCasterEffectSkillResult4 `bns:"exec-caster-effect-skill-result-4;repeat:6;max:0;default:all" json:"exec-caster-effect-skill-result-4" xml:"exec-caster-effect-skill-result-4,attr"`
	ExecCasterEffectSkillResult5              SkillArcaneInfoExecCasterEffectSkillResult5 `bns:"exec-caster-effect-skill-result-5;repeat:6;max:0;default:all" json:"exec-caster-effect-skill-result-5" xml:"exec-caster-effect-skill-result-5,attr"`
	EffectTooltipDescription                  []string `bns:"effect-tooltip-description;repeat:6;max:0" json:"effect-tooltip-description" xml:"effect-tooltip-description,attr"`
}

// 指定表名
func (SkillArcaneInfo) TableName() string {
	return "SkillArcaneInfoData.xml"
}

// 指定版本
func (SkillArcaneInfo) TableVersion() string {
	return "4.0"
}


// SkillArcaneInfoExecCasterEffectSkillResult1 枚举类型定义
type SkillArcaneInfoExecCasterEffectSkillResult1 string

const (
	SkillArcaneInfoExecCasterEffectSkillResult1_NONE SkillArcaneInfoExecCasterEffectSkillResult1 = "none"
	SkillArcaneInfoExecCasterEffectSkillResult1_HIT SkillArcaneInfoExecCasterEffectSkillResult1 = "hit"
	SkillArcaneInfoExecCasterEffectSkillResult1_MISS SkillArcaneInfoExecCasterEffectSkillResult1 = "miss"
	SkillArcaneInfoExecCasterEffectSkillResult1_DODGE SkillArcaneInfoExecCasterEffectSkillResult1 = "dodge"
	SkillArcaneInfoExecCasterEffectSkillResult1_PARRY SkillArcaneInfoExecCasterEffectSkillResult1 = "parry"
	SkillArcaneInfoExecCasterEffectSkillResult1_PERFECT_PARRY SkillArcaneInfoExecCasterEffectSkillResult1 = "perfect-parry"
	SkillArcaneInfoExecCasterEffectSkillResult1_BOUNCE SkillArcaneInfoExecCasterEffectSkillResult1 = "bounce"
	SkillArcaneInfoExecCasterEffectSkillResult1_COUNTER SkillArcaneInfoExecCasterEffectSkillResult1 = "counter"
	SkillArcaneInfoExecCasterEffectSkillResult1_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult1 = "critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult1_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult1 = "hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult1_BACK_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult1 = "back-hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult1_NOT_HIT SkillArcaneInfoExecCasterEffectSkillResult1 = "not-hit"
	SkillArcaneInfoExecCasterEffectSkillResult1_ALL SkillArcaneInfoExecCasterEffectSkillResult1 = "all"
	SkillArcaneInfoExecCasterEffectSkillResult1_HIT_CRITICAL_HIT_PARRY SkillArcaneInfoExecCasterEffectSkillResult1 = "hit-critical-hit-parry"
	SkillArcaneInfoExecCasterEffectSkillResult1_PARRY_PERFECT_PARRY SkillArcaneInfoExecCasterEffectSkillResult1 = "parry-perfect-parry"
	SkillArcaneInfoExecCasterEffectSkillResult1_FRONT_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult1 = "front-hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult1_PARRY_PERFECT_PARRY_COUNTER SkillArcaneInfoExecCasterEffectSkillResult1 = "parry-perfect-parry-counter"
	SkillArcaneInfoExecCasterEffectSkillResult1_PARRY_PERFECT_PARRY_DODGE SkillArcaneInfoExecCasterEffectSkillResult1 = "parry-perfect-parry-dodge"
	SkillArcaneInfoExecCasterEffectSkillResult1_PARRY_DODGE SkillArcaneInfoExecCasterEffectSkillResult1 = "parry-dodge"
)

func (t *SkillArcaneInfoExecCasterEffectSkillResult1) UnmarshalText(text []byte) error {
	*t = SkillArcaneInfoExecCasterEffectSkillResult1(string(text))
	return nil
}


// SkillArcaneInfoExecCasterEffectSkillResult2 枚举类型定义
type SkillArcaneInfoExecCasterEffectSkillResult2 string

const (
	SkillArcaneInfoExecCasterEffectSkillResult2_NONE SkillArcaneInfoExecCasterEffectSkillResult2 = "none"
	SkillArcaneInfoExecCasterEffectSkillResult2_HIT SkillArcaneInfoExecCasterEffectSkillResult2 = "hit"
	SkillArcaneInfoExecCasterEffectSkillResult2_MISS SkillArcaneInfoExecCasterEffectSkillResult2 = "miss"
	SkillArcaneInfoExecCasterEffectSkillResult2_DODGE SkillArcaneInfoExecCasterEffectSkillResult2 = "dodge"
	SkillArcaneInfoExecCasterEffectSkillResult2_PARRY SkillArcaneInfoExecCasterEffectSkillResult2 = "parry"
	SkillArcaneInfoExecCasterEffectSkillResult2_PERFECT_PARRY SkillArcaneInfoExecCasterEffectSkillResult2 = "perfect-parry"
	SkillArcaneInfoExecCasterEffectSkillResult2_BOUNCE SkillArcaneInfoExecCasterEffectSkillResult2 = "bounce"
	SkillArcaneInfoExecCasterEffectSkillResult2_COUNTER SkillArcaneInfoExecCasterEffectSkillResult2 = "counter"
	SkillArcaneInfoExecCasterEffectSkillResult2_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult2 = "critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult2_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult2 = "hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult2_BACK_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult2 = "back-hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult2_NOT_HIT SkillArcaneInfoExecCasterEffectSkillResult2 = "not-hit"
	SkillArcaneInfoExecCasterEffectSkillResult2_ALL SkillArcaneInfoExecCasterEffectSkillResult2 = "all"
	SkillArcaneInfoExecCasterEffectSkillResult2_HIT_CRITICAL_HIT_PARRY SkillArcaneInfoExecCasterEffectSkillResult2 = "hit-critical-hit-parry"
	SkillArcaneInfoExecCasterEffectSkillResult2_PARRY_PERFECT_PARRY SkillArcaneInfoExecCasterEffectSkillResult2 = "parry-perfect-parry"
	SkillArcaneInfoExecCasterEffectSkillResult2_FRONT_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult2 = "front-hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult2_PARRY_PERFECT_PARRY_COUNTER SkillArcaneInfoExecCasterEffectSkillResult2 = "parry-perfect-parry-counter"
	SkillArcaneInfoExecCasterEffectSkillResult2_PARRY_PERFECT_PARRY_DODGE SkillArcaneInfoExecCasterEffectSkillResult2 = "parry-perfect-parry-dodge"
	SkillArcaneInfoExecCasterEffectSkillResult2_PARRY_DODGE SkillArcaneInfoExecCasterEffectSkillResult2 = "parry-dodge"
)

func (t *SkillArcaneInfoExecCasterEffectSkillResult2) UnmarshalText(text []byte) error {
	*t = SkillArcaneInfoExecCasterEffectSkillResult2(string(text))
	return nil
}


// SkillArcaneInfoExecCasterEffectSkillResult3 枚举类型定义
type SkillArcaneInfoExecCasterEffectSkillResult3 string

const (
	SkillArcaneInfoExecCasterEffectSkillResult3_NONE SkillArcaneInfoExecCasterEffectSkillResult3 = "none"
	SkillArcaneInfoExecCasterEffectSkillResult3_HIT SkillArcaneInfoExecCasterEffectSkillResult3 = "hit"
	SkillArcaneInfoExecCasterEffectSkillResult3_MISS SkillArcaneInfoExecCasterEffectSkillResult3 = "miss"
	SkillArcaneInfoExecCasterEffectSkillResult3_DODGE SkillArcaneInfoExecCasterEffectSkillResult3 = "dodge"
	SkillArcaneInfoExecCasterEffectSkillResult3_PARRY SkillArcaneInfoExecCasterEffectSkillResult3 = "parry"
	SkillArcaneInfoExecCasterEffectSkillResult3_PERFECT_PARRY SkillArcaneInfoExecCasterEffectSkillResult3 = "perfect-parry"
	SkillArcaneInfoExecCasterEffectSkillResult3_BOUNCE SkillArcaneInfoExecCasterEffectSkillResult3 = "bounce"
	SkillArcaneInfoExecCasterEffectSkillResult3_COUNTER SkillArcaneInfoExecCasterEffectSkillResult3 = "counter"
	SkillArcaneInfoExecCasterEffectSkillResult3_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult3 = "critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult3_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult3 = "hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult3_BACK_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult3 = "back-hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult3_NOT_HIT SkillArcaneInfoExecCasterEffectSkillResult3 = "not-hit"
	SkillArcaneInfoExecCasterEffectSkillResult3_ALL SkillArcaneInfoExecCasterEffectSkillResult3 = "all"
	SkillArcaneInfoExecCasterEffectSkillResult3_HIT_CRITICAL_HIT_PARRY SkillArcaneInfoExecCasterEffectSkillResult3 = "hit-critical-hit-parry"
	SkillArcaneInfoExecCasterEffectSkillResult3_PARRY_PERFECT_PARRY SkillArcaneInfoExecCasterEffectSkillResult3 = "parry-perfect-parry"
	SkillArcaneInfoExecCasterEffectSkillResult3_FRONT_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult3 = "front-hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult3_PARRY_PERFECT_PARRY_COUNTER SkillArcaneInfoExecCasterEffectSkillResult3 = "parry-perfect-parry-counter"
	SkillArcaneInfoExecCasterEffectSkillResult3_PARRY_PERFECT_PARRY_DODGE SkillArcaneInfoExecCasterEffectSkillResult3 = "parry-perfect-parry-dodge"
	SkillArcaneInfoExecCasterEffectSkillResult3_PARRY_DODGE SkillArcaneInfoExecCasterEffectSkillResult3 = "parry-dodge"
)

func (t *SkillArcaneInfoExecCasterEffectSkillResult3) UnmarshalText(text []byte) error {
	*t = SkillArcaneInfoExecCasterEffectSkillResult3(string(text))
	return nil
}


// SkillArcaneInfoExecCasterEffectSkillResult4 枚举类型定义
type SkillArcaneInfoExecCasterEffectSkillResult4 string

const (
	SkillArcaneInfoExecCasterEffectSkillResult4_NONE SkillArcaneInfoExecCasterEffectSkillResult4 = "none"
	SkillArcaneInfoExecCasterEffectSkillResult4_HIT SkillArcaneInfoExecCasterEffectSkillResult4 = "hit"
	SkillArcaneInfoExecCasterEffectSkillResult4_MISS SkillArcaneInfoExecCasterEffectSkillResult4 = "miss"
	SkillArcaneInfoExecCasterEffectSkillResult4_DODGE SkillArcaneInfoExecCasterEffectSkillResult4 = "dodge"
	SkillArcaneInfoExecCasterEffectSkillResult4_PARRY SkillArcaneInfoExecCasterEffectSkillResult4 = "parry"
	SkillArcaneInfoExecCasterEffectSkillResult4_PERFECT_PARRY SkillArcaneInfoExecCasterEffectSkillResult4 = "perfect-parry"
	SkillArcaneInfoExecCasterEffectSkillResult4_BOUNCE SkillArcaneInfoExecCasterEffectSkillResult4 = "bounce"
	SkillArcaneInfoExecCasterEffectSkillResult4_COUNTER SkillArcaneInfoExecCasterEffectSkillResult4 = "counter"
	SkillArcaneInfoExecCasterEffectSkillResult4_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult4 = "critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult4_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult4 = "hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult4_BACK_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult4 = "back-hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult4_NOT_HIT SkillArcaneInfoExecCasterEffectSkillResult4 = "not-hit"
	SkillArcaneInfoExecCasterEffectSkillResult4_ALL SkillArcaneInfoExecCasterEffectSkillResult4 = "all"
	SkillArcaneInfoExecCasterEffectSkillResult4_HIT_CRITICAL_HIT_PARRY SkillArcaneInfoExecCasterEffectSkillResult4 = "hit-critical-hit-parry"
	SkillArcaneInfoExecCasterEffectSkillResult4_PARRY_PERFECT_PARRY SkillArcaneInfoExecCasterEffectSkillResult4 = "parry-perfect-parry"
	SkillArcaneInfoExecCasterEffectSkillResult4_FRONT_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult4 = "front-hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult4_PARRY_PERFECT_PARRY_COUNTER SkillArcaneInfoExecCasterEffectSkillResult4 = "parry-perfect-parry-counter"
	SkillArcaneInfoExecCasterEffectSkillResult4_PARRY_PERFECT_PARRY_DODGE SkillArcaneInfoExecCasterEffectSkillResult4 = "parry-perfect-parry-dodge"
	SkillArcaneInfoExecCasterEffectSkillResult4_PARRY_DODGE SkillArcaneInfoExecCasterEffectSkillResult4 = "parry-dodge"
)

func (t *SkillArcaneInfoExecCasterEffectSkillResult4) UnmarshalText(text []byte) error {
	*t = SkillArcaneInfoExecCasterEffectSkillResult4(string(text))
	return nil
}


// SkillArcaneInfoExecCasterEffectSkillResult5 枚举类型定义
type SkillArcaneInfoExecCasterEffectSkillResult5 string

const (
	SkillArcaneInfoExecCasterEffectSkillResult5_NONE SkillArcaneInfoExecCasterEffectSkillResult5 = "none"
	SkillArcaneInfoExecCasterEffectSkillResult5_HIT SkillArcaneInfoExecCasterEffectSkillResult5 = "hit"
	SkillArcaneInfoExecCasterEffectSkillResult5_MISS SkillArcaneInfoExecCasterEffectSkillResult5 = "miss"
	SkillArcaneInfoExecCasterEffectSkillResult5_DODGE SkillArcaneInfoExecCasterEffectSkillResult5 = "dodge"
	SkillArcaneInfoExecCasterEffectSkillResult5_PARRY SkillArcaneInfoExecCasterEffectSkillResult5 = "parry"
	SkillArcaneInfoExecCasterEffectSkillResult5_PERFECT_PARRY SkillArcaneInfoExecCasterEffectSkillResult5 = "perfect-parry"
	SkillArcaneInfoExecCasterEffectSkillResult5_BOUNCE SkillArcaneInfoExecCasterEffectSkillResult5 = "bounce"
	SkillArcaneInfoExecCasterEffectSkillResult5_COUNTER SkillArcaneInfoExecCasterEffectSkillResult5 = "counter"
	SkillArcaneInfoExecCasterEffectSkillResult5_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult5 = "critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult5_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult5 = "hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult5_BACK_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult5 = "back-hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult5_NOT_HIT SkillArcaneInfoExecCasterEffectSkillResult5 = "not-hit"
	SkillArcaneInfoExecCasterEffectSkillResult5_ALL SkillArcaneInfoExecCasterEffectSkillResult5 = "all"
	SkillArcaneInfoExecCasterEffectSkillResult5_HIT_CRITICAL_HIT_PARRY SkillArcaneInfoExecCasterEffectSkillResult5 = "hit-critical-hit-parry"
	SkillArcaneInfoExecCasterEffectSkillResult5_PARRY_PERFECT_PARRY SkillArcaneInfoExecCasterEffectSkillResult5 = "parry-perfect-parry"
	SkillArcaneInfoExecCasterEffectSkillResult5_FRONT_HIT_CRITICAL_HIT SkillArcaneInfoExecCasterEffectSkillResult5 = "front-hit-critical-hit"
	SkillArcaneInfoExecCasterEffectSkillResult5_PARRY_PERFECT_PARRY_COUNTER SkillArcaneInfoExecCasterEffectSkillResult5 = "parry-perfect-parry-counter"
	SkillArcaneInfoExecCasterEffectSkillResult5_PARRY_PERFECT_PARRY_DODGE SkillArcaneInfoExecCasterEffectSkillResult5 = "parry-perfect-parry-dodge"
	SkillArcaneInfoExecCasterEffectSkillResult5_PARRY_DODGE SkillArcaneInfoExecCasterEffectSkillResult5 = "parry-dodge"
)

func (t *SkillArcaneInfoExecCasterEffectSkillResult5) UnmarshalText(text []byte) error {
	*t = SkillArcaneInfoExecCasterEffectSkillResult5(string(text))
	return nil
}

