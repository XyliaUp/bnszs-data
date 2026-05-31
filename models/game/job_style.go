package game

import (
	"bnszs-data/models"
)

// JobStyle 模型
type JobStyle struct {
	models.Record
	Job                                       models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	JobStyle                                  JobStyleJobStyle `bns:"job-style;key:true;required:true;max:0" json:"job-style" xml:"job-style,attr"`
	Alias                                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	IntroduceJobStyleIcon                     string `bns:"introduce-job-style-icon;max:256" json:"introduce-job-style-icon" xml:"introduce-job-style-icon,attr"`
	IntroduceJobStyleName                     string `bns:"introduce-job-style-name;max:0" json:"introduce-job-style-name" xml:"introduce-job-style-name,attr"`
	IntroduceJobStylePlayDesc                 string `bns:"introduce-job-style-play-desc;max:0" json:"introduce-job-style-play-desc" xml:"introduce-job-style-play-desc,attr"`
	IntroduceJobStyleSpecialization           []string `bns:"introduce-job-style-specialization;repeat:5;max:0" json:"introduce-job-style-specialization" xml:"introduce-job-style-specialization,attr"`
	AdditiveAttachment                        string `bns:"additive-attachment;max:0" json:"additive-attachment" xml:"additive-attachment,attr"`
	CombatStartFxShow                         string `bns:"combat-start-fx-show;max:256" json:"combat-start-fx-show" xml:"combat-start-fx-show,attr"`
	CombatEndFxShow                           string `bns:"combat-end-fx-show;max:256" json:"combat-end-fx-show" xml:"combat-end-fx-show,attr"`
	RightWeaponParticleRef                    string `bns:"right-weapon-particle-ref;max:256" json:"right-weapon-particle-ref" xml:"right-weapon-particle-ref,attr"`
	RightWeaponParticleSocket                 string `bns:"right-weapon-particle-socket;max:256" json:"right-weapon-particle-socket" xml:"right-weapon-particle-socket,attr"`
	LeftWeaponParticleRef                     string `bns:"left-weapon-particle-ref;max:256" json:"left-weapon-particle-ref" xml:"left-weapon-particle-ref,attr"`
	LeftWeaponParticleSocket                  string `bns:"left-weapon-particle-socket;max:256" json:"left-weapon-particle-socket" xml:"left-weapon-particle-socket,attr"`
	PhantomWeaponRibbonParticleRef            string `bns:"phantom-weapon-ribbon-particle-ref;max:256" json:"phantom-weapon-ribbon-particle-ref" xml:"phantom-weapon-ribbon-particle-ref,attr"`
	AutoCombatAttackDistance                  models.Distance `bns:"auto-combat-attack-distance;min:50;max:32767;default:50" json:"auto-combat-attack-distance" xml:"auto-combat-attack-distance,attr"`
	AutoCombatBattleFieldDistance             models.Distance `bns:"auto-combat-battle-field-distance;min:50;max:32767;default:50" json:"auto-combat-battle-field-distance" xml:"auto-combat-battle-field-distance,attr"`
	AutoCombatConvertedDistanceAttackerEnemy  models.Distance `bns:"auto-combat-converted-distance-attacker-enemy;max:32767;default:0" json:"auto-combat-converted-distance-attacker-enemy" xml:"auto-combat-converted-distance-attacker-enemy,attr"`
	AutoCombatConvertedDistancePouch          models.Distance `bns:"auto-combat-converted-distance-pouch;max:32767;default:0" json:"auto-combat-converted-distance-pouch" xml:"auto-combat-converted-distance-pouch,attr"`
	AutoCombatConvertedDistanceEnemy          models.Distance `bns:"auto-combat-converted-distance-enemy;max:32767;default:0" json:"auto-combat-converted-distance-enemy" xml:"auto-combat-converted-distance-enemy,attr"`
	EnableJobStyleGaugeUi                     bool `bns:"enable-job-style-gauge-ui;max:0;default:n" json:"enable-job-style-gauge-ui" xml:"enable-job-style-gauge-ui,attr"`
	JobStyleGaugeUnit                         int8 `bns:"job-style-gauge-unit;min:1;max:100;default:1" json:"job-style-gauge-unit" xml:"job-style-gauge-unit,attr"`
	JobStyleGaugeFullChargeIcon               bool `bns:"job-style-gauge-full-charge-icon;max:0;default:n" json:"job-style-gauge-full-charge-icon" xml:"job-style-gauge-full-charge-icon,attr"`
	JobStyleGaugeFullChargeParticleRef        string `bns:"job-style-gauge-full-charge-particle-ref;max:256" json:"job-style-gauge-full-charge-particle-ref" xml:"job-style-gauge-full-charge-particle-ref,attr"`
	JobStyleGaugeFullChargeParticleScale      float32 `bns:"job-style-gauge-full-charge-particle-scale;max:0;default:1.0" json:"job-style-gauge-full-charge-particle-scale" xml:"job-style-gauge-full-charge-particle-scale,attr"`
}

// 指定表名
func (JobStyle) TableName() string {
	return "JobStyleData.xml"
}

// 指定版本
func (JobStyle) TableVersion() string {
	return "0.16"
}


// JobStyleJobStyle 枚举类型定义
type JobStyleJobStyle string

const (
	JobStyleJobStyle_BASE_1 JobStyleJobStyle = "base-1"
	JobStyleJobStyle_BASE_2 JobStyleJobStyle = "base-2"
	JobStyleJobStyle_BASE_3 JobStyleJobStyle = "base-3"
	JobStyleJobStyle_BASE_4 JobStyleJobStyle = "base-4"
	JobStyleJobStyle_BASE_5 JobStyleJobStyle = "base-5"
	JobStyleJobStyle_ADVANCED_1 JobStyleJobStyle = "advanced-1"
	JobStyleJobStyle_ADVANCED_2 JobStyleJobStyle = "advanced-2"
	JobStyleJobStyle_ADVANCED_3 JobStyleJobStyle = "advanced-3"
	JobStyleJobStyle_ADVANCED_4 JobStyleJobStyle = "advanced-4"
	JobStyleJobStyle_ADVANCED_5 JobStyleJobStyle = "advanced-5"
)

func (t *JobStyleJobStyle) UnmarshalText(text []byte) error {
	*t = JobStyleJobStyle(string(text))
	return nil
}

