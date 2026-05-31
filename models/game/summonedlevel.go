package game

import (
	"bnszs-data/models"
)

// Summonedlevel 模型
type Summonedlevel struct {
	models.Record
	Race                                                   models.RaceSeq `bns:"race;key:true;max:0;default:race-none" json:"race" xml:"race,attr"`
	Job                                                    models.JobSeq `bns:"job;key:true;max:0;default:job-none" json:"job" xml:"job,attr"`
	Level                                                  int16 `bns:"level;key:true;required:true;min:1;max:100" json:"level" xml:"level,attr"`
	ContentsType                                           SummonedlevelContentsType `bns:"contents-type;key:true;required:true;max:0" json:"contents-type" xml:"contents-type,attr"`
	IsDuelbotSummoned                                      bool `bns:"is-duelbot-summoned;key:true;max:0;default:n" json:"is-duelbot-summoned" xml:"is-duelbot-summoned,attr"`
	MaxHp                                                  int64 `bns:"max-hp;required:true;min:1;max:30000000000000" json:"max-hp" xml:"max-hp,attr"`
	ModifyCastSpeedPercent                                 int16 `bns:"modify-cast-speed-percent;required:true;min:-1000;max:1000" json:"modify-cast-speed-percent" xml:"modify-cast-speed-percent,attr"`
	HpRegen                                                int64 `bns:"hp-regen;required:true;max:1000000000000" json:"hp-regen" xml:"hp-regen,attr"`
	HpRegenCombat                                          int32 `bns:"hp-regen-combat;required:true;max:2000000000" json:"hp-regen-combat" xml:"hp-regen-combat,attr"`
	AttackHitBasePercent                                   int16 `bns:"attack-hit-base-percent;required:true;min:-1000;max:10000" json:"attack-hit-base-percent" xml:"attack-hit-base-percent,attr"`
	AttackHitValue                                         int16 `bns:"attack-hit-value;required:true;min:-30000;max:30000" json:"attack-hit-value" xml:"attack-hit-value,attr"`
	AttackPierceBasePercent                                int16 `bns:"attack-pierce-base-percent;required:true;min:-1000;max:10000" json:"attack-pierce-base-percent" xml:"attack-pierce-base-percent,attr"`
	AttackParryPiercePercent                               int16 `bns:"attack-parry-pierce-percent;required:true;min:-1000;max:10000" json:"attack-parry-pierce-percent" xml:"attack-parry-pierce-percent,attr"`
	AttackPierceValue                                      int16 `bns:"attack-pierce-value;required:true;max:30000" json:"attack-pierce-value" xml:"attack-pierce-value,attr"`
	AttackConcentrateValue                                 int16 `bns:"attack-concentrate-value;required:true;max:30000" json:"attack-concentrate-value" xml:"attack-concentrate-value,attr"`
	AttackCriticalBasePercent                              int16 `bns:"attack-critical-base-percent;required:true;max:30000" json:"attack-critical-base-percent" xml:"attack-critical-base-percent,attr"`
	AttackCriticalDamagePercent                            int16 `bns:"attack-critical-damage-percent;required:true;max:30000" json:"attack-critical-damage-percent" xml:"attack-critical-damage-percent,attr"`
	AttackCriticalValue                                    int32 `bns:"attack-critical-value;required:true;max:300000" json:"attack-critical-value" xml:"attack-critical-value,attr"`
	AttackCriticalDamageValue                              int32 `bns:"attack-critical-damage-value;required:true;max:300000" json:"attack-critical-damage-value" xml:"attack-critical-damage-value,attr"`
	DefendCriticalBasePercent                              int16 `bns:"defend-critical-base-percent;required:true;max:30000" json:"defend-critical-base-percent" xml:"defend-critical-base-percent,attr"`
	DefendCriticalDamagePercent                            int16 `bns:"defend-critical-damage-percent;required:true;max:30000" json:"defend-critical-damage-percent" xml:"defend-critical-damage-percent,attr"`
	DefendCriticalValue                                    int32 `bns:"defend-critical-value;required:true;max:300000" json:"defend-critical-value" xml:"defend-critical-value,attr"`
	DefendBouncePercent                                    int16 `bns:"defend-bounce-percent;required:true;max:1000" json:"defend-bounce-percent" xml:"defend-bounce-percent,attr"`
	DefendDodgeBasePercent                                 int16 `bns:"defend-dodge-base-percent;required:true;max:1000" json:"defend-dodge-base-percent" xml:"defend-dodge-base-percent,attr"`
	DefendDodgeValue                                       int16 `bns:"defend-dodge-value;required:true;max:30000" json:"defend-dodge-value" xml:"defend-dodge-value,attr"`
	DefendParryBasePercent                                 int16 `bns:"defend-parry-base-percent;required:true;max:1000" json:"defend-parry-base-percent" xml:"defend-parry-base-percent,attr"`
	DefendParryValue                                       int16 `bns:"defend-parry-value;required:true;max:30000" json:"defend-parry-value" xml:"defend-parry-value,attr"`
	DefendParryReducePercent                               int16 `bns:"defend-parry-reduce-percent;required:true;max:1000" json:"defend-parry-reduce-percent" xml:"defend-parry-reduce-percent,attr"`
	DefendParryReduceDiff                                  int16 `bns:"defend-parry-reduce-diff;required:true;max:30000" json:"defend-parry-reduce-diff" xml:"defend-parry-reduce-diff,attr"`
	DefendPerfectParryBasePercent                          int16 `bns:"defend-perfect-parry-base-percent;required:true;max:1000" json:"defend-perfect-parry-base-percent" xml:"defend-perfect-parry-base-percent,attr"`
	DefendPerfectParryReducePercent                        int16 `bns:"defend-perfect-parry-reduce-percent;required:true;max:1000" json:"defend-perfect-parry-reduce-percent" xml:"defend-perfect-parry-reduce-percent,attr"`
	DefendCounterReducePercent                             int16 `bns:"defend-counter-reduce-percent;required:true;max:1000" json:"defend-counter-reduce-percent" xml:"defend-counter-reduce-percent,attr"`
	DefendImmuneBasePercent                                int16 `bns:"defend-immune-base-percent;required:true;max:1000" json:"defend-immune-base-percent" xml:"defend-immune-base-percent,attr"`
	AttackPowerCreatureMin                                 int32 `bns:"attack-power-creature-min;required:true;max:1000000" json:"attack-power-creature-min" xml:"attack-power-creature-min,attr"`
	AttackPowerCreatureMax                                 int32 `bns:"attack-power-creature-max;required:true;max:1000000" json:"attack-power-creature-max" xml:"attack-power-creature-max,attr"`
	AttackPowerEquipMin                                    int32 `bns:"attack-power-equip-min;required:true;max:1000000" json:"attack-power-equip-min" xml:"attack-power-equip-min,attr"`
	AttackPowerEquipMax                                    int32 `bns:"attack-power-equip-max;required:true;max:1000000" json:"attack-power-equip-max" xml:"attack-power-equip-max,attr"`
	DefendPowerCreatureValue                               int32 `bns:"defend-power-creature-value;required:true;max:300000" json:"defend-power-creature-value" xml:"defend-power-creature-value,attr"`
	DefendPowerEquipValue                                  int32 `bns:"defend-power-equip-value;required:true;max:300000" json:"defend-power-equip-value" xml:"defend-power-equip-value,attr"`
	DefendResistPowerCreatureValue                         int16 `bns:"defend-resist-power-creature-value;required:true;max:30000" json:"defend-resist-power-creature-value" xml:"defend-resist-power-creature-value,attr"`
	DefendResistPowerEquipValue                            int16 `bns:"defend-resist-power-equip-value;required:true;max:30000" json:"defend-resist-power-equip-value" xml:"defend-resist-power-equip-value,attr"`
	DefendPhysicalDamageReducePercent                      int16 `bns:"defend-physical-damage-reduce-percent;required:true;min:-10000;max:1000" json:"defend-physical-damage-reduce-percent" xml:"defend-physical-damage-reduce-percent,attr"`
	DefendForceDamageReducePercent                         int16 `bns:"defend-force-damage-reduce-percent;required:true;min:-10000;max:1000" json:"defend-force-damage-reduce-percent" xml:"defend-force-damage-reduce-percent,attr"`
	AttackDamageModifyPercent                              int16 `bns:"attack-damage-modify-percent;required:true;min:-3000;max:10000" json:"attack-damage-modify-percent" xml:"attack-damage-modify-percent,attr"`
	AttackDamageModifyDiff                                 int32 `bns:"attack-damage-modify-diff;required:true;min:-1000000;max:1000000" json:"attack-damage-modify-diff" xml:"attack-damage-modify-diff,attr"`
	DefendDamageModifyPercent                              int16 `bns:"defend-damage-modify-percent;required:true;min:-10000;max:3000" json:"defend-damage-modify-percent" xml:"defend-damage-modify-percent,attr"`
	DefendDamageModifyDiff                                 int32 `bns:"defend-damage-modify-diff;required:true;min:-1000000;max:1000000" json:"defend-damage-modify-diff" xml:"defend-damage-modify-diff,attr"`
	DefendMissBasePercent                                  int16 `bns:"defend-miss-base-percent;required:true;max:1000" json:"defend-miss-base-percent" xml:"defend-miss-base-percent,attr"`
	AttackStiffDurationBasePercent                         int16 `bns:"attack-stiff-duration-base-percent;required:true;min:-1000;max:10000" json:"attack-stiff-duration-base-percent" xml:"attack-stiff-duration-base-percent,attr"`
	AttackStiffDurationValue                               int16 `bns:"attack-stiff-duration-value;required:true;max:30000" json:"attack-stiff-duration-value" xml:"attack-stiff-duration-value,attr"`
	DefendStiffDurationBasePercent                         int16 `bns:"defend-stiff-duration-base-percent;required:true;max:1000" json:"defend-stiff-duration-base-percent" xml:"defend-stiff-duration-base-percent,attr"`
	DefendStiffDurationValue                               int16 `bns:"defend-stiff-duration-value;required:true;max:30000" json:"defend-stiff-duration-value" xml:"defend-stiff-duration-value,attr"`
	CastDurationBasePercent                                int16 `bns:"cast-duration-base-percent;required:true;min:-10000;max:1000" json:"cast-duration-base-percent" xml:"cast-duration-base-percent,attr"`
	CastDurationValue                                      int16 `bns:"cast-duration-value;required:true;max:30000" json:"cast-duration-value" xml:"cast-duration-value,attr"`
	AbnormalAttackPowerValue                               int32 `bns:"abnormal-attack-power-value;required:true;max:300000" json:"abnormal-attack-power-value" xml:"abnormal-attack-power-value,attr"`
	AbnormalAttackBasePercent                              int16 `bns:"abnormal-attack-base-percent;required:true;max:10000" json:"abnormal-attack-base-percent" xml:"abnormal-attack-base-percent,attr"`
	AbnormalDefendPowerValue                               int16 `bns:"abnormal-defend-power-value;required:true;max:30000" json:"abnormal-defend-power-value" xml:"abnormal-defend-power-value,attr"`
	AbnormalDefendBasePercent                              int16 `bns:"abnormal-defend-base-percent;required:true;max:10000" json:"abnormal-defend-base-percent" xml:"abnormal-defend-base-percent,attr"`
	AttackHitValueModify                                   int32 `bns:"attack-hit-value-modify;required:true;min:-2147483647" json:"attack-hit-value-modify" xml:"attack-hit-value-modify,attr"`
	AttackCriticalValueModify                              int32 `bns:"attack-critical-value-modify;required:true;min:-2147483647" json:"attack-critical-value-modify" xml:"attack-critical-value-modify,attr"`
	DefendCriticalValueModify                              int32 `bns:"defend-critical-value-modify;required:true;min:-2147483647" json:"defend-critical-value-modify" xml:"defend-critical-value-modify,attr"`
	DefendDodgeValueModify                                 int32 `bns:"defend-dodge-value-modify;required:true;min:-2147483647" json:"defend-dodge-value-modify" xml:"defend-dodge-value-modify,attr"`
	DefendParryValueModify                                 int32 `bns:"defend-parry-value-modify;required:true;min:-2147483647" json:"defend-parry-value-modify" xml:"defend-parry-value-modify,attr"`
	DefendPhysicalValueModify                              int32 `bns:"defend-physical-value-modify;required:true;min:-2147483647" json:"defend-physical-value-modify" xml:"defend-physical-value-modify,attr"`
	DefendForceValueModify                                 int32 `bns:"defend-force-value-modify;required:true;min:-2147483647" json:"defend-force-value-modify" xml:"defend-force-value-modify,attr"`
	AttackStiffDurationValueModify                         int32 `bns:"attack-stiff-duration-value-modify;required:true;min:-2147483647" json:"attack-stiff-duration-value-modify" xml:"attack-stiff-duration-value-modify,attr"`
	DefendStiffDurationValueModify                         int32 `bns:"defend-stiff-duration-value-modify;required:true;min:-2147483647" json:"defend-stiff-duration-value-modify" xml:"defend-stiff-duration-value-modify,attr"`
	CastDurationValueModify                                int32 `bns:"cast-duration-value-modify;required:true;min:-2147483647" json:"cast-duration-value-modify" xml:"cast-duration-value-modify,attr"`
	AttackCriticalDamageModify                             int32 `bns:"attack-critical-damage-modify;required:true;min:-2147483647" json:"attack-critical-damage-modify" xml:"attack-critical-damage-modify,attr"`
	DefendCriticalDamageModify                             int32 `bns:"defend-critical-damage-modify;required:true;min:-2147483647" json:"defend-critical-damage-modify" xml:"defend-critical-damage-modify,attr"`
	AttackPierceModify                                     int32 `bns:"attack-pierce-modify;required:true;min:-2147483647" json:"attack-pierce-modify" xml:"attack-pierce-modify,attr"`
	AttackParryPierceModify                                int32 `bns:"attack-parry-pierce-modify;required:true;min:-2147483647" json:"attack-parry-pierce-modify" xml:"attack-parry-pierce-modify,attr"`
	DefendParryReduceModify                                int32 `bns:"defend-parry-reduce-modify;required:true;min:-2147483647" json:"defend-parry-reduce-modify" xml:"defend-parry-reduce-modify,attr"`
	AttackPerfectParryDamageModify                         int32 `bns:"attack-perfect-parry-damage-modify;required:true;min:-2147483647" json:"attack-perfect-parry-damage-modify" xml:"attack-perfect-parry-damage-modify,attr"`
	DefendPerfectParryReduceModify                         int32 `bns:"defend-perfect-parry-reduce-modify;required:true;min:-2147483647" json:"defend-perfect-parry-reduce-modify" xml:"defend-perfect-parry-reduce-modify,attr"`
	AttackCounterDamageModify                              int32 `bns:"attack-counter-damage-modify;required:true;min:-2147483647" json:"attack-counter-damage-modify" xml:"attack-counter-damage-modify,attr"`
	DefendCounterReduceModify                              int32 `bns:"defend-counter-reduce-modify;required:true;min:-2147483647" json:"defend-counter-reduce-modify" xml:"defend-counter-reduce-modify,attr"`
	HealPowerBasePercent                                   int16 `bns:"heal-power-base-percent;required:true;max:10000" json:"heal-power-base-percent" xml:"heal-power-base-percent,attr"`
	AoeDefendBasePercent                                   int16 `bns:"aoe-defend-base-percent;required:true;max:10000" json:"aoe-defend-base-percent" xml:"aoe-defend-base-percent,attr"`
	AoeDefendPowerValue                                    int16 `bns:"aoe-defend-power-value;required:true;max:30000" json:"aoe-defend-power-value" xml:"aoe-defend-power-value,attr"`
	HateBasePercent                                        int16 `bns:"hate-base-percent;required:true;max:10000" json:"hate-base-percent" xml:"hate-base-percent,attr"`
	HatePowerCreatureValue                                 int16 `bns:"hate-power-creature-value;required:true;max:30000" json:"hate-power-creature-value" xml:"hate-power-creature-value,attr"`
	AbnormalAttackPowerModify                              int32 `bns:"abnormal-attack-power-modify;required:true;min:-2147483647" json:"abnormal-attack-power-modify" xml:"abnormal-attack-power-modify,attr"`
	AbnormalDefendPowerModify                              int32 `bns:"abnormal-defend-power-modify;required:true;min:-2147483647" json:"abnormal-defend-power-modify" xml:"abnormal-defend-power-modify,attr"`
	HatePowerModify                                        int32 `bns:"hate-power-modify;required:true;min:-2147483647" json:"hate-power-modify" xml:"hate-power-modify,attr"`
	HealPowerModify                                        int32 `bns:"heal-power-modify;required:true;min:-2147483647" json:"heal-power-modify" xml:"heal-power-modify,attr"`
	AoeDefendPowerModify                                   int32 `bns:"aoe-defend-power-modify;required:true;min:-2147483647" json:"aoe-defend-power-modify" xml:"aoe-defend-power-modify,attr"`
	AttackAttributeValue                                   int32 `bns:"attack-attribute-value;required:true;max:300000" json:"attack-attribute-value" xml:"attack-attribute-value,attr"`
	AttackAttributeBasePercent                             int16 `bns:"attack-attribute-base-percent;required:true;max:10000" json:"attack-attribute-base-percent" xml:"attack-attribute-base-percent,attr"`
	AttackAttributeModify                                  int32 `bns:"attack-attribute-modify;required:true;min:-2147483647" json:"attack-attribute-modify" xml:"attack-attribute-modify,attr"`
	SummonAbilityRateAttackPowerCreatureMin                int16 `bns:"summon-ability-rate-attack-power-creature-min;max:30000;default:0" json:"summon-ability-rate-attack-power-creature-min" xml:"summon-ability-rate-attack-power-creature-min,attr"`
	SummonAbilityRateAttackPowerCreatureMax                int16 `bns:"summon-ability-rate-attack-power-creature-max;max:30000;default:0" json:"summon-ability-rate-attack-power-creature-max" xml:"summon-ability-rate-attack-power-creature-max,attr"`
	SummonAbilityRateDefendPowerCreatureValue              int16 `bns:"summon-ability-rate-defend-power-creature-value;max:30000;default:0" json:"summon-ability-rate-defend-power-creature-value" xml:"summon-ability-rate-defend-power-creature-value,attr"`
	SummonAbilityRatePveBossLevelNpcAttackPowerEquipMin    int16 `bns:"summon-ability-rate-pve-boss-level-npc-attack-power-equip-min;max:30000;default:0" json:"summon-ability-rate-pve-boss-level-npc-attack-power-equip-min" xml:"summon-ability-rate-pve-boss-level-npc-attack-power-equip-min,attr"`
	SummonAbilityRatePveBossLevelNpcAttackPowerEquipMax    int16 `bns:"summon-ability-rate-pve-boss-level-npc-attack-power-equip-max;max:30000;default:0" json:"summon-ability-rate-pve-boss-level-npc-attack-power-equip-max" xml:"summon-ability-rate-pve-boss-level-npc-attack-power-equip-max,attr"`
	SummonAbilityRatePveBossLevelNpcDefendPowerEquipValue  int16 `bns:"summon-ability-rate-pve-boss-level-npc-defend-power-equip-value;max:30000;default:0" json:"summon-ability-rate-pve-boss-level-npc-defend-power-equip-value" xml:"summon-ability-rate-pve-boss-level-npc-defend-power-equip-value,attr"`
	SummonAbilityRatePvpAttackPowerEquipMin                int16 `bns:"summon-ability-rate-pvp-attack-power-equip-min;max:30000;default:0" json:"summon-ability-rate-pvp-attack-power-equip-min" xml:"summon-ability-rate-pvp-attack-power-equip-min,attr"`
	SummonAbilityRatePvpAttackPowerEquipMax                int16 `bns:"summon-ability-rate-pvp-attack-power-equip-max;max:30000;default:0" json:"summon-ability-rate-pvp-attack-power-equip-max" xml:"summon-ability-rate-pvp-attack-power-equip-max,attr"`
	SummonAbilityRatePvpDefendPowerEquipValue              int16 `bns:"summon-ability-rate-pvp-defend-power-equip-value;max:30000;default:0" json:"summon-ability-rate-pvp-defend-power-equip-value" xml:"summon-ability-rate-pvp-defend-power-equip-value,attr"`
	SummonAbilityRateDefendResistPowerCreatureValue        int16 `bns:"summon-ability-rate-defend-resist-power-creature-value;max:30000;default:0" json:"summon-ability-rate-defend-resist-power-creature-value" xml:"summon-ability-rate-defend-resist-power-creature-value,attr"`
	SummonAbilityRateAttackHitBasePercent                  int16 `bns:"summon-ability-rate-attack-hit-base-percent;min:-1000;max:1000;default:0" json:"summon-ability-rate-attack-hit-base-percent" xml:"summon-ability-rate-attack-hit-base-percent,attr"`
	SummonAbilityRateAttackHitValue                        int16 `bns:"summon-ability-rate-attack-hit-value;min:-30000;max:30000;default:0" json:"summon-ability-rate-attack-hit-value" xml:"summon-ability-rate-attack-hit-value,attr"`
	SummonAbilityRateAttackPierceValue                     int16 `bns:"summon-ability-rate-attack-pierce-value;max:10000;default:0" json:"summon-ability-rate-attack-pierce-value" xml:"summon-ability-rate-attack-pierce-value,attr"`
	SummonAbilityRateAttackCriticalBasePercent             int16 `bns:"summon-ability-rate-attack-critical-base-percent;max:1000;default:0" json:"summon-ability-rate-attack-critical-base-percent" xml:"summon-ability-rate-attack-critical-base-percent,attr"`
	SummonAbilityRateAttackCriticalValue                   int16 `bns:"summon-ability-rate-attack-critical-value;max:30000;default:0" json:"summon-ability-rate-attack-critical-value" xml:"summon-ability-rate-attack-critical-value,attr"`
	SummonAbilityRateAttackCriticalDamageValue             int16 `bns:"summon-ability-rate-attack-critical-damage-value;max:30000;default:0" json:"summon-ability-rate-attack-critical-damage-value" xml:"summon-ability-rate-attack-critical-damage-value,attr"`
	SummonAbilityRateDefendCriticalBasePercent             int16 `bns:"summon-ability-rate-defend-critical-base-percent;max:1000;default:0" json:"summon-ability-rate-defend-critical-base-percent" xml:"summon-ability-rate-defend-critical-base-percent,attr"`
	SummonAbilityRateDefendCriticalValue                   int16 `bns:"summon-ability-rate-defend-critical-value;max:30000;default:0" json:"summon-ability-rate-defend-critical-value" xml:"summon-ability-rate-defend-critical-value,attr"`
	SummonAbilityRateDefendDodgeBasePercent                int16 `bns:"summon-ability-rate-defend-dodge-base-percent;max:1000;default:0" json:"summon-ability-rate-defend-dodge-base-percent" xml:"summon-ability-rate-defend-dodge-base-percent,attr"`
	SummonAbilityRateDefendDodgeValue                      int16 `bns:"summon-ability-rate-defend-dodge-value;max:30000;default:0" json:"summon-ability-rate-defend-dodge-value" xml:"summon-ability-rate-defend-dodge-value,attr"`
	SummonAbilityRateDefendParryBasePercent                int16 `bns:"summon-ability-rate-defend-parry-base-percent;max:1000;default:0" json:"summon-ability-rate-defend-parry-base-percent" xml:"summon-ability-rate-defend-parry-base-percent,attr"`
	SummonAbilityRateDefendParryValue                      int16 `bns:"summon-ability-rate-defend-parry-value;max:30000;default:0" json:"summon-ability-rate-defend-parry-value" xml:"summon-ability-rate-defend-parry-value,attr"`
	SummonAbilityRateAttackStiffDurationBasePercent        int16 `bns:"summon-ability-rate-attack-stiff-duration-base-percent;min:-1000;max:10000;default:0" json:"summon-ability-rate-attack-stiff-duration-base-percent" xml:"summon-ability-rate-attack-stiff-duration-base-percent,attr"`
	SummonAbilityRateAttackStiffDurationValue              int16 `bns:"summon-ability-rate-attack-stiff-duration-value;max:30000;default:0" json:"summon-ability-rate-attack-stiff-duration-value" xml:"summon-ability-rate-attack-stiff-duration-value,attr"`
	SummonAbilityRateDefendStiffDurationBasePercent        int16 `bns:"summon-ability-rate-defend-stiff-duration-base-percent;max:1000;default:0" json:"summon-ability-rate-defend-stiff-duration-base-percent" xml:"summon-ability-rate-defend-stiff-duration-base-percent,attr"`
	SummonAbilityRateDefendStiffDurationValue              int16 `bns:"summon-ability-rate-defend-stiff-duration-value;max:30000;default:0" json:"summon-ability-rate-defend-stiff-duration-value" xml:"summon-ability-rate-defend-stiff-duration-value,attr"`
	SummonAbilityRateCastDurationBasePercent               int16 `bns:"summon-ability-rate-cast-duration-base-percent;min:-10000;max:1000;default:0" json:"summon-ability-rate-cast-duration-base-percent" xml:"summon-ability-rate-cast-duration-base-percent,attr"`
	SummonAbilityRateCastDurationValue                     int16 `bns:"summon-ability-rate-cast-duration-value;max:30000;default:0" json:"summon-ability-rate-cast-duration-value" xml:"summon-ability-rate-cast-duration-value,attr"`
	SummonAbilityRateDefendPhysicalDamageReducePercent     int16 `bns:"summon-ability-rate-defend-physical-damage-reduce-percent;min:-10000;max:1000;default:0" json:"summon-ability-rate-defend-physical-damage-reduce-percent" xml:"summon-ability-rate-defend-physical-damage-reduce-percent,attr"`
	SummonAbilityRateDefendForceDamageReducePercent        int16 `bns:"summon-ability-rate-defend-force-damage-reduce-percent;min:-10000;max:1000;default:0" json:"summon-ability-rate-defend-force-damage-reduce-percent" xml:"summon-ability-rate-defend-force-damage-reduce-percent,attr"`
	SummonAbilityRateAttackDamageModifyPercent             int16 `bns:"summon-ability-rate-attack-damage-modify-percent;min:-1000;max:10000;default:0" json:"summon-ability-rate-attack-damage-modify-percent" xml:"summon-ability-rate-attack-damage-modify-percent,attr"`
	SummonAbilityRateAttackDamageModifyDiff                int16 `bns:"summon-ability-rate-attack-damage-modify-diff;min:-30000;max:30000;default:0" json:"summon-ability-rate-attack-damage-modify-diff" xml:"summon-ability-rate-attack-damage-modify-diff,attr"`
	SummonAbilityRateDefendDamageModifyPercent             int16 `bns:"summon-ability-rate-defend-damage-modify-percent;min:-10000;max:1000;default:0" json:"summon-ability-rate-defend-damage-modify-percent" xml:"summon-ability-rate-defend-damage-modify-percent,attr"`
	SummonAbilityRateDefendDamageModifyDiff                int16 `bns:"summon-ability-rate-defend-damage-modify-diff;min:-30000;max:30000;default:0" json:"summon-ability-rate-defend-damage-modify-diff" xml:"summon-ability-rate-defend-damage-modify-diff,attr"`
	SummonAbilityRateMaxHp                                 int32 `bns:"summon-ability-rate-max-hp;max:2000000000;default:0" json:"summon-ability-rate-max-hp" xml:"summon-ability-rate-max-hp,attr"`
	SummonAbilityRateHpRegen                               int32 `bns:"summon-ability-rate-hp-regen;max:2000000000;default:0" json:"summon-ability-rate-hp-regen" xml:"summon-ability-rate-hp-regen,attr"`
	SummonAbilityRateHpRegenCombat                         int32 `bns:"summon-ability-rate-hp-regen-combat;max:2000000000;default:0" json:"summon-ability-rate-hp-regen-combat" xml:"summon-ability-rate-hp-regen-combat,attr"`
	SummonAbilityRateAbnormalAttackBasePercent             int16 `bns:"summon-ability-rate-abnormal-attack-base-percent;max:10000;default:0" json:"summon-ability-rate-abnormal-attack-base-percent" xml:"summon-ability-rate-abnormal-attack-base-percent,attr"`
	SummonAbilityRateAbnormalAttackPowerValue              int16 `bns:"summon-ability-rate-abnormal-attack-power-value;max:30000;default:0" json:"summon-ability-rate-abnormal-attack-power-value" xml:"summon-ability-rate-abnormal-attack-power-value,attr"`
	SummonAbilityRateAbnormalDefendBasePercent             int16 `bns:"summon-ability-rate-abnormal-defend-base-percent;max:10000;default:0" json:"summon-ability-rate-abnormal-defend-base-percent" xml:"summon-ability-rate-abnormal-defend-base-percent,attr"`
	SummonAbilityRateAbnormalDefendPowerValue              int16 `bns:"summon-ability-rate-abnormal-defend-power-value;max:30000;default:0" json:"summon-ability-rate-abnormal-defend-power-value" xml:"summon-ability-rate-abnormal-defend-power-value,attr"`
	SummonAbilityRateAttackAttributeValue                  int16 `bns:"summon-ability-rate-attack-attribute-value;max:30000;default:0" json:"summon-ability-rate-attack-attribute-value" xml:"summon-ability-rate-attack-attribute-value,attr"`
	SummonAbilityRateAttackAttributeBasePercent            int16 `bns:"summon-ability-rate-attack-attribute-base-percent;max:10000;default:0" json:"summon-ability-rate-attack-attribute-base-percent" xml:"summon-ability-rate-attack-attribute-base-percent,attr"`
	DefendCriticalDamageValue                              int16 `bns:"defend-critical-damage-value;required:true;max:30000" json:"defend-critical-damage-value" xml:"defend-critical-damage-value,attr"`
	AttackAbnormalHitModify                                int32 `bns:"attack-abnormal-hit-modify;required:true;min:-2147483647" json:"attack-abnormal-hit-modify" xml:"attack-abnormal-hit-modify,attr"`
	DefendAbnormalResistanceModify                         int32 `bns:"defend-abnormal-resistance-modify;required:true;min:-2147483647" json:"defend-abnormal-resistance-modify" xml:"defend-abnormal-resistance-modify,attr"`
}

// 指定表名
func (Summonedlevel) TableName() string {
	return "SummonedlevelData.xml"
}

// 指定版本
func (Summonedlevel) TableVersion() string {
	return "2.0"
}


// SummonedlevelContentsType 枚举类型定义
type SummonedlevelContentsType string

const (
	SummonedlevelContentsType_INVALID SummonedlevelContentsType = "invalid"
	SummonedlevelContentsType_NORMAL SummonedlevelContentsType = "normal"
	SummonedlevelContentsType_DUEL SummonedlevelContentsType = "duel"
	SummonedlevelContentsType_DUNGEON SummonedlevelContentsType = "dungeon"
	SummonedlevelContentsType_BATTLE_ROYAL SummonedlevelContentsType = "battle-royal"
)

func (t *SummonedlevelContentsType) UnmarshalText(text []byte) error {
	*t = SummonedlevelContentsType(string(text))
	return nil
}

