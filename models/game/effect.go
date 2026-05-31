package game

import (
	"bnszs-data/models"
)

// Effect 模型
type Effect struct {
	models.Record
	Id                                           int32 `bns:"id;key:true;required:true;min:1;max:200000000" json:"id" xml:"id,attr"`
	Alias                                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name2                                        string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Name3                                        string `bns:"name3;max:0" json:"name3" xml:"name3,attr"`
	Level                                        int16 `bns:"level;min:1;max:200;default:1" json:"level" xml:"level,attr"`
	ShowIcon                                     bool `bns:"show-icon;max:0;default:n" json:"show-icon" xml:"show-icon,attr"`
	ShowLeftTime                                 bool `bns:"show-left-time;max:0;default:y" json:"show-left-time" xml:"show-left-time,attr"`
	ShowLinkbar                                  bool `bns:"show-linkbar;max:0;default:n" json:"show-linkbar" xml:"show-linkbar,attr"`
	TargetIndicatorIcon                          string `bns:"target-indicator-icon;max:256" json:"target-indicator-icon" xml:"target-indicator-icon,attr"`
	TargetIndicatorShow                          bool `bns:"target-indicator-show;max:0;default:n" json:"target-indicator-show" xml:"target-indicator-show,attr"`
	ShowJobIndicator                             bool `bns:"show-job-indicator;max:0;default:n" json:"show-job-indicator" xml:"show-job-indicator,attr"`
	SaveDb                                       bool `bns:"save-db;max:0;default:n" json:"save-db" xml:"save-db,attr"`
	MissProbability                              int8 `bns:"miss-probability;max:100;default:0" json:"miss-probability" xml:"miss-probability,attr"`
	PassiveDuration                              string `bns:"passive-duration;max:36000000;default:0" json:"passive-duration" xml:"passive-duration,attr"`
	PassiveInterval                              string `bns:"passive-interval;max:60000;default:0" json:"passive-interval" xml:"passive-interval,attr"`
	ExpirationDurationSec                        int32 `bns:"expiration-duration-sec;max:10000000;default:0" json:"expiration-duration-sec" xml:"expiration-duration-sec,attr"`
	StackAmount                                  int8 `bns:"stack-amount;max:127;default:0" json:"stack-amount" xml:"stack-amount,attr"`
	StackCount                                   int8 `bns:"stack-count;min:-127;max:127;default:1" json:"stack-count" xml:"stack-count,attr"`
	ReattachEffectAfterChangingStackCount        bool `bns:"reattach-effect-after-changing-stack-count;max:0;default:y" json:"reattach-effect-after-changing-stack-count" xml:"reattach-effect-after-changing-stack-count,attr"`
	TransformEffect                              string `bns:"transform-effect;max:0" json:"transform-effect" xml:"transform-effect,attr"`
	BuffType                                     EffectBuffType `bns:"buff-type;required:true;max:0" json:"buff-type" xml:"buff-type,attr"`
	BindingSkillStepType                         EffectBindingSkillStepType `bns:"binding-skill-step-type;max:0;default:execute" json:"binding-skill-step-type" xml:"binding-skill-step-type,attr"`
	ImmuneBreakerAttribute                       EffectImmuneBreakerAttribute `bns:"immune-breaker-attribute;max:0;default:none" json:"immune-breaker-attribute" xml:"immune-breaker-attribute,attr"`
	Attribute                                    EffectAttribute `bns:"attribute;repeat:8;max:0;default:none" json:"attribute" xml:"attribute,attr"`
	AttributeValue                               int64 `bns:"attribute-value;min:-9223372036854775807;max:9223372036854775807;default:0" json:"attribute-value" xml:"attribute-value,attr"`
	AttributeValue2                              int64 `bns:"attribute-value-2;min:-9223372036854775807;max:9223372036854775807;default:0" json:"attribute-value-2" xml:"attribute-value-2,attr"`
	AttributeValue3                              int64 `bns:"attribute-value-3;min:-9223372036854775807;max:9223372036854775807;default:0" json:"attribute-value-3" xml:"attribute-value-3,attr"`
	ImmuneAttribute                              EffectImmuneAttribute `bns:"immune-attribute;repeat:8;max:0;default:none" json:"immune-attribute" xml:"immune-attribute,attr"`
	ImmuneAttributeValue                         int64 `bns:"immune-attribute-value;min:-9223372036854775807;max:9223372036854775807;default:0" json:"immune-attribute-value" xml:"immune-attribute-value,attr"`
	ImmuneAttributeValue2                        int64 `bns:"immune-attribute-value-2;min:-9223372036854775807;max:9223372036854775807;default:0" json:"immune-attribute-value-2" xml:"immune-attribute-value-2,attr"`
	ImmuneAttributeValue3                        int64 `bns:"immune-attribute-value-3;min:-9223372036854775807;max:9223372036854775807;default:0" json:"immune-attribute-value-3" xml:"immune-attribute-value-3,attr"`
	Flag                                         EffectFlag `bns:"flag;repeat:4;max:0;default:none" json:"flag" xml:"flag,attr"`
	MaxStackFlag                                 EffectMaxStackFlag `bns:"max-stack-flag;max:0;default:none" json:"max-stack-flag" xml:"max-stack-flag,attr"`
	Function                                     EffectFunction `bns:"function;repeat:10;max:0;default:none" json:"function" xml:"function,attr"`
	DropFieldItem                                bool `bns:"drop-field-item;max:0;default:n" json:"drop-field-item" xml:"drop-field-item,attr"`
	DropWeaponFieldItem                          bool `bns:"drop-weapon-field-item;max:0;default:n" json:"drop-weapon-field-item" xml:"drop-weapon-field-item,attr"`
	DetachCount                                  int8 `bns:"detach-count;max:200;default:0" json:"detach-count" xml:"detach-count,attr"`
	DetachSlot                                   EffectDetachSlot `bns:"detach-slot;repeat:4;max:0;default:none" json:"detach-slot" xml:"detach-slot,attr"`
	ApplyDurationFormula                         bool `bns:"apply-duration-formula;max:0;default:n" json:"apply-duration-formula" xml:"apply-duration-formula,attr"`
	ChangeDefaultStanceByDetachTimeout           bool `bns:"change-default-stance-by-detach-timeout;max:0;default:n" json:"change-default-stance-by-detach-timeout" xml:"change-default-stance-by-detach-timeout,attr"`
	TargetCombatMode                             bool `bns:"target-combat-mode;max:0;default:n" json:"target-combat-mode" xml:"target-combat-mode,attr"`
	AoeDamage                                    bool `bns:"aoe-damage;max:0;default:n" json:"aoe-damage" xml:"aoe-damage,attr"`
	AttackAttributeCoefficientPercent            int16 `bns:"attack-attribute-coefficient-percent;max:1000;default:0" json:"attack-attribute-coefficient-percent" xml:"attack-attribute-coefficient-percent,attr"`
	InhalationLinker                             EffectInhalationLinker `bns:"inhalation-linker;max:0;default:attach" json:"inhalation-linker" xml:"inhalation-linker,attr"`
	InhalationLinked                             EffectInhalationLinked `bns:"inhalation-linked;max:0;default:attach" json:"inhalation-linked" xml:"inhalation-linked,attr"`
	MountLinker                                  EffectMountLinker `bns:"mount-linker;max:0;default:attach" json:"mount-linker" xml:"mount-linker,attr"`
	MountLinked                                  EffectMountLinked `bns:"mount-linked;max:0;default:attach" json:"mount-linked" xml:"mount-linked,attr"`
	CatchLinker                                  EffectCatchLinker `bns:"catch-linker;max:0;default:attach" json:"catch-linker" xml:"catch-linker,attr"`
	CatchLinked                                  EffectCatchLinked `bns:"catch-linked;max:0;default:attach" json:"catch-linked" xml:"catch-linked,attr"`
	FactionScoreMin                              int32 `bns:"faction-score-min;min:-2147483647;default:0" json:"faction-score-min" xml:"faction-score-min,attr"`
	FactionScoreMax                              int32 `bns:"faction-score-max;min:-2147483647;default:0" json:"faction-score-max" xml:"faction-score-max,attr"`
	LeaveZoneDetach                              bool `bns:"leave-zone-detach;max:0;default:n" json:"leave-zone-detach" xml:"leave-zone-detach,attr"`
	NotDeadToExhaustionDetach                    bool `bns:"not-dead-to-exhaustion-detach;max:0;default:y" json:"not-dead-to-exhaustion-detach" xml:"not-dead-to-exhaustion-detach,attr"`
	EffectRegionLeavedDetach                     bool `bns:"effect-region-leaved-detach;max:0;default:n" json:"effect-region-leaved-detach" xml:"effect-region-leaved-detach,attr"`
	InvokedByEffect                              bool `bns:"invoked-by-effect;max:0;default:n" json:"invoked-by-effect" xml:"invoked-by-effect,attr"`
	EventEffectTarget                            EffectEventEffectTarget `bns:"event-effect-target;repeat:4;max:0;default:none" json:"event-effect-target" xml:"event-effect-target,attr"`
	EventEffect                                  []string `bns:"event-effect;repeat:4;max:0" json:"event-effect" xml:"event-effect,attr"`
	SecondSlotEventEffectTarget                  EffectSecondSlotEventEffectTarget `bns:"second-slot-event-effect-target;repeat:4;max:0;default:none" json:"second-slot-event-effect-target" xml:"second-slot-event-effect-target,attr"`
	SecondSlotEventEffect                        []string `bns:"second-slot-event-effect;repeat:4;max:0" json:"second-slot-event-effect" xml:"second-slot-event-effect,attr"`
	ThirdSlotEventEffectTarget                   EffectThirdSlotEventEffectTarget `bns:"third-slot-event-effect-target;repeat:4;max:0;default:none" json:"third-slot-event-effect-target" xml:"third-slot-event-effect-target,attr"`
	ThirdSlotEventEffect                         []string `bns:"third-slot-event-effect;repeat:4;max:0" json:"third-slot-event-effect" xml:"third-slot-event-effect,attr"`
	FourthSlotEventEffectTarget                  EffectFourthSlotEventEffectTarget `bns:"fourth-slot-event-effect-target;repeat:4;max:0;default:none" json:"fourth-slot-event-effect-target" xml:"fourth-slot-event-effect-target,attr"`
	FourthSlotEventEffect                        []string `bns:"fourth-slot-event-effect;repeat:4;max:0" json:"fourth-slot-event-effect" xml:"fourth-slot-event-effect,attr"`
	ModifyAbility                                EffectModifyAbility `bns:"modify-ability;repeat:8;max:0;default:creature_field_none" json:"modify-ability" xml:"modify-ability,attr"`
	ModifyAbilityDiff                            []int64 `bns:"modify-ability-diff;repeat:8;min:-9223372036854775807;max:9223372036854775807;default:0" json:"modify-ability-diff" xml:"modify-ability-diff,attr"`
	ModifyAbilityPercent                         []int16 `bns:"modify-ability-percent;repeat:8;min:-32768;max:32767;default:0" json:"modify-ability-percent" xml:"modify-ability-percent,attr"`
	PassiveMoveanimIdle                          EffectPassiveMoveanimIdle `bns:"passive-moveanim-idle;max:0;default:normal" json:"passive-moveanim-idle" xml:"passive-moveanim-idle,attr"`
	PauseAutoTargeting                           bool `bns:"pause-auto-targeting;max:0;default:n" json:"pause-auto-targeting" xml:"pause-auto-targeting,attr"`
	NotTargetable                                bool `bns:"not-targetable;max:0;default:n" json:"not-targetable" xml:"not-targetable,attr"`
	IsDotEffect                                  bool `bns:"is-dot-effect;max:0;default:n" json:"is-dot-effect" xml:"is-dot-effect,attr"`
	NoCriticalHit                                bool `bns:"no-critical-hit;max:0;default:n" json:"no-critical-hit" xml:"no-critical-hit,attr"`
	PartyBroadcast                               bool `bns:"party-broadcast;max:0;default:n" json:"party-broadcast" xml:"party-broadcast,attr"`
	UiSlot                                       EffectUiSlot `bns:"ui-slot;max:0;default:none" json:"ui-slot" xml:"ui-slot,attr"`
	UiCategory                                   EffectUiCategory `bns:"ui-category;max:0;default:none" json:"ui-category" xml:"ui-category,attr"`
	UseExtraSkillStackCount                      bool `bns:"use-extra-skill-stack-count;max:0;default:false" json:"use-extra-skill-stack-count" xml:"use-extra-skill-stack-count,attr"`
	CombatJob                                    models.JobSeq `bns:"combat-job;repeat:2;max:0;default:job-none" json:"combat-job" xml:"combat-job,attr"`
	UiDifficult                                  bool `bns:"ui-difficult;max:0;default:n" json:"ui-difficult" xml:"ui-difficult,attr"`
	IsTransformEffect                            bool `bns:"is-transform-effect;max:0;default:n" json:"is-transform-effect" xml:"is-transform-effect,attr"`
	IsReuseStandbyEffect                         bool `bns:"is-reuse-standby-effect;max:0;default:n" json:"is-reuse-standby-effect" xml:"is-reuse-standby-effect,attr"`
	ItemType                                     EffectItemType `bns:"item-type;max:0;default:none" json:"item-type" xml:"item-type,attr"`
	IsPowergaugeEffect                           bool `bns:"is-powergauge-effect;max:0;default:n" json:"is-powergauge-effect" xml:"is-powergauge-effect,attr"`
	IgnoreHideBuffGraphEffect                    bool `bns:"ignore-hide-buff-graph-effect;max:0;default:y" json:"ignore-hide-buff-graph-effect" xml:"ignore-hide-buff-graph-effect,attr"`
	IsBattleRoyalFieldPcInfo                     bool `bns:"is-battle-royal-field-pc-info;max:0;default:n" json:"is-battle-royal-field-pc-info" xml:"is-battle-royal-field-pc-info,attr"`
	BattleRoyalFieldEffectPouchGroup             EffectBattleRoyalFieldEffectPouchGroup `bns:"battle-royal-field-effect-pouch-group;max:0;default:none" json:"battle-royal-field-effect-pouch-group" xml:"battle-royal-field-effect-pouch-group,attr"`
	GroceryEffectType                            EffectGroceryEffectType `bns:"grocery-effect-type;max:0;default:etc" json:"grocery-effect-type" xml:"grocery-effect-type,attr"`
	GroceryEffectLevel                           int16 `bns:"grocery-effect-level;max:1000;default:0" json:"grocery-effect-level" xml:"grocery-effect-level,attr"`
	KnockbackJump                                bool `bns:"knockback-jump;max:0;default:n" json:"knockback-jump" xml:"knockback-jump,attr"`
	Idleanimpriority                             int8 `bns:"idleanimpriority;max:100;default:0" json:"idleanimpriority" xml:"idleanimpriority,attr"`
	NormalComponent                              string `bns:"normal-component;max:256" json:"normal-component" xml:"normal-component,attr"`
	CriticalComponent                            string `bns:"critical-component;max:256" json:"critical-component" xml:"critical-component,attr"`
	BackNormalComponent                          string `bns:"back-normal-component;max:256" json:"back-normal-component" xml:"back-normal-component,attr"`
	BackCriticalComponent                        string `bns:"back-critical-component;max:256" json:"back-critical-component" xml:"back-critical-component,attr"`
	BuffContinuanceComponent                     string `bns:"buff-continuance-component;max:256" json:"buff-continuance-component" xml:"buff-continuance-component,attr"`
	ImmuneBuffComponent                          string `bns:"immune-buff-component;max:256" json:"immune-buff-component" xml:"immune-buff-component,attr"`
	DetachShow                                   string `bns:"detach-show;max:256" json:"detach-show" xml:"detach-show,attr"`
	DispelShow                                   string `bns:"dispel-show;max:256" json:"dispel-show" xml:"dispel-show,attr"`
	PlayDetachShowHide                           bool `bns:"play-detach-show-hide;max:0;default:n" json:"play-detach-show-hide" xml:"play-detach-show-hide,attr"`
	DieShow                                      string `bns:"die-show;max:256" json:"die-show" xml:"die-show,attr"`
	AdditionalDieShow                            string `bns:"additional-die-show;max:256" json:"additional-die-show" xml:"additional-die-show,attr"`
	ExhaustionShow                               string `bns:"exhaustion-show;max:256" json:"exhaustion-show" xml:"exhaustion-show,attr"`
	ImmunedShow                                  string `bns:"immuned-show;max:256" json:"immuned-show" xml:"immuned-show,attr"`
	CasterShow                                   string `bns:"caster-show;max:256" json:"caster-show" xml:"caster-show,attr"`
	FireShow                                     string `bns:"fire-show;max:256" json:"fire-show" xml:"fire-show,attr"`
	AnimationFreeze                              bool `bns:"animation-freeze;max:0;default:n" json:"animation-freeze" xml:"animation-freeze,attr"`
	IconTexture                                  string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex                                    int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	Icon                                         models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	Description2                                 string `bns:"description2;max:0" json:"description2" xml:"description2,attr"`
	Description3                                 string `bns:"description3;max:0" json:"description3" xml:"description3,attr"`
	Description4                                 string `bns:"description4;max:0" json:"description4" xml:"description4,attr"`
	Description5                                 string `bns:"description5;max:0" json:"description5" xml:"description5,attr"`
	DescriptionConstellation                     string `bns:"description-constellation;max:0" json:"description-constellation" xml:"description-constellation,attr"`
	Description2ArgType                          EffectDescription2ArgType `bns:"description2-arg-type;repeat:4;max:0;default:none" json:"description2-arg-type" xml:"description2-arg-type,attr"`
	Description2ArgValue                         []string `bns:"description2-arg-value;repeat:4;max:70" json:"description2-arg-value" xml:"description2-arg-value,attr"`
	MountAttachDuration                          string `bns:"mount-attach-duration;max:1800000;default:0" json:"mount-attach-duration" xml:"mount-attach-duration,attr"`
	MountDetachDuration                          string `bns:"mount-detach-duration;max:1800000;default:0" json:"mount-detach-duration" xml:"mount-detach-duration,attr"`
	LinkerAbnormal                               string `bns:"linker-abnormal;max:0" json:"linker-abnormal" xml:"linker-abnormal,attr"`
	LinkeeAbnormal                               string `bns:"linkee-abnormal;max:0" json:"linkee-abnormal" xml:"linkee-abnormal,attr"`
	LinkAttachDuration                           string `bns:"link-attach-duration;max:1800000;default:0" json:"link-attach-duration" xml:"link-attach-duration,attr"`
	LinkDetachDuration                           string `bns:"link-detach-duration;max:1800000;default:0" json:"link-detach-duration" xml:"link-detach-duration,attr"`
	CatchLegsPhysics                             bool `bns:"catch-legs-physics;max:0;default:n" json:"catch-legs-physics" xml:"catch-legs-physics,attr"`
	CatchArmsPhysics                             bool `bns:"catch-arms-physics;max:0;default:n" json:"catch-arms-physics" xml:"catch-arms-physics,attr"`
	CatchBodyPhysics                             bool `bns:"catch-body-physics;max:0;default:n" json:"catch-body-physics" xml:"catch-body-physics,attr"`
	CameraBlock                                  bool `bns:"camera-block;max:0;default:n" json:"camera-block" xml:"camera-block,attr"`
	BattleMessageType                            EffectBattleMessageType `bns:"battle-message-type;max:0;default:all-message" json:"battle-message-type" xml:"battle-message-type,attr"`
	FlashSoundMode                               string `bns:"flash-sound-mode;max:80" json:"flash-sound-mode" xml:"flash-sound-mode,attr"`
	Skillresultpriority                          int8 `bns:"skillresultpriority;max:100;default:0" json:"skillresultpriority" xml:"skillresultpriority,attr"`
	HitShow                                      string `bns:"hit-show;max:256" json:"hit-show" xml:"hit-show,attr"`
	MissShow                                     string `bns:"miss-show;max:256" json:"miss-show" xml:"miss-show,attr"`
	DodgeShow                                    string `bns:"dodge-show;max:256" json:"dodge-show" xml:"dodge-show,attr"`
	ParryShow                                    string `bns:"parry-show;max:256" json:"parry-show" xml:"parry-show,attr"`
	PerfectParryShow                             string `bns:"perfect-parry-show;max:256" json:"perfect-parry-show" xml:"perfect-parry-show,attr"`
	BounceShow                                   string `bns:"bounce-show;max:256" json:"bounce-show" xml:"bounce-show,attr"`
	ConterShow                                   string `bns:"conter-show;max:256" json:"conter-show" xml:"conter-show,attr"`
	CriticalHitShow                              string `bns:"critical-hit-show;max:256" json:"critical-hit-show" xml:"critical-hit-show,attr"`
	Damagesignal                                 bool `bns:"damagesignal;max:0;default:n" json:"damagesignal" xml:"damagesignal,attr"`
	PlayDespawnShow                              bool `bns:"play-despawn-show;max:0;default:n" json:"play-despawn-show" xml:"play-despawn-show,attr"`
	PlayTransit                                  bool `bns:"play-transit;max:0;default:n" json:"play-transit" xml:"play-transit,attr"`
	TransitTime                                  string `bns:"transit-time;max:1800000;default:0" json:"transit-time" xml:"transit-time,attr"`
	DuelWarp                                     EffectDuelWarp `bns:"duel-warp;max:0;default:none" json:"duel-warp" xml:"duel-warp,attr"`
	AttachNotifyMessage                          string `bns:"attach-notify-message;max:0" json:"attach-notify-message" xml:"attach-notify-message,attr"`
	DescriptionItemRandomOption                  string `bns:"description-item-random-option;max:0" json:"description-item-random-option" xml:"description-item-random-option,attr"`
	BlockReattachWhenEncounterSyncPlayer         bool `bns:"block-reattach-when-encounter-sync-player;max:0;default:n" json:"block-reattach-when-encounter-sync-player" xml:"block-reattach-when-encounter-sync-player,attr"`
	EffectNone                                   EffectNone `bns:"none" json:"none" xml:"none"`
	EffectAccumulatedDamageToAnyone              EffectAccumulatedDamageToAnyone `bns:"accumulated-damage-to-anyone" json:"accumulated-damage-to-anyone" xml:"accumulated-damage-to-anyone"`
	EffectAccumulatedDamageFrom1                 EffectAccumulatedDamageFrom1 `bns:"accumulated-damage-from-1" json:"accumulated-damage-from-1" xml:"accumulated-damage-from-1"`
	EffectAccumulatedDamageFrom2                 EffectAccumulatedDamageFrom2 `bns:"accumulated-damage-from-2" json:"accumulated-damage-from-2" xml:"accumulated-damage-from-2"`
	EffectAccumulatedDamageFrom3                 EffectAccumulatedDamageFrom3 `bns:"accumulated-damage-from-3" json:"accumulated-damage-from-3" xml:"accumulated-damage-from-3"`
	EffectMeleePhysicalAttack                    EffectMeleePhysicalAttack `bns:"melee-physical-attack" json:"melee-physical-attack" xml:"melee-physical-attack"`
	EffectMeleePhysicalAttackHate                EffectMeleePhysicalAttackHate `bns:"melee-physical-attack-hate" json:"melee-physical-attack-hate" xml:"melee-physical-attack-hate"`
	EffectMeleePhysicalAttackDrain               EffectMeleePhysicalAttackDrain `bns:"melee-physical-attack-drain" json:"melee-physical-attack-drain" xml:"melee-physical-attack-drain"`
	EffectForceAttackHpDrain                     EffectForceAttackHpDrain `bns:"force-attack-hp-drain" json:"force-attack-hp-drain" xml:"force-attack-hp-drain"`
	EffectForceAttackSpDrain                     EffectForceAttackSpDrain `bns:"force-attack-sp-drain" json:"force-attack-sp-drain" xml:"force-attack-sp-drain"`
	EffectMeleePhysicalAttackSpDrain             EffectMeleePhysicalAttackSpDrain `bns:"melee-physical-attack-sp-drain" json:"melee-physical-attack-sp-drain" xml:"melee-physical-attack-sp-drain"`
	EffectMeleePhysicalAttackHpSpDrain           EffectMeleePhysicalAttackHpSpDrain `bns:"melee-physical-attack-hp-sp-drain" json:"melee-physical-attack-hp-sp-drain" xml:"melee-physical-attack-hp-sp-drain"`
	EffectForceAttackHpSpDrain                   EffectForceAttackHpSpDrain `bns:"force-attack-hp-sp-drain" json:"force-attack-hp-sp-drain" xml:"force-attack-hp-sp-drain"`
	EffectRangePhysicalAttack                    EffectRangePhysicalAttack `bns:"range-physical-attack" json:"range-physical-attack" xml:"range-physical-attack"`
	EffectForceAttack                            EffectForceAttack `bns:"force-attack" json:"force-attack" xml:"force-attack"`
	EffectForceAttackHate                        EffectForceAttackHate `bns:"force-attack-hate" json:"force-attack-hate" xml:"force-attack-hate"`
	EffectSpeedPhysicalAttack                    EffectSpeedPhysicalAttack `bns:"speed-physical-attack" json:"speed-physical-attack" xml:"speed-physical-attack"`
	EffectPartAttack                             EffectPartAttack `bns:"part-attack" json:"part-attack" xml:"part-attack"`
	EffectStance                                 EffectStance `bns:"stance" json:"stance" xml:"stance"`
	EffectHpHeal                                 EffectHpHeal `bns:"hp-heal" json:"hp-heal" xml:"hp-heal"`
	EffectHpHealAttackPower                      EffectHpHealAttackPower `bns:"hp-heal-attack-power" json:"hp-heal-attack-power" xml:"hp-heal-attack-power"`
	EffectHpDamage                               EffectHpDamage `bns:"hp-damage" json:"hp-damage" xml:"hp-damage"`
	EffectHpSetFixedValue                        EffectHpSetFixedValue `bns:"hp-set-fixed-value" json:"hp-set-fixed-value" xml:"hp-set-fixed-value"`
	EffectHpSetMaxHpFixedPercent                 EffectHpSetMaxHpFixedPercent `bns:"hp-set-max-hp-fixed-percent" json:"hp-set-max-hp-fixed-percent" xml:"hp-set-max-hp-fixed-percent"`
	EffectGuardGaugeHeal                         EffectGuardGaugeHeal `bns:"guard-gauge-heal" json:"guard-gauge-heal" xml:"guard-gauge-heal"`
	EffectGuardGaugeDamage                       EffectGuardGaugeDamage `bns:"guard-gauge-damage" json:"guard-gauge-damage" xml:"guard-gauge-damage"`
	EffectFoodIntervalHpHeal                     EffectFoodIntervalHpHeal `bns:"food-interval-hp-heal" json:"food-interval-hp-heal" xml:"food-interval-hp-heal"`
	EffectSetImmuneBreaker                       EffectSetImmuneBreaker `bns:"set-immune-breaker" json:"set-immune-breaker" xml:"set-immune-breaker"`
	EffectSpHeal                                 EffectSpHeal `bns:"sp-heal" json:"sp-heal" xml:"sp-heal"`
	EffectSpDamage                               EffectSpDamage `bns:"sp-damage" json:"sp-damage" xml:"sp-damage"`
	EffectDesireIncrease                         EffectDesireIncrease `bns:"desire-increase" json:"desire-increase" xml:"desire-increase"`
	EffectSetMinHate                             EffectSetMinHate `bns:"set-min-hate" json:"set-min-hate" xml:"set-min-hate"`
	EffectSetMaxHate                             EffectSetMaxHate `bns:"set-max-hate" json:"set-max-hate" xml:"set-max-hate"`
	EffectRuinPhantom                            EffectRuinPhantom `bns:"ruin-phantom" json:"ruin-phantom" xml:"ruin-phantom"`
	EffectShoutPhysicalAttack                    EffectShoutPhysicalAttack `bns:"shout-physical-attack" json:"shout-physical-attack" xml:"shout-physical-attack"`
	EffectResurrection                           EffectResurrection `bns:"resurrection" json:"resurrection" xml:"resurrection"`
	EffectHpDrain                                EffectHpDrain `bns:"hp-drain" json:"hp-drain" xml:"hp-drain"`
	EffectHpTransfer                             EffectHpTransfer `bns:"hp-transfer" json:"hp-transfer" xml:"hp-transfer"`
	EffectCastCancel                             EffectCastCancel `bns:"cast-cancel" json:"cast-cancel" xml:"cast-cancel"`
	EffectUnlink                                 EffectUnlink `bns:"unlink" json:"unlink" xml:"unlink"`
	EffectExtendLink                             EffectExtendLink `bns:"extend-link" json:"extend-link" xml:"extend-link"`
	EffectExtendEffect                           EffectExtendEffect `bns:"extend-effect" json:"extend-effect" xml:"extend-effect"`
	EffectFluctuationTimeEffect                  EffectFluctuationTimeEffect `bns:"fluctuation-time-effect" json:"fluctuation-time-effect" xml:"fluctuation-time-effect"`
	EffectDispelType                             EffectDispelType `bns:"dispel-type" json:"dispel-type" xml:"dispel-type"`
	EffectDispelAttribute                        EffectDispelAttribute `bns:"dispel-attribute" json:"dispel-attribute" xml:"dispel-attribute"`
	EffectDispelBuff                             EffectDispelBuff `bns:"dispel-buff" json:"dispel-buff" xml:"dispel-buff"`
	EffectDispelDebuff                           EffectDispelDebuff `bns:"dispel-debuff" json:"dispel-debuff" xml:"dispel-debuff"`
	EffectTransit                                EffectTransit `bns:"transit" json:"transit" xml:"transit"`
	EffectReturn                                 EffectReturn `bns:"return" json:"return" xml:"return"`
	EffectReturnToBasecamp                       EffectReturnToBasecamp `bns:"return-to-basecamp" json:"return-to-basecamp" xml:"return-to-basecamp"`
	EffectReturnSimSkill                         EffectReturnSimSkill `bns:"return-sim-skill" json:"return-sim-skill" xml:"return-sim-skill"`
	EffectInstantaneousDeath                     EffectInstantaneousDeath `bns:"instantaneous-death" json:"instantaneous-death" xml:"instantaneous-death"`
	EffectInternalForceAttack                    EffectInternalForceAttack `bns:"internal-force-attack" json:"internal-force-attack" xml:"internal-force-attack"`
	EffectRefillVitality                         EffectRefillVitality `bns:"refill-vitality" json:"refill-vitality" xml:"refill-vitality"`
	EffectRecoveryContentQuota                   EffectRecoveryContentQuota `bns:"recovery-content-quota" json:"recovery-content-quota" xml:"recovery-content-quota"`
	EffectIncreaseSpecialSkillGauge              EffectIncreaseSpecialSkillGauge `bns:"increase-special-skill-gauge" json:"increase-special-skill-gauge" xml:"increase-special-skill-gauge"`
	EffectIncreaseCasterSpecialSkillGauge        EffectIncreaseCasterSpecialSkillGauge `bns:"increase-caster-special-skill-gauge" json:"increase-caster-special-skill-gauge" xml:"increase-caster-special-skill-gauge"`
	EffectModifyBreakGauge                       EffectModifyBreakGauge `bns:"modify-break-gauge" json:"modify-break-gauge" xml:"modify-break-gauge"`
	EffectAdditionalHpHeal                       EffectAdditionalHpHeal `bns:"additional-hp-heal" json:"additional-hp-heal" xml:"additional-hp-heal"`
	EffectBound                                  EffectBound `bns:"bound" json:"bound" xml:"bound"`
	EffectLink                                   EffectLink `bns:"link" json:"link" xml:"link"`
	EffectKnockback                              EffectKnockback `bns:"knockback" json:"knockback" xml:"knockback"`
	EffectTumbling                               EffectTumbling `bns:"tumbling" json:"tumbling" xml:"tumbling"`
	EffectDetection                              EffectDetection `bns:"detection" json:"detection" xml:"detection"`
	EffectPutInSword                             EffectPutInSword `bns:"put-in-sword" json:"put-in-sword" xml:"put-in-sword"`
	EffectBindPhantom                            EffectBindPhantom `bns:"bind-phantom" json:"bind-phantom" xml:"bind-phantom"`
	EffectBleeding                               EffectBleeding `bns:"bleeding" json:"bleeding" xml:"bleeding"`
	EffectBuffMaxHp                              EffectBuffMaxHp `bns:"buff-max-hp" json:"buff-max-hp" xml:"buff-max-hp"`
	EffectBuffMaxSp                              EffectBuffMaxSp `bns:"buff-max-sp" json:"buff-max-sp" xml:"buff-max-sp"`
	EffectAdditionalHp                           EffectAdditionalHp `bns:"additional-hp" json:"additional-hp" xml:"additional-hp"`
	EffectAdditionalHp2                          EffectAdditionalHp2 `bns:"additional-hp2" json:"additional-hp2" xml:"additional-hp2"`
	EffectAdditionalHp3                          EffectAdditionalHp3 `bns:"additional-hp3" json:"additional-hp3" xml:"additional-hp3"`
	EffectStun                                   EffectStun `bns:"stun" json:"stun" xml:"stun"`
	EffectImmuneAttribute                        EffectImmuneAttribute `bns:"immune-attribute" json:"immune-attribute" xml:"immune-attribute"`
	EffectImmuneDebuff                           EffectImmuneDebuff `bns:"immune-debuff" json:"immune-debuff" xml:"immune-debuff"`
	EffectInvincible                             EffectInvincible `bns:"invincible" json:"invincible" xml:"invincible"`
	EffectSilent                                 EffectSilent `bns:"silent" json:"silent" xml:"silent"`
	EffectSealMilitaryArts                       EffectSealMilitaryArts `bns:"seal-military-arts" json:"seal-military-arts" xml:"seal-military-arts"`
	EffectProvocation                            EffectProvocation `bns:"provocation" json:"provocation" xml:"provocation"`
	EffectIncreaseDefencePower                   EffectIncreaseDefencePower `bns:"increase-defence-power" json:"increase-defence-power" xml:"increase-defence-power"`
	EffectIntervalHpHeal                         EffectIntervalHpHeal `bns:"interval-hp-heal" json:"interval-hp-heal" xml:"interval-hp-heal"`
	EffectIntervalHpHeal2                        EffectIntervalHpHeal2 `bns:"interval-hp-heal-2" json:"interval-hp-heal-2" xml:"interval-hp-heal-2"`
	EffectIntervalHpHeal3                        EffectIntervalHpHeal3 `bns:"interval-hp-heal-3" json:"interval-hp-heal-3" xml:"interval-hp-heal-3"`
	EffectItemIntervalHpHeal                     EffectItemIntervalHpHeal `bns:"item-interval-hp-heal" json:"item-interval-hp-heal" xml:"item-interval-hp-heal"`
	EffectItemIntervalHpHeal2                    EffectItemIntervalHpHeal2 `bns:"item-interval-hp-heal-2" json:"item-interval-hp-heal-2" xml:"item-interval-hp-heal-2"`
	EffectItemIntervalHpHeal3                    EffectItemIntervalHpHeal3 `bns:"item-interval-hp-heal-3" json:"item-interval-hp-heal-3" xml:"item-interval-hp-heal-3"`
	EffectIntervalHpDamage                       EffectIntervalHpDamage `bns:"interval-hp-damage" json:"interval-hp-damage" xml:"interval-hp-damage"`
	EffectIntervalHpDamage2                      EffectIntervalHpDamage2 `bns:"interval-hp-damage-2" json:"interval-hp-damage-2" xml:"interval-hp-damage-2"`
	EffectIntervalHpDamage3                      EffectIntervalHpDamage3 `bns:"interval-hp-damage-3" json:"interval-hp-damage-3" xml:"interval-hp-damage-3"`
	EffectIntervalSpHeal                         EffectIntervalSpHeal `bns:"interval-sp-heal" json:"interval-sp-heal" xml:"interval-sp-heal"`
	EffectIntervalSpHeal2                        EffectIntervalSpHeal2 `bns:"interval-sp-heal-2" json:"interval-sp-heal-2" xml:"interval-sp-heal-2"`
	EffectIntervalSpHeal3                        EffectIntervalSpHeal3 `bns:"interval-sp-heal-3" json:"interval-sp-heal-3" xml:"interval-sp-heal-3"`
	EffectIntervalSpHeal4                        EffectIntervalSpHeal4 `bns:"interval-sp-heal-4" json:"interval-sp-heal-4" xml:"interval-sp-heal-4"`
	EffectIntervalSpHeal5                        EffectIntervalSpHeal5 `bns:"interval-sp-heal-5" json:"interval-sp-heal-5" xml:"interval-sp-heal-5"`
	EffectIntervalSpHeal6                        EffectIntervalSpHeal6 `bns:"interval-sp-heal-6" json:"interval-sp-heal-6" xml:"interval-sp-heal-6"`
	EffectIntervalSpHeal7                        EffectIntervalSpHeal7 `bns:"interval-sp-heal-7" json:"interval-sp-heal-7" xml:"interval-sp-heal-7"`
	EffectItemIntervalSpHeal1                    EffectItemIntervalSpHeal1 `bns:"item-interval-sp-heal-1" json:"item-interval-sp-heal-1" xml:"item-interval-sp-heal-1"`
	EffectItemIntervalSpHeal2                    EffectItemIntervalSpHeal2 `bns:"item-interval-sp-heal-2" json:"item-interval-sp-heal-2" xml:"item-interval-sp-heal-2"`
	EffectItemIntervalSpHeal3                    EffectItemIntervalSpHeal3 `bns:"item-interval-sp-heal-3" json:"item-interval-sp-heal-3" xml:"item-interval-sp-heal-3"`
	EffectItemIntervalSpHeal4                    EffectItemIntervalSpHeal4 `bns:"item-interval-sp-heal-4" json:"item-interval-sp-heal-4" xml:"item-interval-sp-heal-4"`
	EffectIntervalSpDamage                       EffectIntervalSpDamage `bns:"interval-sp-damage" json:"interval-sp-damage" xml:"interval-sp-damage"`
	EffectIntervalGuardGaugeHeal                 EffectIntervalGuardGaugeHeal `bns:"interval-guard-gauge-heal" json:"interval-guard-gauge-heal" xml:"interval-guard-gauge-heal"`
	EffectStagger                                EffectStagger `bns:"stagger" json:"stagger" xml:"stagger"`
	EffectFlash                                  EffectFlash `bns:"flash" json:"flash" xml:"flash"`
	EffectInternalInjury                         EffectInternalInjury `bns:"internal-injury" json:"internal-injury" xml:"internal-injury"`
	EffectMidair1                                EffectMidair1 `bns:"midair-1" json:"midair-1" xml:"midair-1"`
	EffectMidair2                                EffectMidair2 `bns:"midair-2" json:"midair-2" xml:"midair-2"`
	EffectMidair3                                EffectMidair3 `bns:"midair-3" json:"midair-3" xml:"midair-3"`
	EffectDown                                   EffectDown `bns:"down" json:"down" xml:"down"`
	EffectSwoon                                  EffectSwoon `bns:"swoon" json:"swoon" xml:"swoon"`
	EffectKneel                                  EffectKneel `bns:"kneel" json:"kneel" xml:"kneel"`
	EffectKnobAttack                             EffectKnobAttack `bns:"knob-attack" json:"knob-attack" xml:"knob-attack"`
	EffectBuffParry                              EffectBuffParry `bns:"buff-parry" json:"buff-parry" xml:"buff-parry"`
	EffectBuffBounce                             EffectBuffBounce `bns:"buff-bounce" json:"buff-bounce" xml:"buff-bounce"`
	EffectOpeningEyes                            EffectOpeningEyes `bns:"opening-eyes" json:"opening-eyes" xml:"opening-eyes"`
	EffectImmediatelyExec                        EffectImmediatelyExec `bns:"immediately-exec" json:"immediately-exec" xml:"immediately-exec"`
	EffectIncreaseForceDamage                    EffectIncreaseForceDamage `bns:"increase-force-damage" json:"increase-force-damage" xml:"increase-force-damage"`
	EffectIncreaseHeal                           EffectIncreaseHeal `bns:"increase-heal" json:"increase-heal" xml:"increase-heal"`
	EffectForceAmplification                     EffectForceAmplification `bns:"force-amplification" json:"force-amplification" xml:"force-amplification"`
	EffectConcentration                          EffectConcentration `bns:"concentration" json:"concentration" xml:"concentration"`
	EffectSpecialDeification                     EffectSpecialDeification `bns:"special-deification" json:"special-deification" xml:"special-deification"`
	EffectMarking                                EffectMarking `bns:"marking" json:"marking" xml:"marking"`
	EffectVitalAttacked                          EffectVitalAttacked `bns:"vital-attacked" json:"vital-attacked" xml:"vital-attacked"`
	EffectInfinityShot                           EffectInfinityShot `bns:"infinity-shot" json:"infinity-shot" xml:"infinity-shot"`
	EffectExternalInjury                         EffectExternalInjury `bns:"external-injury" json:"external-injury" xml:"external-injury"`
	EffectExternalInjuryDamage                   EffectExternalInjuryDamage `bns:"external-injury-damage" json:"external-injury-damage" xml:"external-injury-damage"`
	EffectEmbers                                 EffectEmbers `bns:"embers" json:"embers" xml:"embers"`
	EffectEmbersExplosion                        EffectEmbersExplosion `bns:"embers-explosion" json:"embers-explosion" xml:"embers-explosion"`
	EffectForceSeed                              EffectForceSeed `bns:"force-seed" json:"force-seed" xml:"force-seed"`
	EffectFrostbite                              EffectFrostbite `bns:"frostbite" json:"frostbite" xml:"frostbite"`
	EffectFrostbiteDrain                         EffectFrostbiteDrain `bns:"frostbite-drain" json:"frostbite-drain" xml:"frostbite-drain"`
	EffectMagneticSeal                           EffectMagneticSeal `bns:"magnetic-seal" json:"magnetic-seal" xml:"magnetic-seal"`
	EffectFastFreezing                           EffectFastFreezing `bns:"fast-freezing" json:"fast-freezing" xml:"fast-freezing"`
	EffectRupture                                EffectRupture `bns:"rupture" json:"rupture" xml:"rupture"`
	EffectImpregnability                         EffectImpregnability `bns:"impregnability" json:"impregnability" xml:"impregnability"`
	EffectPrickblood                             EffectPrickblood `bns:"prickblood" json:"prickblood" xml:"prickblood"`
	EffectDefence                                EffectDefence `bns:"defence" json:"defence" xml:"defence"`
	EffectWildfire1                              EffectWildfire1 `bns:"wildfire-1" json:"wildfire-1" xml:"wildfire-1"`
	EffectWildfire2                              EffectWildfire2 `bns:"wildfire-2" json:"wildfire-2" xml:"wildfire-2"`
	EffectWildfire3                              EffectWildfire3 `bns:"wildfire-3" json:"wildfire-3" xml:"wildfire-3"`
	EffectWildfire1Explosion                     EffectWildfire1Explosion `bns:"wildfire-1-explosion" json:"wildfire-1-explosion" xml:"wildfire-1-explosion"`
	EffectWildfire2Explosion                     EffectWildfire2Explosion `bns:"wildfire-2-explosion" json:"wildfire-2-explosion" xml:"wildfire-2-explosion"`
	EffectWildfire3Explosion                     EffectWildfire3Explosion `bns:"wildfire-3-explosion" json:"wildfire-3-explosion" xml:"wildfire-3-explosion"`
	EffectHide                                   EffectHide `bns:"hide" json:"hide" xml:"hide"`
	EffectBurrow                                 EffectBurrow `bns:"burrow" json:"burrow" xml:"burrow"`
	EffectBurrowScan                             EffectBurrowScan `bns:"burrow-scan" json:"burrow-scan" xml:"burrow-scan"`
	EffectSmokescreen                            EffectSmokescreen `bns:"smokescreen" json:"smokescreen" xml:"smokescreen"`
	EffectDetectHiding                           EffectDetectHiding `bns:"detect-hiding" json:"detect-hiding" xml:"detect-hiding"`
	EffectPoisonFog                              EffectPoisonFog `bns:"poison-fog" json:"poison-fog" xml:"poison-fog"`
	EffectStruggle                               EffectStruggle `bns:"struggle" json:"struggle" xml:"struggle"`
	EffectModifyAbility1                         EffectModifyAbility1 `bns:"modify-ability-1" json:"modify-ability-1" xml:"modify-ability-1"`
	EffectModifyAbility2                         EffectModifyAbility2 `bns:"modify-ability-2" json:"modify-ability-2" xml:"modify-ability-2"`
	EffectModifyAbility3                         EffectModifyAbility3 `bns:"modify-ability-3" json:"modify-ability-3" xml:"modify-ability-3"`
	EffectModifyAbility4                         EffectModifyAbility4 `bns:"modify-ability-4" json:"modify-ability-4" xml:"modify-ability-4"`
	EffectModifyAbility5                         EffectModifyAbility5 `bns:"modify-ability-5" json:"modify-ability-5" xml:"modify-ability-5"`
	EffectModifyAbility6                         EffectModifyAbility6 `bns:"modify-ability-6" json:"modify-ability-6" xml:"modify-ability-6"`
	EffectModifyAbility7                         EffectModifyAbility7 `bns:"modify-ability-7" json:"modify-ability-7" xml:"modify-ability-7"`
	EffectModifyAbility8                         EffectModifyAbility8 `bns:"modify-ability-8" json:"modify-ability-8" xml:"modify-ability-8"`
	EffectModifyAbility9                         EffectModifyAbility9 `bns:"modify-ability-9" json:"modify-ability-9" xml:"modify-ability-9"`
	EffectModifyAbility10                        EffectModifyAbility10 `bns:"modify-ability-10" json:"modify-ability-10" xml:"modify-ability-10"`
	EffectModifyAbility11                        EffectModifyAbility11 `bns:"modify-ability-11" json:"modify-ability-11" xml:"modify-ability-11"`
	EffectModifyAbility12                        EffectModifyAbility12 `bns:"modify-ability-12" json:"modify-ability-12" xml:"modify-ability-12"`
	EffectModifyAbility13                        EffectModifyAbility13 `bns:"modify-ability-13" json:"modify-ability-13" xml:"modify-ability-13"`
	EffectModifyAbility14                        EffectModifyAbility14 `bns:"modify-ability-14" json:"modify-ability-14" xml:"modify-ability-14"`
	EffectModifyAbility15                        EffectModifyAbility15 `bns:"modify-ability-15" json:"modify-ability-15" xml:"modify-ability-15"`
	EffectModifyAbility16                        EffectModifyAbility16 `bns:"modify-ability-16" json:"modify-ability-16" xml:"modify-ability-16"`
	EffectModifyAbility17                        EffectModifyAbility17 `bns:"modify-ability-17" json:"modify-ability-17" xml:"modify-ability-17"`
	EffectModifyAbility18                        EffectModifyAbility18 `bns:"modify-ability-18" json:"modify-ability-18" xml:"modify-ability-18"`
	EffectModifyAbility19                        EffectModifyAbility19 `bns:"modify-ability-19" json:"modify-ability-19" xml:"modify-ability-19"`
	EffectModifyAbility20                        EffectModifyAbility20 `bns:"modify-ability-20" json:"modify-ability-20" xml:"modify-ability-20"`
	EffectModifyAbility21                        EffectModifyAbility21 `bns:"modify-ability-21" json:"modify-ability-21" xml:"modify-ability-21"`
	EffectModifyAbility22                        EffectModifyAbility22 `bns:"modify-ability-22" json:"modify-ability-22" xml:"modify-ability-22"`
	EffectModifyAbility23                        EffectModifyAbility23 `bns:"modify-ability-23" json:"modify-ability-23" xml:"modify-ability-23"`
	EffectModifyAbility24                        EffectModifyAbility24 `bns:"modify-ability-24" json:"modify-ability-24" xml:"modify-ability-24"`
	EffectModifyAbility25                        EffectModifyAbility25 `bns:"modify-ability-25" json:"modify-ability-25" xml:"modify-ability-25"`
	EffectModifyAbility26                        EffectModifyAbility26 `bns:"modify-ability-26" json:"modify-ability-26" xml:"modify-ability-26"`
	EffectModifyAbility27                        EffectModifyAbility27 `bns:"modify-ability-27" json:"modify-ability-27" xml:"modify-ability-27"`
	EffectModifyAbility28                        EffectModifyAbility28 `bns:"modify-ability-28" json:"modify-ability-28" xml:"modify-ability-28"`
	EffectModifyAbility29                        EffectModifyAbility29 `bns:"modify-ability-29" json:"modify-ability-29" xml:"modify-ability-29"`
	EffectModifyAbility30                        EffectModifyAbility30 `bns:"modify-ability-30" json:"modify-ability-30" xml:"modify-ability-30"`
	EffectModifyAbility31                        EffectModifyAbility31 `bns:"modify-ability-31" json:"modify-ability-31" xml:"modify-ability-31"`
	EffectModifyAbility32                        EffectModifyAbility32 `bns:"modify-ability-32" json:"modify-ability-32" xml:"modify-ability-32"`
	EffectModifyAbility33                        EffectModifyAbility33 `bns:"modify-ability-33" json:"modify-ability-33" xml:"modify-ability-33"`
	EffectModifyAbility34                        EffectModifyAbility34 `bns:"modify-ability-34" json:"modify-ability-34" xml:"modify-ability-34"`
	EffectModifyAbility35                        EffectModifyAbility35 `bns:"modify-ability-35" json:"modify-ability-35" xml:"modify-ability-35"`
	EffectModifyAbility36                        EffectModifyAbility36 `bns:"modify-ability-36" json:"modify-ability-36" xml:"modify-ability-36"`
	EffectModifyAbility37                        EffectModifyAbility37 `bns:"modify-ability-37" json:"modify-ability-37" xml:"modify-ability-37"`
	EffectModifyAbility38                        EffectModifyAbility38 `bns:"modify-ability-38" json:"modify-ability-38" xml:"modify-ability-38"`
	EffectModifyAbility39                        EffectModifyAbility39 `bns:"modify-ability-39" json:"modify-ability-39" xml:"modify-ability-39"`
	EffectModifyAbility40                        EffectModifyAbility40 `bns:"modify-ability-40" json:"modify-ability-40" xml:"modify-ability-40"`
	EffectModifyAbility41                        EffectModifyAbility41 `bns:"modify-ability-41" json:"modify-ability-41" xml:"modify-ability-41"`
	EffectModifyAbility42                        EffectModifyAbility42 `bns:"modify-ability-42" json:"modify-ability-42" xml:"modify-ability-42"`
	EffectModifyAbility43                        EffectModifyAbility43 `bns:"modify-ability-43" json:"modify-ability-43" xml:"modify-ability-43"`
	EffectModifyAbility44                        EffectModifyAbility44 `bns:"modify-ability-44" json:"modify-ability-44" xml:"modify-ability-44"`
	EffectModifyAbility45                        EffectModifyAbility45 `bns:"modify-ability-45" json:"modify-ability-45" xml:"modify-ability-45"`
	EffectModifyAbility46                        EffectModifyAbility46 `bns:"modify-ability-46" json:"modify-ability-46" xml:"modify-ability-46"`
	EffectModifyAbility47                        EffectModifyAbility47 `bns:"modify-ability-47" json:"modify-ability-47" xml:"modify-ability-47"`
	EffectModifyAbility48                        EffectModifyAbility48 `bns:"modify-ability-48" json:"modify-ability-48" xml:"modify-ability-48"`
	EffectModifyAbility49                        EffectModifyAbility49 `bns:"modify-ability-49" json:"modify-ability-49" xml:"modify-ability-49"`
	EffectModifyAbility50                        EffectModifyAbility50 `bns:"modify-ability-50" json:"modify-ability-50" xml:"modify-ability-50"`
	EffectModifyAbility51                        EffectModifyAbility51 `bns:"modify-ability-51" json:"modify-ability-51" xml:"modify-ability-51"`
	EffectModifyAbility52                        EffectModifyAbility52 `bns:"modify-ability-52" json:"modify-ability-52" xml:"modify-ability-52"`
	EffectModifyAbility53                        EffectModifyAbility53 `bns:"modify-ability-53" json:"modify-ability-53" xml:"modify-ability-53"`
	EffectModifyAbility54                        EffectModifyAbility54 `bns:"modify-ability-54" json:"modify-ability-54" xml:"modify-ability-54"`
	EffectModifyAbility55                        EffectModifyAbility55 `bns:"modify-ability-55" json:"modify-ability-55" xml:"modify-ability-55"`
	EffectModifyAbility56                        EffectModifyAbility56 `bns:"modify-ability-56" json:"modify-ability-56" xml:"modify-ability-56"`
	EffectModifyAbility57                        EffectModifyAbility57 `bns:"modify-ability-57" json:"modify-ability-57" xml:"modify-ability-57"`
	EffectModifyAbility58                        EffectModifyAbility58 `bns:"modify-ability-58" json:"modify-ability-58" xml:"modify-ability-58"`
	EffectModifyAbility59                        EffectModifyAbility59 `bns:"modify-ability-59" json:"modify-ability-59" xml:"modify-ability-59"`
	EffectModifyAbility60                        EffectModifyAbility60 `bns:"modify-ability-60" json:"modify-ability-60" xml:"modify-ability-60"`
	EffectModifyAbility61                        EffectModifyAbility61 `bns:"modify-ability-61" json:"modify-ability-61" xml:"modify-ability-61"`
	EffectModifyAbility62                        EffectModifyAbility62 `bns:"modify-ability-62" json:"modify-ability-62" xml:"modify-ability-62"`
	EffectModifyAbility63                        EffectModifyAbility63 `bns:"modify-ability-63" json:"modify-ability-63" xml:"modify-ability-63"`
	EffectModifyAbility64                        EffectModifyAbility64 `bns:"modify-ability-64" json:"modify-ability-64" xml:"modify-ability-64"`
	EffectModifyAbility65                        EffectModifyAbility65 `bns:"modify-ability-65" json:"modify-ability-65" xml:"modify-ability-65"`
	EffectModifyAbility66                        EffectModifyAbility66 `bns:"modify-ability-66" json:"modify-ability-66" xml:"modify-ability-66"`
	EffectModifyAbility67                        EffectModifyAbility67 `bns:"modify-ability-67" json:"modify-ability-67" xml:"modify-ability-67"`
	EffectModifyAbility68                        EffectModifyAbility68 `bns:"modify-ability-68" json:"modify-ability-68" xml:"modify-ability-68"`
	EffectModifyAbility69                        EffectModifyAbility69 `bns:"modify-ability-69" json:"modify-ability-69" xml:"modify-ability-69"`
	EffectModifyAbility70                        EffectModifyAbility70 `bns:"modify-ability-70" json:"modify-ability-70" xml:"modify-ability-70"`
	EffectModifyAbility71                        EffectModifyAbility71 `bns:"modify-ability-71" json:"modify-ability-71" xml:"modify-ability-71"`
	EffectModifyAbility72                        EffectModifyAbility72 `bns:"modify-ability-72" json:"modify-ability-72" xml:"modify-ability-72"`
	EffectModifyAbility73                        EffectModifyAbility73 `bns:"modify-ability-73" json:"modify-ability-73" xml:"modify-ability-73"`
	EffectModifyAbility74                        EffectModifyAbility74 `bns:"modify-ability-74" json:"modify-ability-74" xml:"modify-ability-74"`
	EffectModifyAbility75                        EffectModifyAbility75 `bns:"modify-ability-75" json:"modify-ability-75" xml:"modify-ability-75"`
	EffectModifyAbility76                        EffectModifyAbility76 `bns:"modify-ability-76" json:"modify-ability-76" xml:"modify-ability-76"`
	EffectModifyAbility77                        EffectModifyAbility77 `bns:"modify-ability-77" json:"modify-ability-77" xml:"modify-ability-77"`
	EffectModifyAbility78                        EffectModifyAbility78 `bns:"modify-ability-78" json:"modify-ability-78" xml:"modify-ability-78"`
	EffectModifyAbility79                        EffectModifyAbility79 `bns:"modify-ability-79" json:"modify-ability-79" xml:"modify-ability-79"`
	EffectModifyAbility80                        EffectModifyAbility80 `bns:"modify-ability-80" json:"modify-ability-80" xml:"modify-ability-80"`
	EffectModifyAbility81                        EffectModifyAbility81 `bns:"modify-ability-81" json:"modify-ability-81" xml:"modify-ability-81"`
	EffectModifyAbility82                        EffectModifyAbility82 `bns:"modify-ability-82" json:"modify-ability-82" xml:"modify-ability-82"`
	EffectModifyAbility83                        EffectModifyAbility83 `bns:"modify-ability-83" json:"modify-ability-83" xml:"modify-ability-83"`
	EffectModifyAbility84                        EffectModifyAbility84 `bns:"modify-ability-84" json:"modify-ability-84" xml:"modify-ability-84"`
	EffectModifyAbility85                        EffectModifyAbility85 `bns:"modify-ability-85" json:"modify-ability-85" xml:"modify-ability-85"`
	EffectModifyAbility86                        EffectModifyAbility86 `bns:"modify-ability-86" json:"modify-ability-86" xml:"modify-ability-86"`
	EffectModifyAbility87                        EffectModifyAbility87 `bns:"modify-ability-87" json:"modify-ability-87" xml:"modify-ability-87"`
	EffectModifyAbility88                        EffectModifyAbility88 `bns:"modify-ability-88" json:"modify-ability-88" xml:"modify-ability-88"`
	EffectModifyAbility89                        EffectModifyAbility89 `bns:"modify-ability-89" json:"modify-ability-89" xml:"modify-ability-89"`
	EffectModifyAbility90                        EffectModifyAbility90 `bns:"modify-ability-90" json:"modify-ability-90" xml:"modify-ability-90"`
	EffectModifyAbility91                        EffectModifyAbility91 `bns:"modify-ability-91" json:"modify-ability-91" xml:"modify-ability-91"`
	EffectModifyAbility92                        EffectModifyAbility92 `bns:"modify-ability-92" json:"modify-ability-92" xml:"modify-ability-92"`
	EffectModifyAbility93                        EffectModifyAbility93 `bns:"modify-ability-93" json:"modify-ability-93" xml:"modify-ability-93"`
	EffectModifyAbility94                        EffectModifyAbility94 `bns:"modify-ability-94" json:"modify-ability-94" xml:"modify-ability-94"`
	EffectModifyAbility95                        EffectModifyAbility95 `bns:"modify-ability-95" json:"modify-ability-95" xml:"modify-ability-95"`
	EffectModifyAbility96                        EffectModifyAbility96 `bns:"modify-ability-96" json:"modify-ability-96" xml:"modify-ability-96"`
	EffectModifyAbility97                        EffectModifyAbility97 `bns:"modify-ability-97" json:"modify-ability-97" xml:"modify-ability-97"`
	EffectModifyAbility98                        EffectModifyAbility98 `bns:"modify-ability-98" json:"modify-ability-98" xml:"modify-ability-98"`
	EffectModifyAbility99                        EffectModifyAbility99 `bns:"modify-ability-99" json:"modify-ability-99" xml:"modify-ability-99"`
	EffectModifyAbility100                       EffectModifyAbility100 `bns:"modify-ability-100" json:"modify-ability-100" xml:"modify-ability-100"`
	EffectModifyAbility101                       EffectModifyAbility101 `bns:"modify-ability-101" json:"modify-ability-101" xml:"modify-ability-101"`
	EffectModifyAbility102                       EffectModifyAbility102 `bns:"modify-ability-102" json:"modify-ability-102" xml:"modify-ability-102"`
	EffectModifyAbility103                       EffectModifyAbility103 `bns:"modify-ability-103" json:"modify-ability-103" xml:"modify-ability-103"`
	EffectModifyAbility104                       EffectModifyAbility104 `bns:"modify-ability-104" json:"modify-ability-104" xml:"modify-ability-104"`
	EffectModifyAbility105                       EffectModifyAbility105 `bns:"modify-ability-105" json:"modify-ability-105" xml:"modify-ability-105"`
	EffectModifyAbility106                       EffectModifyAbility106 `bns:"modify-ability-106" json:"modify-ability-106" xml:"modify-ability-106"`
	EffectModifyAbility107                       EffectModifyAbility107 `bns:"modify-ability-107" json:"modify-ability-107" xml:"modify-ability-107"`
	EffectModifyAbility108                       EffectModifyAbility108 `bns:"modify-ability-108" json:"modify-ability-108" xml:"modify-ability-108"`
	EffectModifyAbility109                       EffectModifyAbility109 `bns:"modify-ability-109" json:"modify-ability-109" xml:"modify-ability-109"`
	EffectModifyAbility110                       EffectModifyAbility110 `bns:"modify-ability-110" json:"modify-ability-110" xml:"modify-ability-110"`
	EffectModifyAbility111                       EffectModifyAbility111 `bns:"modify-ability-111" json:"modify-ability-111" xml:"modify-ability-111"`
	EffectModifyAbility112                       EffectModifyAbility112 `bns:"modify-ability-112" json:"modify-ability-112" xml:"modify-ability-112"`
	EffectModifyAbility113                       EffectModifyAbility113 `bns:"modify-ability-113" json:"modify-ability-113" xml:"modify-ability-113"`
	EffectModifyAbility114                       EffectModifyAbility114 `bns:"modify-ability-114" json:"modify-ability-114" xml:"modify-ability-114"`
	EffectModifyAbility115                       EffectModifyAbility115 `bns:"modify-ability-115" json:"modify-ability-115" xml:"modify-ability-115"`
	EffectModifyAbility116                       EffectModifyAbility116 `bns:"modify-ability-116" json:"modify-ability-116" xml:"modify-ability-116"`
	EffectModifyAbility117                       EffectModifyAbility117 `bns:"modify-ability-117" json:"modify-ability-117" xml:"modify-ability-117"`
	EffectModifyAbility118                       EffectModifyAbility118 `bns:"modify-ability-118" json:"modify-ability-118" xml:"modify-ability-118"`
	EffectModifyAbility119                       EffectModifyAbility119 `bns:"modify-ability-119" json:"modify-ability-119" xml:"modify-ability-119"`
	EffectModifyAbility120                       EffectModifyAbility120 `bns:"modify-ability-120" json:"modify-ability-120" xml:"modify-ability-120"`
	EffectModifyAbility121                       EffectModifyAbility121 `bns:"modify-ability-121" json:"modify-ability-121" xml:"modify-ability-121"`
	EffectModifyAbility122                       EffectModifyAbility122 `bns:"modify-ability-122" json:"modify-ability-122" xml:"modify-ability-122"`
	EffectModifyAbility123                       EffectModifyAbility123 `bns:"modify-ability-123" json:"modify-ability-123" xml:"modify-ability-123"`
	EffectModifyAbility124                       EffectModifyAbility124 `bns:"modify-ability-124" json:"modify-ability-124" xml:"modify-ability-124"`
	EffectModifyAbility125                       EffectModifyAbility125 `bns:"modify-ability-125" json:"modify-ability-125" xml:"modify-ability-125"`
	EffectModifyAbility126                       EffectModifyAbility126 `bns:"modify-ability-126" json:"modify-ability-126" xml:"modify-ability-126"`
	EffectModifyAbility127                       EffectModifyAbility127 `bns:"modify-ability-127" json:"modify-ability-127" xml:"modify-ability-127"`
	EffectModifyAbility128                       EffectModifyAbility128 `bns:"modify-ability-128" json:"modify-ability-128" xml:"modify-ability-128"`
	EffectModifyAbility129                       EffectModifyAbility129 `bns:"modify-ability-129" json:"modify-ability-129" xml:"modify-ability-129"`
	EffectModifyAbility130                       EffectModifyAbility130 `bns:"modify-ability-130" json:"modify-ability-130" xml:"modify-ability-130"`
	EffectModifyAbility131                       EffectModifyAbility131 `bns:"modify-ability-131" json:"modify-ability-131" xml:"modify-ability-131"`
	EffectModifyAbility132                       EffectModifyAbility132 `bns:"modify-ability-132" json:"modify-ability-132" xml:"modify-ability-132"`
	EffectModifyAbility133                       EffectModifyAbility133 `bns:"modify-ability-133" json:"modify-ability-133" xml:"modify-ability-133"`
	EffectModifyAbility134                       EffectModifyAbility134 `bns:"modify-ability-134" json:"modify-ability-134" xml:"modify-ability-134"`
	EffectModifyAbility135                       EffectModifyAbility135 `bns:"modify-ability-135" json:"modify-ability-135" xml:"modify-ability-135"`
	EffectModifyAbility136                       EffectModifyAbility136 `bns:"modify-ability-136" json:"modify-ability-136" xml:"modify-ability-136"`
	EffectModifyAbility137                       EffectModifyAbility137 `bns:"modify-ability-137" json:"modify-ability-137" xml:"modify-ability-137"`
	EffectModifyAbility138                       EffectModifyAbility138 `bns:"modify-ability-138" json:"modify-ability-138" xml:"modify-ability-138"`
	EffectModifyAbility139                       EffectModifyAbility139 `bns:"modify-ability-139" json:"modify-ability-139" xml:"modify-ability-139"`
	EffectModifyAbility140                       EffectModifyAbility140 `bns:"modify-ability-140" json:"modify-ability-140" xml:"modify-ability-140"`
	EffectModifyAbility141                       EffectModifyAbility141 `bns:"modify-ability-141" json:"modify-ability-141" xml:"modify-ability-141"`
	EffectModifyAbility142                       EffectModifyAbility142 `bns:"modify-ability-142" json:"modify-ability-142" xml:"modify-ability-142"`
	EffectModifyAbility143                       EffectModifyAbility143 `bns:"modify-ability-143" json:"modify-ability-143" xml:"modify-ability-143"`
	EffectModifyAbility144                       EffectModifyAbility144 `bns:"modify-ability-144" json:"modify-ability-144" xml:"modify-ability-144"`
	EffectModifyAbility145                       EffectModifyAbility145 `bns:"modify-ability-145" json:"modify-ability-145" xml:"modify-ability-145"`
	EffectModifyAbility146                       EffectModifyAbility146 `bns:"modify-ability-146" json:"modify-ability-146" xml:"modify-ability-146"`
	EffectModifyAbility147                       EffectModifyAbility147 `bns:"modify-ability-147" json:"modify-ability-147" xml:"modify-ability-147"`
	EffectModifyAbility148                       EffectModifyAbility148 `bns:"modify-ability-148" json:"modify-ability-148" xml:"modify-ability-148"`
	EffectModifyAbility149                       EffectModifyAbility149 `bns:"modify-ability-149" json:"modify-ability-149" xml:"modify-ability-149"`
	EffectModifyAbility150                       EffectModifyAbility150 `bns:"modify-ability-150" json:"modify-ability-150" xml:"modify-ability-150"`
	EffectModifyAbility151                       EffectModifyAbility151 `bns:"modify-ability-151" json:"modify-ability-151" xml:"modify-ability-151"`
	EffectModifyAbility152                       EffectModifyAbility152 `bns:"modify-ability-152" json:"modify-ability-152" xml:"modify-ability-152"`
	EffectModifyAbility153                       EffectModifyAbility153 `bns:"modify-ability-153" json:"modify-ability-153" xml:"modify-ability-153"`
	EffectModifyAbility154                       EffectModifyAbility154 `bns:"modify-ability-154" json:"modify-ability-154" xml:"modify-ability-154"`
	EffectModifyAbility155                       EffectModifyAbility155 `bns:"modify-ability-155" json:"modify-ability-155" xml:"modify-ability-155"`
	EffectModifyAbility156                       EffectModifyAbility156 `bns:"modify-ability-156" json:"modify-ability-156" xml:"modify-ability-156"`
	EffectModifyAbility157                       EffectModifyAbility157 `bns:"modify-ability-157" json:"modify-ability-157" xml:"modify-ability-157"`
	EffectModifyAbility158                       EffectModifyAbility158 `bns:"modify-ability-158" json:"modify-ability-158" xml:"modify-ability-158"`
	EffectModifyAbility159                       EffectModifyAbility159 `bns:"modify-ability-159" json:"modify-ability-159" xml:"modify-ability-159"`
	EffectModifyAbility160                       EffectModifyAbility160 `bns:"modify-ability-160" json:"modify-ability-160" xml:"modify-ability-160"`
	EffectModifyAbility161                       EffectModifyAbility161 `bns:"modify-ability-161" json:"modify-ability-161" xml:"modify-ability-161"`
	EffectModifyAbility162                       EffectModifyAbility162 `bns:"modify-ability-162" json:"modify-ability-162" xml:"modify-ability-162"`
	EffectModifyAbility163                       EffectModifyAbility163 `bns:"modify-ability-163" json:"modify-ability-163" xml:"modify-ability-163"`
	EffectModifyAbility164                       EffectModifyAbility164 `bns:"modify-ability-164" json:"modify-ability-164" xml:"modify-ability-164"`
	EffectModifyAbility165                       EffectModifyAbility165 `bns:"modify-ability-165" json:"modify-ability-165" xml:"modify-ability-165"`
	EffectModifyAbility166                       EffectModifyAbility166 `bns:"modify-ability-166" json:"modify-ability-166" xml:"modify-ability-166"`
	EffectModifyAbility167                       EffectModifyAbility167 `bns:"modify-ability-167" json:"modify-ability-167" xml:"modify-ability-167"`
	EffectModifyAbility168                       EffectModifyAbility168 `bns:"modify-ability-168" json:"modify-ability-168" xml:"modify-ability-168"`
	EffectModifyAbility169                       EffectModifyAbility169 `bns:"modify-ability-169" json:"modify-ability-169" xml:"modify-ability-169"`
	EffectModifyAbility170                       EffectModifyAbility170 `bns:"modify-ability-170" json:"modify-ability-170" xml:"modify-ability-170"`
	EffectModifyAbility171                       EffectModifyAbility171 `bns:"modify-ability-171" json:"modify-ability-171" xml:"modify-ability-171"`
	EffectModifyAbility172                       EffectModifyAbility172 `bns:"modify-ability-172" json:"modify-ability-172" xml:"modify-ability-172"`
	EffectModifyAbility173                       EffectModifyAbility173 `bns:"modify-ability-173" json:"modify-ability-173" xml:"modify-ability-173"`
	EffectModifyAbility174                       EffectModifyAbility174 `bns:"modify-ability-174" json:"modify-ability-174" xml:"modify-ability-174"`
	EffectModifyAbility175                       EffectModifyAbility175 `bns:"modify-ability-175" json:"modify-ability-175" xml:"modify-ability-175"`
	EffectModifyAbility176                       EffectModifyAbility176 `bns:"modify-ability-176" json:"modify-ability-176" xml:"modify-ability-176"`
	EffectModifyAbility177                       EffectModifyAbility177 `bns:"modify-ability-177" json:"modify-ability-177" xml:"modify-ability-177"`
	EffectModifyAbility178                       EffectModifyAbility178 `bns:"modify-ability-178" json:"modify-ability-178" xml:"modify-ability-178"`
	EffectModifyAbility179                       EffectModifyAbility179 `bns:"modify-ability-179" json:"modify-ability-179" xml:"modify-ability-179"`
	EffectModifyAbility180                       EffectModifyAbility180 `bns:"modify-ability-180" json:"modify-ability-180" xml:"modify-ability-180"`
	EffectModifyAbility181                       EffectModifyAbility181 `bns:"modify-ability-181" json:"modify-ability-181" xml:"modify-ability-181"`
	EffectModifyAbility182                       EffectModifyAbility182 `bns:"modify-ability-182" json:"modify-ability-182" xml:"modify-ability-182"`
	EffectModifyAbility183                       EffectModifyAbility183 `bns:"modify-ability-183" json:"modify-ability-183" xml:"modify-ability-183"`
	EffectModifyAbility184                       EffectModifyAbility184 `bns:"modify-ability-184" json:"modify-ability-184" xml:"modify-ability-184"`
	EffectModifyAbility185                       EffectModifyAbility185 `bns:"modify-ability-185" json:"modify-ability-185" xml:"modify-ability-185"`
	EffectModifyAbility186                       EffectModifyAbility186 `bns:"modify-ability-186" json:"modify-ability-186" xml:"modify-ability-186"`
	EffectModifyAbility187                       EffectModifyAbility187 `bns:"modify-ability-187" json:"modify-ability-187" xml:"modify-ability-187"`
	EffectModifyAbility188                       EffectModifyAbility188 `bns:"modify-ability-188" json:"modify-ability-188" xml:"modify-ability-188"`
	EffectModifyAbility189                       EffectModifyAbility189 `bns:"modify-ability-189" json:"modify-ability-189" xml:"modify-ability-189"`
	EffectModifyAbility190                       EffectModifyAbility190 `bns:"modify-ability-190" json:"modify-ability-190" xml:"modify-ability-190"`
	EffectModifyAbility191                       EffectModifyAbility191 `bns:"modify-ability-191" json:"modify-ability-191" xml:"modify-ability-191"`
	EffectModifyAbility192                       EffectModifyAbility192 `bns:"modify-ability-192" json:"modify-ability-192" xml:"modify-ability-192"`
	EffectModifyAbility193                       EffectModifyAbility193 `bns:"modify-ability-193" json:"modify-ability-193" xml:"modify-ability-193"`
	EffectModifyAbility194                       EffectModifyAbility194 `bns:"modify-ability-194" json:"modify-ability-194" xml:"modify-ability-194"`
	EffectModifyAbility195                       EffectModifyAbility195 `bns:"modify-ability-195" json:"modify-ability-195" xml:"modify-ability-195"`
	EffectModifyAbility196                       EffectModifyAbility196 `bns:"modify-ability-196" json:"modify-ability-196" xml:"modify-ability-196"`
	EffectModifyAbility197                       EffectModifyAbility197 `bns:"modify-ability-197" json:"modify-ability-197" xml:"modify-ability-197"`
	EffectModifyAbility198                       EffectModifyAbility198 `bns:"modify-ability-198" json:"modify-ability-198" xml:"modify-ability-198"`
	EffectModifyAbility199                       EffectModifyAbility199 `bns:"modify-ability-199" json:"modify-ability-199" xml:"modify-ability-199"`
	EffectModifyAbility200                       EffectModifyAbility200 `bns:"modify-ability-200" json:"modify-ability-200" xml:"modify-ability-200"`
	EffectModifyAbility201                       EffectModifyAbility201 `bns:"modify-ability-201" json:"modify-ability-201" xml:"modify-ability-201"`
	EffectModifyAbility202                       EffectModifyAbility202 `bns:"modify-ability-202" json:"modify-ability-202" xml:"modify-ability-202"`
	EffectModifyAbility203                       EffectModifyAbility203 `bns:"modify-ability-203" json:"modify-ability-203" xml:"modify-ability-203"`
	EffectModifyAbility204                       EffectModifyAbility204 `bns:"modify-ability-204" json:"modify-ability-204" xml:"modify-ability-204"`
	EffectModifyAbility205                       EffectModifyAbility205 `bns:"modify-ability-205" json:"modify-ability-205" xml:"modify-ability-205"`
	EffectModifyAbility206                       EffectModifyAbility206 `bns:"modify-ability-206" json:"modify-ability-206" xml:"modify-ability-206"`
	EffectModifyAbility207                       EffectModifyAbility207 `bns:"modify-ability-207" json:"modify-ability-207" xml:"modify-ability-207"`
	EffectModifyAbility208                       EffectModifyAbility208 `bns:"modify-ability-208" json:"modify-ability-208" xml:"modify-ability-208"`
	EffectModifyAbility209                       EffectModifyAbility209 `bns:"modify-ability-209" json:"modify-ability-209" xml:"modify-ability-209"`
	EffectModifyAbility210                       EffectModifyAbility210 `bns:"modify-ability-210" json:"modify-ability-210" xml:"modify-ability-210"`
	EffectModifyAbility211                       EffectModifyAbility211 `bns:"modify-ability-211" json:"modify-ability-211" xml:"modify-ability-211"`
	EffectModifyAbility212                       EffectModifyAbility212 `bns:"modify-ability-212" json:"modify-ability-212" xml:"modify-ability-212"`
	EffectModifyAbility213                       EffectModifyAbility213 `bns:"modify-ability-213" json:"modify-ability-213" xml:"modify-ability-213"`
	EffectModifyAbility214                       EffectModifyAbility214 `bns:"modify-ability-214" json:"modify-ability-214" xml:"modify-ability-214"`
	EffectModifyAbility215                       EffectModifyAbility215 `bns:"modify-ability-215" json:"modify-ability-215" xml:"modify-ability-215"`
	EffectModifyAbility216                       EffectModifyAbility216 `bns:"modify-ability-216" json:"modify-ability-216" xml:"modify-ability-216"`
	EffectModifyAbility217                       EffectModifyAbility217 `bns:"modify-ability-217" json:"modify-ability-217" xml:"modify-ability-217"`
	EffectModifyAbility218                       EffectModifyAbility218 `bns:"modify-ability-218" json:"modify-ability-218" xml:"modify-ability-218"`
	EffectModifyAbility219                       EffectModifyAbility219 `bns:"modify-ability-219" json:"modify-ability-219" xml:"modify-ability-219"`
	EffectModifyAbility220                       EffectModifyAbility220 `bns:"modify-ability-220" json:"modify-ability-220" xml:"modify-ability-220"`
	EffectModifyAbility221                       EffectModifyAbility221 `bns:"modify-ability-221" json:"modify-ability-221" xml:"modify-ability-221"`
	EffectModifyAbility222                       EffectModifyAbility222 `bns:"modify-ability-222" json:"modify-ability-222" xml:"modify-ability-222"`
	EffectModifyAbility223                       EffectModifyAbility223 `bns:"modify-ability-223" json:"modify-ability-223" xml:"modify-ability-223"`
	EffectModifyAbility224                       EffectModifyAbility224 `bns:"modify-ability-224" json:"modify-ability-224" xml:"modify-ability-224"`
	EffectModifyAbility225                       EffectModifyAbility225 `bns:"modify-ability-225" json:"modify-ability-225" xml:"modify-ability-225"`
	EffectModifyAbility226                       EffectModifyAbility226 `bns:"modify-ability-226" json:"modify-ability-226" xml:"modify-ability-226"`
	EffectModifyAbility227                       EffectModifyAbility227 `bns:"modify-ability-227" json:"modify-ability-227" xml:"modify-ability-227"`
	EffectModifyAbility228                       EffectModifyAbility228 `bns:"modify-ability-228" json:"modify-ability-228" xml:"modify-ability-228"`
	EffectModifyAbility229                       EffectModifyAbility229 `bns:"modify-ability-229" json:"modify-ability-229" xml:"modify-ability-229"`
	EffectModifyAbility230                       EffectModifyAbility230 `bns:"modify-ability-230" json:"modify-ability-230" xml:"modify-ability-230"`
	EffectModifyAbility231                       EffectModifyAbility231 `bns:"modify-ability-231" json:"modify-ability-231" xml:"modify-ability-231"`
	EffectModifyAbility232                       EffectModifyAbility232 `bns:"modify-ability-232" json:"modify-ability-232" xml:"modify-ability-232"`
	EffectModifyAbility233                       EffectModifyAbility233 `bns:"modify-ability-233" json:"modify-ability-233" xml:"modify-ability-233"`
	EffectModifyAbility234                       EffectModifyAbility234 `bns:"modify-ability-234" json:"modify-ability-234" xml:"modify-ability-234"`
	EffectModifyAbility235                       EffectModifyAbility235 `bns:"modify-ability-235" json:"modify-ability-235" xml:"modify-ability-235"`
	EffectModifyAbility236                       EffectModifyAbility236 `bns:"modify-ability-236" json:"modify-ability-236" xml:"modify-ability-236"`
	EffectModifyAbility237                       EffectModifyAbility237 `bns:"modify-ability-237" json:"modify-ability-237" xml:"modify-ability-237"`
	EffectModifyAbility238                       EffectModifyAbility238 `bns:"modify-ability-238" json:"modify-ability-238" xml:"modify-ability-238"`
	EffectModifyAbility239                       EffectModifyAbility239 `bns:"modify-ability-239" json:"modify-ability-239" xml:"modify-ability-239"`
	EffectModifyAbility240                       EffectModifyAbility240 `bns:"modify-ability-240" json:"modify-ability-240" xml:"modify-ability-240"`
	EffectModifyAbility241                       EffectModifyAbility241 `bns:"modify-ability-241" json:"modify-ability-241" xml:"modify-ability-241"`
	EffectModifyAbility242                       EffectModifyAbility242 `bns:"modify-ability-242" json:"modify-ability-242" xml:"modify-ability-242"`
	EffectModifyAbility243                       EffectModifyAbility243 `bns:"modify-ability-243" json:"modify-ability-243" xml:"modify-ability-243"`
	EffectModifyAbility244                       EffectModifyAbility244 `bns:"modify-ability-244" json:"modify-ability-244" xml:"modify-ability-244"`
	EffectModifyAbility245                       EffectModifyAbility245 `bns:"modify-ability-245" json:"modify-ability-245" xml:"modify-ability-245"`
	EffectModifyAbility246                       EffectModifyAbility246 `bns:"modify-ability-246" json:"modify-ability-246" xml:"modify-ability-246"`
	EffectModifyAbility247                       EffectModifyAbility247 `bns:"modify-ability-247" json:"modify-ability-247" xml:"modify-ability-247"`
	EffectModifyAbility248                       EffectModifyAbility248 `bns:"modify-ability-248" json:"modify-ability-248" xml:"modify-ability-248"`
	EffectModifyAbility249                       EffectModifyAbility249 `bns:"modify-ability-249" json:"modify-ability-249" xml:"modify-ability-249"`
	EffectModifyAbility250                       EffectModifyAbility250 `bns:"modify-ability-250" json:"modify-ability-250" xml:"modify-ability-250"`
	EffectModifyAbility251                       EffectModifyAbility251 `bns:"modify-ability-251" json:"modify-ability-251" xml:"modify-ability-251"`
	EffectModifyAbility252                       EffectModifyAbility252 `bns:"modify-ability-252" json:"modify-ability-252" xml:"modify-ability-252"`
	EffectModifyAbility253                       EffectModifyAbility253 `bns:"modify-ability-253" json:"modify-ability-253" xml:"modify-ability-253"`
	EffectModifyAbility254                       EffectModifyAbility254 `bns:"modify-ability-254" json:"modify-ability-254" xml:"modify-ability-254"`
	EffectModifyAbility255                       EffectModifyAbility255 `bns:"modify-ability-255" json:"modify-ability-255" xml:"modify-ability-255"`
	EffectModifyAbility256                       EffectModifyAbility256 `bns:"modify-ability-256" json:"modify-ability-256" xml:"modify-ability-256"`
	EffectModifyAbility257                       EffectModifyAbility257 `bns:"modify-ability-257" json:"modify-ability-257" xml:"modify-ability-257"`
	EffectModifyAbility258                       EffectModifyAbility258 `bns:"modify-ability-258" json:"modify-ability-258" xml:"modify-ability-258"`
	EffectModifyAbility259                       EffectModifyAbility259 `bns:"modify-ability-259" json:"modify-ability-259" xml:"modify-ability-259"`
	EffectModifyAbility260                       EffectModifyAbility260 `bns:"modify-ability-260" json:"modify-ability-260" xml:"modify-ability-260"`
	EffectModifyAbility261                       EffectModifyAbility261 `bns:"modify-ability-261" json:"modify-ability-261" xml:"modify-ability-261"`
	EffectModifyAbility262                       EffectModifyAbility262 `bns:"modify-ability-262" json:"modify-ability-262" xml:"modify-ability-262"`
	EffectModifyAbility263                       EffectModifyAbility263 `bns:"modify-ability-263" json:"modify-ability-263" xml:"modify-ability-263"`
	EffectModifyAbility264                       EffectModifyAbility264 `bns:"modify-ability-264" json:"modify-ability-264" xml:"modify-ability-264"`
	EffectModifyAbility265                       EffectModifyAbility265 `bns:"modify-ability-265" json:"modify-ability-265" xml:"modify-ability-265"`
	EffectModifyAbility266                       EffectModifyAbility266 `bns:"modify-ability-266" json:"modify-ability-266" xml:"modify-ability-266"`
	EffectModifyAbility267                       EffectModifyAbility267 `bns:"modify-ability-267" json:"modify-ability-267" xml:"modify-ability-267"`
	EffectModifyAbility268                       EffectModifyAbility268 `bns:"modify-ability-268" json:"modify-ability-268" xml:"modify-ability-268"`
	EffectModifyAbility269                       EffectModifyAbility269 `bns:"modify-ability-269" json:"modify-ability-269" xml:"modify-ability-269"`
	EffectModifyAbility270                       EffectModifyAbility270 `bns:"modify-ability-270" json:"modify-ability-270" xml:"modify-ability-270"`
	EffectModifyAbility271                       EffectModifyAbility271 `bns:"modify-ability-271" json:"modify-ability-271" xml:"modify-ability-271"`
	EffectModifyAbility272                       EffectModifyAbility272 `bns:"modify-ability-272" json:"modify-ability-272" xml:"modify-ability-272"`
	EffectModifyAbility273                       EffectModifyAbility273 `bns:"modify-ability-273" json:"modify-ability-273" xml:"modify-ability-273"`
	EffectModifyAbility274                       EffectModifyAbility274 `bns:"modify-ability-274" json:"modify-ability-274" xml:"modify-ability-274"`
	EffectModifyAbility275                       EffectModifyAbility275 `bns:"modify-ability-275" json:"modify-ability-275" xml:"modify-ability-275"`
	EffectModifyAbility276                       EffectModifyAbility276 `bns:"modify-ability-276" json:"modify-ability-276" xml:"modify-ability-276"`
	EffectModifyAbility277                       EffectModifyAbility277 `bns:"modify-ability-277" json:"modify-ability-277" xml:"modify-ability-277"`
	EffectModifyAbility278                       EffectModifyAbility278 `bns:"modify-ability-278" json:"modify-ability-278" xml:"modify-ability-278"`
	EffectModifyAbility279                       EffectModifyAbility279 `bns:"modify-ability-279" json:"modify-ability-279" xml:"modify-ability-279"`
	EffectModifyAbility280                       EffectModifyAbility280 `bns:"modify-ability-280" json:"modify-ability-280" xml:"modify-ability-280"`
	EffectModifyAbility281                       EffectModifyAbility281 `bns:"modify-ability-281" json:"modify-ability-281" xml:"modify-ability-281"`
	EffectModifyAbility282                       EffectModifyAbility282 `bns:"modify-ability-282" json:"modify-ability-282" xml:"modify-ability-282"`
	EffectModifyAbility283                       EffectModifyAbility283 `bns:"modify-ability-283" json:"modify-ability-283" xml:"modify-ability-283"`
	EffectModifyAbility284                       EffectModifyAbility284 `bns:"modify-ability-284" json:"modify-ability-284" xml:"modify-ability-284"`
	EffectModifyAbility285                       EffectModifyAbility285 `bns:"modify-ability-285" json:"modify-ability-285" xml:"modify-ability-285"`
	EffectModifyAbility286                       EffectModifyAbility286 `bns:"modify-ability-286" json:"modify-ability-286" xml:"modify-ability-286"`
	EffectModifyAbility287                       EffectModifyAbility287 `bns:"modify-ability-287" json:"modify-ability-287" xml:"modify-ability-287"`
	EffectModifyAbility288                       EffectModifyAbility288 `bns:"modify-ability-288" json:"modify-ability-288" xml:"modify-ability-288"`
	EffectModifyAbility289                       EffectModifyAbility289 `bns:"modify-ability-289" json:"modify-ability-289" xml:"modify-ability-289"`
	EffectModifyAbility290                       EffectModifyAbility290 `bns:"modify-ability-290" json:"modify-ability-290" xml:"modify-ability-290"`
	EffectModifyAbility291                       EffectModifyAbility291 `bns:"modify-ability-291" json:"modify-ability-291" xml:"modify-ability-291"`
	EffectModifyAbility292                       EffectModifyAbility292 `bns:"modify-ability-292" json:"modify-ability-292" xml:"modify-ability-292"`
	EffectModifyAbility293                       EffectModifyAbility293 `bns:"modify-ability-293" json:"modify-ability-293" xml:"modify-ability-293"`
	EffectModifyAbility294                       EffectModifyAbility294 `bns:"modify-ability-294" json:"modify-ability-294" xml:"modify-ability-294"`
	EffectModifyAbility295                       EffectModifyAbility295 `bns:"modify-ability-295" json:"modify-ability-295" xml:"modify-ability-295"`
	EffectModifyAbility296                       EffectModifyAbility296 `bns:"modify-ability-296" json:"modify-ability-296" xml:"modify-ability-296"`
	EffectModifyAbility297                       EffectModifyAbility297 `bns:"modify-ability-297" json:"modify-ability-297" xml:"modify-ability-297"`
	EffectModifyAbility298                       EffectModifyAbility298 `bns:"modify-ability-298" json:"modify-ability-298" xml:"modify-ability-298"`
	EffectModifyAbility299                       EffectModifyAbility299 `bns:"modify-ability-299" json:"modify-ability-299" xml:"modify-ability-299"`
	EffectModifyAbility300                       EffectModifyAbility300 `bns:"modify-ability-300" json:"modify-ability-300" xml:"modify-ability-300"`
	EffectModifyAbility301                       EffectModifyAbility301 `bns:"modify-ability-301" json:"modify-ability-301" xml:"modify-ability-301"`
	EffectModifyAbility302                       EffectModifyAbility302 `bns:"modify-ability-302" json:"modify-ability-302" xml:"modify-ability-302"`
	EffectModifyAbility303                       EffectModifyAbility303 `bns:"modify-ability-303" json:"modify-ability-303" xml:"modify-ability-303"`
	EffectModifyAbility304                       EffectModifyAbility304 `bns:"modify-ability-304" json:"modify-ability-304" xml:"modify-ability-304"`
	EffectModifyAbility305                       EffectModifyAbility305 `bns:"modify-ability-305" json:"modify-ability-305" xml:"modify-ability-305"`
	EffectModifyAbility306                       EffectModifyAbility306 `bns:"modify-ability-306" json:"modify-ability-306" xml:"modify-ability-306"`
	EffectModifyAbility307                       EffectModifyAbility307 `bns:"modify-ability-307" json:"modify-ability-307" xml:"modify-ability-307"`
	EffectModifyAbility308                       EffectModifyAbility308 `bns:"modify-ability-308" json:"modify-ability-308" xml:"modify-ability-308"`
	EffectModifyAbility309                       EffectModifyAbility309 `bns:"modify-ability-309" json:"modify-ability-309" xml:"modify-ability-309"`
	EffectModifyAbility310                       EffectModifyAbility310 `bns:"modify-ability-310" json:"modify-ability-310" xml:"modify-ability-310"`
	EffectModifyAbility311                       EffectModifyAbility311 `bns:"modify-ability-311" json:"modify-ability-311" xml:"modify-ability-311"`
	EffectModifyAbility312                       EffectModifyAbility312 `bns:"modify-ability-312" json:"modify-ability-312" xml:"modify-ability-312"`
	EffectModifyAbility313                       EffectModifyAbility313 `bns:"modify-ability-313" json:"modify-ability-313" xml:"modify-ability-313"`
	EffectModifyAbility314                       EffectModifyAbility314 `bns:"modify-ability-314" json:"modify-ability-314" xml:"modify-ability-314"`
	EffectModifyAbility315                       EffectModifyAbility315 `bns:"modify-ability-315" json:"modify-ability-315" xml:"modify-ability-315"`
	EffectModifyAbility316                       EffectModifyAbility316 `bns:"modify-ability-316" json:"modify-ability-316" xml:"modify-ability-316"`
	EffectModifyAbility317                       EffectModifyAbility317 `bns:"modify-ability-317" json:"modify-ability-317" xml:"modify-ability-317"`
	EffectModifyAbility318                       EffectModifyAbility318 `bns:"modify-ability-318" json:"modify-ability-318" xml:"modify-ability-318"`
	EffectModifyAbility319                       EffectModifyAbility319 `bns:"modify-ability-319" json:"modify-ability-319" xml:"modify-ability-319"`
	EffectModifyAbility320                       EffectModifyAbility320 `bns:"modify-ability-320" json:"modify-ability-320" xml:"modify-ability-320"`
	EffectModifyAbility321                       EffectModifyAbility321 `bns:"modify-ability-321" json:"modify-ability-321" xml:"modify-ability-321"`
	EffectModifyAbility322                       EffectModifyAbility322 `bns:"modify-ability-322" json:"modify-ability-322" xml:"modify-ability-322"`
	EffectModifyAbility323                       EffectModifyAbility323 `bns:"modify-ability-323" json:"modify-ability-323" xml:"modify-ability-323"`
	EffectModifyAbility324                       EffectModifyAbility324 `bns:"modify-ability-324" json:"modify-ability-324" xml:"modify-ability-324"`
	EffectModifyAbility325                       EffectModifyAbility325 `bns:"modify-ability-325" json:"modify-ability-325" xml:"modify-ability-325"`
	EffectModifyAbility326                       EffectModifyAbility326 `bns:"modify-ability-326" json:"modify-ability-326" xml:"modify-ability-326"`
	EffectModifyAbility327                       EffectModifyAbility327 `bns:"modify-ability-327" json:"modify-ability-327" xml:"modify-ability-327"`
	EffectModifyAbility328                       EffectModifyAbility328 `bns:"modify-ability-328" json:"modify-ability-328" xml:"modify-ability-328"`
	EffectModifyAbility329                       EffectModifyAbility329 `bns:"modify-ability-329" json:"modify-ability-329" xml:"modify-ability-329"`
	EffectModifyAbility330                       EffectModifyAbility330 `bns:"modify-ability-330" json:"modify-ability-330" xml:"modify-ability-330"`
	EffectModifyAbility331                       EffectModifyAbility331 `bns:"modify-ability-331" json:"modify-ability-331" xml:"modify-ability-331"`
	EffectModifyAbility332                       EffectModifyAbility332 `bns:"modify-ability-332" json:"modify-ability-332" xml:"modify-ability-332"`
	EffectModifyAbility333                       EffectModifyAbility333 `bns:"modify-ability-333" json:"modify-ability-333" xml:"modify-ability-333"`
	EffectModifyAbility334                       EffectModifyAbility334 `bns:"modify-ability-334" json:"modify-ability-334" xml:"modify-ability-334"`
	EffectModifyAbility335                       EffectModifyAbility335 `bns:"modify-ability-335" json:"modify-ability-335" xml:"modify-ability-335"`
	EffectModifyAbility336                       EffectModifyAbility336 `bns:"modify-ability-336" json:"modify-ability-336" xml:"modify-ability-336"`
	EffectModifyAbility337                       EffectModifyAbility337 `bns:"modify-ability-337" json:"modify-ability-337" xml:"modify-ability-337"`
	EffectModifyAbility338                       EffectModifyAbility338 `bns:"modify-ability-338" json:"modify-ability-338" xml:"modify-ability-338"`
	EffectModifyAbility339                       EffectModifyAbility339 `bns:"modify-ability-339" json:"modify-ability-339" xml:"modify-ability-339"`
	EffectModifyAbility340                       EffectModifyAbility340 `bns:"modify-ability-340" json:"modify-ability-340" xml:"modify-ability-340"`
	EffectModifyAbility341                       EffectModifyAbility341 `bns:"modify-ability-341" json:"modify-ability-341" xml:"modify-ability-341"`
	EffectModifyAbility342                       EffectModifyAbility342 `bns:"modify-ability-342" json:"modify-ability-342" xml:"modify-ability-342"`
	EffectModifyAbility343                       EffectModifyAbility343 `bns:"modify-ability-343" json:"modify-ability-343" xml:"modify-ability-343"`
	EffectModifyAbility344                       EffectModifyAbility344 `bns:"modify-ability-344" json:"modify-ability-344" xml:"modify-ability-344"`
	EffectModifyAbility345                       EffectModifyAbility345 `bns:"modify-ability-345" json:"modify-ability-345" xml:"modify-ability-345"`
	EffectModifyAbility346                       EffectModifyAbility346 `bns:"modify-ability-346" json:"modify-ability-346" xml:"modify-ability-346"`
	EffectModifyAbility347                       EffectModifyAbility347 `bns:"modify-ability-347" json:"modify-ability-347" xml:"modify-ability-347"`
	EffectModifyAbility348                       EffectModifyAbility348 `bns:"modify-ability-348" json:"modify-ability-348" xml:"modify-ability-348"`
	EffectModifyAbility349                       EffectModifyAbility349 `bns:"modify-ability-349" json:"modify-ability-349" xml:"modify-ability-349"`
	EffectModifyAbility350                       EffectModifyAbility350 `bns:"modify-ability-350" json:"modify-ability-350" xml:"modify-ability-350"`
	EffectModifyAbility351                       EffectModifyAbility351 `bns:"modify-ability-351" json:"modify-ability-351" xml:"modify-ability-351"`
	EffectModifyAbility352                       EffectModifyAbility352 `bns:"modify-ability-352" json:"modify-ability-352" xml:"modify-ability-352"`
	EffectModifyAbility353                       EffectModifyAbility353 `bns:"modify-ability-353" json:"modify-ability-353" xml:"modify-ability-353"`
	EffectModifyAbility354                       EffectModifyAbility354 `bns:"modify-ability-354" json:"modify-ability-354" xml:"modify-ability-354"`
	EffectModifyAbility355                       EffectModifyAbility355 `bns:"modify-ability-355" json:"modify-ability-355" xml:"modify-ability-355"`
	EffectModifyAbility356                       EffectModifyAbility356 `bns:"modify-ability-356" json:"modify-ability-356" xml:"modify-ability-356"`
	EffectModifyAbility357                       EffectModifyAbility357 `bns:"modify-ability-357" json:"modify-ability-357" xml:"modify-ability-357"`
	EffectModifyAbility358                       EffectModifyAbility358 `bns:"modify-ability-358" json:"modify-ability-358" xml:"modify-ability-358"`
	EffectModifyAbility359                       EffectModifyAbility359 `bns:"modify-ability-359" json:"modify-ability-359" xml:"modify-ability-359"`
	EffectModifyAbility360                       EffectModifyAbility360 `bns:"modify-ability-360" json:"modify-ability-360" xml:"modify-ability-360"`
	EffectModifyAbility361                       EffectModifyAbility361 `bns:"modify-ability-361" json:"modify-ability-361" xml:"modify-ability-361"`
	EffectModifyAbility362                       EffectModifyAbility362 `bns:"modify-ability-362" json:"modify-ability-362" xml:"modify-ability-362"`
	EffectModifyAbility363                       EffectModifyAbility363 `bns:"modify-ability-363" json:"modify-ability-363" xml:"modify-ability-363"`
	EffectModifyAbility364                       EffectModifyAbility364 `bns:"modify-ability-364" json:"modify-ability-364" xml:"modify-ability-364"`
	EffectModifyAbility365                       EffectModifyAbility365 `bns:"modify-ability-365" json:"modify-ability-365" xml:"modify-ability-365"`
	EffectModifyAbility366                       EffectModifyAbility366 `bns:"modify-ability-366" json:"modify-ability-366" xml:"modify-ability-366"`
	EffectModifyAbility367                       EffectModifyAbility367 `bns:"modify-ability-367" json:"modify-ability-367" xml:"modify-ability-367"`
	EffectModifyAbility368                       EffectModifyAbility368 `bns:"modify-ability-368" json:"modify-ability-368" xml:"modify-ability-368"`
	EffectModifyAbility369                       EffectModifyAbility369 `bns:"modify-ability-369" json:"modify-ability-369" xml:"modify-ability-369"`
	EffectModifyAbility370                       EffectModifyAbility370 `bns:"modify-ability-370" json:"modify-ability-370" xml:"modify-ability-370"`
	EffectModifyAbility371                       EffectModifyAbility371 `bns:"modify-ability-371" json:"modify-ability-371" xml:"modify-ability-371"`
	EffectModifyAbility372                       EffectModifyAbility372 `bns:"modify-ability-372" json:"modify-ability-372" xml:"modify-ability-372"`
	EffectModifyAbility373                       EffectModifyAbility373 `bns:"modify-ability-373" json:"modify-ability-373" xml:"modify-ability-373"`
	EffectModifyAbility374                       EffectModifyAbility374 `bns:"modify-ability-374" json:"modify-ability-374" xml:"modify-ability-374"`
	EffectModifyAbility375                       EffectModifyAbility375 `bns:"modify-ability-375" json:"modify-ability-375" xml:"modify-ability-375"`
	EffectModifyAbility376                       EffectModifyAbility376 `bns:"modify-ability-376" json:"modify-ability-376" xml:"modify-ability-376"`
	EffectModifyAbility377                       EffectModifyAbility377 `bns:"modify-ability-377" json:"modify-ability-377" xml:"modify-ability-377"`
	EffectModifyAbility378                       EffectModifyAbility378 `bns:"modify-ability-378" json:"modify-ability-378" xml:"modify-ability-378"`
	EffectModifyAbility379                       EffectModifyAbility379 `bns:"modify-ability-379" json:"modify-ability-379" xml:"modify-ability-379"`
	EffectModifyAbility380                       EffectModifyAbility380 `bns:"modify-ability-380" json:"modify-ability-380" xml:"modify-ability-380"`
	EffectModifyAbility381                       EffectModifyAbility381 `bns:"modify-ability-381" json:"modify-ability-381" xml:"modify-ability-381"`
	EffectModifyAbility382                       EffectModifyAbility382 `bns:"modify-ability-382" json:"modify-ability-382" xml:"modify-ability-382"`
	EffectModifyAbility383                       EffectModifyAbility383 `bns:"modify-ability-383" json:"modify-ability-383" xml:"modify-ability-383"`
	EffectModifyAbility384                       EffectModifyAbility384 `bns:"modify-ability-384" json:"modify-ability-384" xml:"modify-ability-384"`
	EffectModifyAbility385                       EffectModifyAbility385 `bns:"modify-ability-385" json:"modify-ability-385" xml:"modify-ability-385"`
	EffectModifyAbility386                       EffectModifyAbility386 `bns:"modify-ability-386" json:"modify-ability-386" xml:"modify-ability-386"`
	EffectModifyAbility387                       EffectModifyAbility387 `bns:"modify-ability-387" json:"modify-ability-387" xml:"modify-ability-387"`
	EffectModifyAbility388                       EffectModifyAbility388 `bns:"modify-ability-388" json:"modify-ability-388" xml:"modify-ability-388"`
	EffectModifyAbility389                       EffectModifyAbility389 `bns:"modify-ability-389" json:"modify-ability-389" xml:"modify-ability-389"`
	EffectModifyAbility390                       EffectModifyAbility390 `bns:"modify-ability-390" json:"modify-ability-390" xml:"modify-ability-390"`
	EffectModifyAbility391                       EffectModifyAbility391 `bns:"modify-ability-391" json:"modify-ability-391" xml:"modify-ability-391"`
	EffectModifyAbility392                       EffectModifyAbility392 `bns:"modify-ability-392" json:"modify-ability-392" xml:"modify-ability-392"`
	EffectModifyAbility393                       EffectModifyAbility393 `bns:"modify-ability-393" json:"modify-ability-393" xml:"modify-ability-393"`
	EffectModifyAbility394                       EffectModifyAbility394 `bns:"modify-ability-394" json:"modify-ability-394" xml:"modify-ability-394"`
	EffectModifyAbility395                       EffectModifyAbility395 `bns:"modify-ability-395" json:"modify-ability-395" xml:"modify-ability-395"`
	EffectModifyAbility396                       EffectModifyAbility396 `bns:"modify-ability-396" json:"modify-ability-396" xml:"modify-ability-396"`
	EffectModifyAbility397                       EffectModifyAbility397 `bns:"modify-ability-397" json:"modify-ability-397" xml:"modify-ability-397"`
	EffectModifyAbility398                       EffectModifyAbility398 `bns:"modify-ability-398" json:"modify-ability-398" xml:"modify-ability-398"`
	EffectModifyAbility399                       EffectModifyAbility399 `bns:"modify-ability-399" json:"modify-ability-399" xml:"modify-ability-399"`
	EffectModifyAbility400                       EffectModifyAbility400 `bns:"modify-ability-400" json:"modify-ability-400" xml:"modify-ability-400"`
	EffectModifyAbility401                       EffectModifyAbility401 `bns:"modify-ability-401" json:"modify-ability-401" xml:"modify-ability-401"`
	EffectModifyAbility402                       EffectModifyAbility402 `bns:"modify-ability-402" json:"modify-ability-402" xml:"modify-ability-402"`
	EffectModifyAbility403                       EffectModifyAbility403 `bns:"modify-ability-403" json:"modify-ability-403" xml:"modify-ability-403"`
	EffectModifyAbility404                       EffectModifyAbility404 `bns:"modify-ability-404" json:"modify-ability-404" xml:"modify-ability-404"`
	EffectModifyAbility405                       EffectModifyAbility405 `bns:"modify-ability-405" json:"modify-ability-405" xml:"modify-ability-405"`
	EffectModifyAbility406                       EffectModifyAbility406 `bns:"modify-ability-406" json:"modify-ability-406" xml:"modify-ability-406"`
	EffectModifyAbility407                       EffectModifyAbility407 `bns:"modify-ability-407" json:"modify-ability-407" xml:"modify-ability-407"`
	EffectModifyAbility408                       EffectModifyAbility408 `bns:"modify-ability-408" json:"modify-ability-408" xml:"modify-ability-408"`
	EffectModifyAbility409                       EffectModifyAbility409 `bns:"modify-ability-409" json:"modify-ability-409" xml:"modify-ability-409"`
	EffectModifyAbility410                       EffectModifyAbility410 `bns:"modify-ability-410" json:"modify-ability-410" xml:"modify-ability-410"`
	EffectModifyAbility411                       EffectModifyAbility411 `bns:"modify-ability-411" json:"modify-ability-411" xml:"modify-ability-411"`
	EffectModifyAbility412                       EffectModifyAbility412 `bns:"modify-ability-412" json:"modify-ability-412" xml:"modify-ability-412"`
	EffectModifyAbility413                       EffectModifyAbility413 `bns:"modify-ability-413" json:"modify-ability-413" xml:"modify-ability-413"`
	EffectModifyAbility414                       EffectModifyAbility414 `bns:"modify-ability-414" json:"modify-ability-414" xml:"modify-ability-414"`
	EffectModifyAbility415                       EffectModifyAbility415 `bns:"modify-ability-415" json:"modify-ability-415" xml:"modify-ability-415"`
	EffectModifyAbility416                       EffectModifyAbility416 `bns:"modify-ability-416" json:"modify-ability-416" xml:"modify-ability-416"`
	EffectModifyAbility417                       EffectModifyAbility417 `bns:"modify-ability-417" json:"modify-ability-417" xml:"modify-ability-417"`
	EffectModifyAbility418                       EffectModifyAbility418 `bns:"modify-ability-418" json:"modify-ability-418" xml:"modify-ability-418"`
	EffectModifyAbility419                       EffectModifyAbility419 `bns:"modify-ability-419" json:"modify-ability-419" xml:"modify-ability-419"`
	EffectModifyAbility420                       EffectModifyAbility420 `bns:"modify-ability-420" json:"modify-ability-420" xml:"modify-ability-420"`
	EffectModifyAbility421                       EffectModifyAbility421 `bns:"modify-ability-421" json:"modify-ability-421" xml:"modify-ability-421"`
	EffectModifyAbility422                       EffectModifyAbility422 `bns:"modify-ability-422" json:"modify-ability-422" xml:"modify-ability-422"`
	EffectModifyAbility423                       EffectModifyAbility423 `bns:"modify-ability-423" json:"modify-ability-423" xml:"modify-ability-423"`
	EffectModifyAbility424                       EffectModifyAbility424 `bns:"modify-ability-424" json:"modify-ability-424" xml:"modify-ability-424"`
	EffectModifyAbility425                       EffectModifyAbility425 `bns:"modify-ability-425" json:"modify-ability-425" xml:"modify-ability-425"`
	EffectModifyAbility426                       EffectModifyAbility426 `bns:"modify-ability-426" json:"modify-ability-426" xml:"modify-ability-426"`
	EffectModifyAbility427                       EffectModifyAbility427 `bns:"modify-ability-427" json:"modify-ability-427" xml:"modify-ability-427"`
	EffectModifyAbility428                       EffectModifyAbility428 `bns:"modify-ability-428" json:"modify-ability-428" xml:"modify-ability-428"`
	EffectModifyAbility429                       EffectModifyAbility429 `bns:"modify-ability-429" json:"modify-ability-429" xml:"modify-ability-429"`
	EffectModifyAbility430                       EffectModifyAbility430 `bns:"modify-ability-430" json:"modify-ability-430" xml:"modify-ability-430"`
	EffectModifyAbility431                       EffectModifyAbility431 `bns:"modify-ability-431" json:"modify-ability-431" xml:"modify-ability-431"`
	EffectModifyAbility432                       EffectModifyAbility432 `bns:"modify-ability-432" json:"modify-ability-432" xml:"modify-ability-432"`
	EffectModifyAbility433                       EffectModifyAbility433 `bns:"modify-ability-433" json:"modify-ability-433" xml:"modify-ability-433"`
	EffectModifyAbility434                       EffectModifyAbility434 `bns:"modify-ability-434" json:"modify-ability-434" xml:"modify-ability-434"`
	EffectModifyAbility435                       EffectModifyAbility435 `bns:"modify-ability-435" json:"modify-ability-435" xml:"modify-ability-435"`
	EffectModifyAbility436                       EffectModifyAbility436 `bns:"modify-ability-436" json:"modify-ability-436" xml:"modify-ability-436"`
	EffectModifyAbility437                       EffectModifyAbility437 `bns:"modify-ability-437" json:"modify-ability-437" xml:"modify-ability-437"`
	EffectModifyAbility438                       EffectModifyAbility438 `bns:"modify-ability-438" json:"modify-ability-438" xml:"modify-ability-438"`
	EffectModifyAbility439                       EffectModifyAbility439 `bns:"modify-ability-439" json:"modify-ability-439" xml:"modify-ability-439"`
	EffectModifyAbility440                       EffectModifyAbility440 `bns:"modify-ability-440" json:"modify-ability-440" xml:"modify-ability-440"`
	EffectModifyAbility441                       EffectModifyAbility441 `bns:"modify-ability-441" json:"modify-ability-441" xml:"modify-ability-441"`
	EffectModifyAbility442                       EffectModifyAbility442 `bns:"modify-ability-442" json:"modify-ability-442" xml:"modify-ability-442"`
	EffectModifyAbility443                       EffectModifyAbility443 `bns:"modify-ability-443" json:"modify-ability-443" xml:"modify-ability-443"`
	EffectModifyAbility444                       EffectModifyAbility444 `bns:"modify-ability-444" json:"modify-ability-444" xml:"modify-ability-444"`
	EffectModifyAbility445                       EffectModifyAbility445 `bns:"modify-ability-445" json:"modify-ability-445" xml:"modify-ability-445"`
	EffectModifyAbility446                       EffectModifyAbility446 `bns:"modify-ability-446" json:"modify-ability-446" xml:"modify-ability-446"`
	EffectModifyAbility447                       EffectModifyAbility447 `bns:"modify-ability-447" json:"modify-ability-447" xml:"modify-ability-447"`
	EffectModifyAbility448                       EffectModifyAbility448 `bns:"modify-ability-448" json:"modify-ability-448" xml:"modify-ability-448"`
	EffectModifyAbility449                       EffectModifyAbility449 `bns:"modify-ability-449" json:"modify-ability-449" xml:"modify-ability-449"`
	EffectModifyAbility450                       EffectModifyAbility450 `bns:"modify-ability-450" json:"modify-ability-450" xml:"modify-ability-450"`
	EffectModifyAbility451                       EffectModifyAbility451 `bns:"modify-ability-451" json:"modify-ability-451" xml:"modify-ability-451"`
	EffectModifyAbility452                       EffectModifyAbility452 `bns:"modify-ability-452" json:"modify-ability-452" xml:"modify-ability-452"`
	EffectModifyAbility453                       EffectModifyAbility453 `bns:"modify-ability-453" json:"modify-ability-453" xml:"modify-ability-453"`
	EffectModifyAbility454                       EffectModifyAbility454 `bns:"modify-ability-454" json:"modify-ability-454" xml:"modify-ability-454"`
	EffectModifyAbility455                       EffectModifyAbility455 `bns:"modify-ability-455" json:"modify-ability-455" xml:"modify-ability-455"`
	EffectModifyAbility456                       EffectModifyAbility456 `bns:"modify-ability-456" json:"modify-ability-456" xml:"modify-ability-456"`
	EffectModifyAbility457                       EffectModifyAbility457 `bns:"modify-ability-457" json:"modify-ability-457" xml:"modify-ability-457"`
	EffectModifyAbility458                       EffectModifyAbility458 `bns:"modify-ability-458" json:"modify-ability-458" xml:"modify-ability-458"`
	EffectModifyAbility459                       EffectModifyAbility459 `bns:"modify-ability-459" json:"modify-ability-459" xml:"modify-ability-459"`
	EffectModifyAbility460                       EffectModifyAbility460 `bns:"modify-ability-460" json:"modify-ability-460" xml:"modify-ability-460"`
	EffectModifyAbility461                       EffectModifyAbility461 `bns:"modify-ability-461" json:"modify-ability-461" xml:"modify-ability-461"`
	EffectModifyAbility462                       EffectModifyAbility462 `bns:"modify-ability-462" json:"modify-ability-462" xml:"modify-ability-462"`
	EffectModifyAbility463                       EffectModifyAbility463 `bns:"modify-ability-463" json:"modify-ability-463" xml:"modify-ability-463"`
	EffectModifyAbility464                       EffectModifyAbility464 `bns:"modify-ability-464" json:"modify-ability-464" xml:"modify-ability-464"`
	EffectModifyAbility465                       EffectModifyAbility465 `bns:"modify-ability-465" json:"modify-ability-465" xml:"modify-ability-465"`
	EffectModifyAbility466                       EffectModifyAbility466 `bns:"modify-ability-466" json:"modify-ability-466" xml:"modify-ability-466"`
	EffectModifyAbility467                       EffectModifyAbility467 `bns:"modify-ability-467" json:"modify-ability-467" xml:"modify-ability-467"`
	EffectModifyAbility468                       EffectModifyAbility468 `bns:"modify-ability-468" json:"modify-ability-468" xml:"modify-ability-468"`
	EffectModifyAbility469                       EffectModifyAbility469 `bns:"modify-ability-469" json:"modify-ability-469" xml:"modify-ability-469"`
	EffectModifyAbility470                       EffectModifyAbility470 `bns:"modify-ability-470" json:"modify-ability-470" xml:"modify-ability-470"`
	EffectModifyAbility471                       EffectModifyAbility471 `bns:"modify-ability-471" json:"modify-ability-471" xml:"modify-ability-471"`
	EffectModifyAbility472                       EffectModifyAbility472 `bns:"modify-ability-472" json:"modify-ability-472" xml:"modify-ability-472"`
	EffectModifyAbility473                       EffectModifyAbility473 `bns:"modify-ability-473" json:"modify-ability-473" xml:"modify-ability-473"`
	EffectModifyAbility474                       EffectModifyAbility474 `bns:"modify-ability-474" json:"modify-ability-474" xml:"modify-ability-474"`
	EffectModifyAbility475                       EffectModifyAbility475 `bns:"modify-ability-475" json:"modify-ability-475" xml:"modify-ability-475"`
	EffectModifyAbility476                       EffectModifyAbility476 `bns:"modify-ability-476" json:"modify-ability-476" xml:"modify-ability-476"`
	EffectModifyAbility477                       EffectModifyAbility477 `bns:"modify-ability-477" json:"modify-ability-477" xml:"modify-ability-477"`
	EffectModifyAbility478                       EffectModifyAbility478 `bns:"modify-ability-478" json:"modify-ability-478" xml:"modify-ability-478"`
	EffectModifyAbility479                       EffectModifyAbility479 `bns:"modify-ability-479" json:"modify-ability-479" xml:"modify-ability-479"`
	EffectModifyAbility480                       EffectModifyAbility480 `bns:"modify-ability-480" json:"modify-ability-480" xml:"modify-ability-480"`
	EffectModifyAbility481                       EffectModifyAbility481 `bns:"modify-ability-481" json:"modify-ability-481" xml:"modify-ability-481"`
	EffectModifyAbility482                       EffectModifyAbility482 `bns:"modify-ability-482" json:"modify-ability-482" xml:"modify-ability-482"`
	EffectModifyAbility483                       EffectModifyAbility483 `bns:"modify-ability-483" json:"modify-ability-483" xml:"modify-ability-483"`
	EffectModifyAbility484                       EffectModifyAbility484 `bns:"modify-ability-484" json:"modify-ability-484" xml:"modify-ability-484"`
	EffectModifyAbility485                       EffectModifyAbility485 `bns:"modify-ability-485" json:"modify-ability-485" xml:"modify-ability-485"`
	EffectModifyAbility486                       EffectModifyAbility486 `bns:"modify-ability-486" json:"modify-ability-486" xml:"modify-ability-486"`
	EffectModifyAbility487                       EffectModifyAbility487 `bns:"modify-ability-487" json:"modify-ability-487" xml:"modify-ability-487"`
	EffectModifyAbility488                       EffectModifyAbility488 `bns:"modify-ability-488" json:"modify-ability-488" xml:"modify-ability-488"`
	EffectModifyAbility489                       EffectModifyAbility489 `bns:"modify-ability-489" json:"modify-ability-489" xml:"modify-ability-489"`
	EffectModifyAbility490                       EffectModifyAbility490 `bns:"modify-ability-490" json:"modify-ability-490" xml:"modify-ability-490"`
	EffectModifyAbility491                       EffectModifyAbility491 `bns:"modify-ability-491" json:"modify-ability-491" xml:"modify-ability-491"`
	EffectModifyAbility492                       EffectModifyAbility492 `bns:"modify-ability-492" json:"modify-ability-492" xml:"modify-ability-492"`
	EffectModifyAbility493                       EffectModifyAbility493 `bns:"modify-ability-493" json:"modify-ability-493" xml:"modify-ability-493"`
	EffectModifyAbility494                       EffectModifyAbility494 `bns:"modify-ability-494" json:"modify-ability-494" xml:"modify-ability-494"`
	EffectModifyAbility495                       EffectModifyAbility495 `bns:"modify-ability-495" json:"modify-ability-495" xml:"modify-ability-495"`
	EffectModifyAbility496                       EffectModifyAbility496 `bns:"modify-ability-496" json:"modify-ability-496" xml:"modify-ability-496"`
	EffectModifyAbility497                       EffectModifyAbility497 `bns:"modify-ability-497" json:"modify-ability-497" xml:"modify-ability-497"`
	EffectModifyAbility498                       EffectModifyAbility498 `bns:"modify-ability-498" json:"modify-ability-498" xml:"modify-ability-498"`
	EffectModifyAbility499                       EffectModifyAbility499 `bns:"modify-ability-499" json:"modify-ability-499" xml:"modify-ability-499"`
	EffectModifyAbility500                       EffectModifyAbility500 `bns:"modify-ability-500" json:"modify-ability-500" xml:"modify-ability-500"`
	EffectModifyAbility501                       EffectModifyAbility501 `bns:"modify-ability-501" json:"modify-ability-501" xml:"modify-ability-501"`
	EffectModifyAbility502                       EffectModifyAbility502 `bns:"modify-ability-502" json:"modify-ability-502" xml:"modify-ability-502"`
	EffectModifyAbility503                       EffectModifyAbility503 `bns:"modify-ability-503" json:"modify-ability-503" xml:"modify-ability-503"`
	EffectModifyAbility504                       EffectModifyAbility504 `bns:"modify-ability-504" json:"modify-ability-504" xml:"modify-ability-504"`
	EffectModifyAbility505                       EffectModifyAbility505 `bns:"modify-ability-505" json:"modify-ability-505" xml:"modify-ability-505"`
	EffectModifyAbility506                       EffectModifyAbility506 `bns:"modify-ability-506" json:"modify-ability-506" xml:"modify-ability-506"`
	EffectModifyAbility507                       EffectModifyAbility507 `bns:"modify-ability-507" json:"modify-ability-507" xml:"modify-ability-507"`
	EffectModifyAbility508                       EffectModifyAbility508 `bns:"modify-ability-508" json:"modify-ability-508" xml:"modify-ability-508"`
	EffectModifyAbility509                       EffectModifyAbility509 `bns:"modify-ability-509" json:"modify-ability-509" xml:"modify-ability-509"`
	EffectModifyAbility510                       EffectModifyAbility510 `bns:"modify-ability-510" json:"modify-ability-510" xml:"modify-ability-510"`
	EffectModifyAbility511                       EffectModifyAbility511 `bns:"modify-ability-511" json:"modify-ability-511" xml:"modify-ability-511"`
	EffectModifyAbility512                       EffectModifyAbility512 `bns:"modify-ability-512" json:"modify-ability-512" xml:"modify-ability-512"`
	EffectModifyAbility513                       EffectModifyAbility513 `bns:"modify-ability-513" json:"modify-ability-513" xml:"modify-ability-513"`
	EffectModifyAbility514                       EffectModifyAbility514 `bns:"modify-ability-514" json:"modify-ability-514" xml:"modify-ability-514"`
	EffectModifyAbility515                       EffectModifyAbility515 `bns:"modify-ability-515" json:"modify-ability-515" xml:"modify-ability-515"`
	EffectModifyAbility516                       EffectModifyAbility516 `bns:"modify-ability-516" json:"modify-ability-516" xml:"modify-ability-516"`
	EffectModifyAbility517                       EffectModifyAbility517 `bns:"modify-ability-517" json:"modify-ability-517" xml:"modify-ability-517"`
	EffectModifyAbility518                       EffectModifyAbility518 `bns:"modify-ability-518" json:"modify-ability-518" xml:"modify-ability-518"`
	EffectModifyAbility519                       EffectModifyAbility519 `bns:"modify-ability-519" json:"modify-ability-519" xml:"modify-ability-519"`
	EffectModifyAbility520                       EffectModifyAbility520 `bns:"modify-ability-520" json:"modify-ability-520" xml:"modify-ability-520"`
	EffectModifyAbility521                       EffectModifyAbility521 `bns:"modify-ability-521" json:"modify-ability-521" xml:"modify-ability-521"`
	EffectModifyAbility522                       EffectModifyAbility522 `bns:"modify-ability-522" json:"modify-ability-522" xml:"modify-ability-522"`
	EffectModifyAbility523                       EffectModifyAbility523 `bns:"modify-ability-523" json:"modify-ability-523" xml:"modify-ability-523"`
	EffectModifyAbility524                       EffectModifyAbility524 `bns:"modify-ability-524" json:"modify-ability-524" xml:"modify-ability-524"`
	EffectModifyAbility525                       EffectModifyAbility525 `bns:"modify-ability-525" json:"modify-ability-525" xml:"modify-ability-525"`
	EffectModifyAbility526                       EffectModifyAbility526 `bns:"modify-ability-526" json:"modify-ability-526" xml:"modify-ability-526"`
	EffectModifyAbility527                       EffectModifyAbility527 `bns:"modify-ability-527" json:"modify-ability-527" xml:"modify-ability-527"`
	EffectModifyAbility528                       EffectModifyAbility528 `bns:"modify-ability-528" json:"modify-ability-528" xml:"modify-ability-528"`
	EffectModifyAbility529                       EffectModifyAbility529 `bns:"modify-ability-529" json:"modify-ability-529" xml:"modify-ability-529"`
	EffectModifyAbility530                       EffectModifyAbility530 `bns:"modify-ability-530" json:"modify-ability-530" xml:"modify-ability-530"`
	EffectModifyAbility531                       EffectModifyAbility531 `bns:"modify-ability-531" json:"modify-ability-531" xml:"modify-ability-531"`
	EffectModifyAbility532                       EffectModifyAbility532 `bns:"modify-ability-532" json:"modify-ability-532" xml:"modify-ability-532"`
	EffectModifyAbility533                       EffectModifyAbility533 `bns:"modify-ability-533" json:"modify-ability-533" xml:"modify-ability-533"`
	EffectModifyAbility534                       EffectModifyAbility534 `bns:"modify-ability-534" json:"modify-ability-534" xml:"modify-ability-534"`
	EffectModifyAbility535                       EffectModifyAbility535 `bns:"modify-ability-535" json:"modify-ability-535" xml:"modify-ability-535"`
	EffectModifyAbility536                       EffectModifyAbility536 `bns:"modify-ability-536" json:"modify-ability-536" xml:"modify-ability-536"`
	EffectModifyAbility537                       EffectModifyAbility537 `bns:"modify-ability-537" json:"modify-ability-537" xml:"modify-ability-537"`
	EffectModifyAbility538                       EffectModifyAbility538 `bns:"modify-ability-538" json:"modify-ability-538" xml:"modify-ability-538"`
	EffectModifyAbility539                       EffectModifyAbility539 `bns:"modify-ability-539" json:"modify-ability-539" xml:"modify-ability-539"`
	EffectModifyAbility540                       EffectModifyAbility540 `bns:"modify-ability-540" json:"modify-ability-540" xml:"modify-ability-540"`
	EffectModifyAbility541                       EffectModifyAbility541 `bns:"modify-ability-541" json:"modify-ability-541" xml:"modify-ability-541"`
	EffectModifyAbility542                       EffectModifyAbility542 `bns:"modify-ability-542" json:"modify-ability-542" xml:"modify-ability-542"`
	EffectModifyAbility543                       EffectModifyAbility543 `bns:"modify-ability-543" json:"modify-ability-543" xml:"modify-ability-543"`
	EffectModifyAbility544                       EffectModifyAbility544 `bns:"modify-ability-544" json:"modify-ability-544" xml:"modify-ability-544"`
	EffectModifyAbility545                       EffectModifyAbility545 `bns:"modify-ability-545" json:"modify-ability-545" xml:"modify-ability-545"`
	EffectModifyAbility546                       EffectModifyAbility546 `bns:"modify-ability-546" json:"modify-ability-546" xml:"modify-ability-546"`
	EffectModifyAbility547                       EffectModifyAbility547 `bns:"modify-ability-547" json:"modify-ability-547" xml:"modify-ability-547"`
	EffectModifyAbility548                       EffectModifyAbility548 `bns:"modify-ability-548" json:"modify-ability-548" xml:"modify-ability-548"`
	EffectModifyAbility549                       EffectModifyAbility549 `bns:"modify-ability-549" json:"modify-ability-549" xml:"modify-ability-549"`
	EffectModifyAbility550                       EffectModifyAbility550 `bns:"modify-ability-550" json:"modify-ability-550" xml:"modify-ability-550"`
	EffectModifyAbility551                       EffectModifyAbility551 `bns:"modify-ability-551" json:"modify-ability-551" xml:"modify-ability-551"`
	EffectModifyAbility552                       EffectModifyAbility552 `bns:"modify-ability-552" json:"modify-ability-552" xml:"modify-ability-552"`
	EffectModifyAbility553                       EffectModifyAbility553 `bns:"modify-ability-553" json:"modify-ability-553" xml:"modify-ability-553"`
	EffectModifyAbility554                       EffectModifyAbility554 `bns:"modify-ability-554" json:"modify-ability-554" xml:"modify-ability-554"`
	EffectModifyAbility555                       EffectModifyAbility555 `bns:"modify-ability-555" json:"modify-ability-555" xml:"modify-ability-555"`
	EffectModifyAbility556                       EffectModifyAbility556 `bns:"modify-ability-556" json:"modify-ability-556" xml:"modify-ability-556"`
	EffectModifyAbility557                       EffectModifyAbility557 `bns:"modify-ability-557" json:"modify-ability-557" xml:"modify-ability-557"`
	EffectModifyAbility558                       EffectModifyAbility558 `bns:"modify-ability-558" json:"modify-ability-558" xml:"modify-ability-558"`
	EffectModifyAbility559                       EffectModifyAbility559 `bns:"modify-ability-559" json:"modify-ability-559" xml:"modify-ability-559"`
	EffectModifyAbility560                       EffectModifyAbility560 `bns:"modify-ability-560" json:"modify-ability-560" xml:"modify-ability-560"`
	EffectModifyAbility561                       EffectModifyAbility561 `bns:"modify-ability-561" json:"modify-ability-561" xml:"modify-ability-561"`
	EffectModifyAbility562                       EffectModifyAbility562 `bns:"modify-ability-562" json:"modify-ability-562" xml:"modify-ability-562"`
	EffectModifyAbility563                       EffectModifyAbility563 `bns:"modify-ability-563" json:"modify-ability-563" xml:"modify-ability-563"`
	EffectModifyAbility564                       EffectModifyAbility564 `bns:"modify-ability-564" json:"modify-ability-564" xml:"modify-ability-564"`
	EffectModifyAbility565                       EffectModifyAbility565 `bns:"modify-ability-565" json:"modify-ability-565" xml:"modify-ability-565"`
	EffectModifyAbility566                       EffectModifyAbility566 `bns:"modify-ability-566" json:"modify-ability-566" xml:"modify-ability-566"`
	EffectModifyAbility567                       EffectModifyAbility567 `bns:"modify-ability-567" json:"modify-ability-567" xml:"modify-ability-567"`
	EffectModifyAbility568                       EffectModifyAbility568 `bns:"modify-ability-568" json:"modify-ability-568" xml:"modify-ability-568"`
	EffectModifyAbility569                       EffectModifyAbility569 `bns:"modify-ability-569" json:"modify-ability-569" xml:"modify-ability-569"`
	EffectModifyAbility570                       EffectModifyAbility570 `bns:"modify-ability-570" json:"modify-ability-570" xml:"modify-ability-570"`
	EffectModifyAbility571                       EffectModifyAbility571 `bns:"modify-ability-571" json:"modify-ability-571" xml:"modify-ability-571"`
	EffectModifyAbility572                       EffectModifyAbility572 `bns:"modify-ability-572" json:"modify-ability-572" xml:"modify-ability-572"`
	EffectModifyAbility573                       EffectModifyAbility573 `bns:"modify-ability-573" json:"modify-ability-573" xml:"modify-ability-573"`
	EffectModifyAbility574                       EffectModifyAbility574 `bns:"modify-ability-574" json:"modify-ability-574" xml:"modify-ability-574"`
	EffectModifyAbility575                       EffectModifyAbility575 `bns:"modify-ability-575" json:"modify-ability-575" xml:"modify-ability-575"`
	EffectModifyAbility576                       EffectModifyAbility576 `bns:"modify-ability-576" json:"modify-ability-576" xml:"modify-ability-576"`
	EffectModifyAbility577                       EffectModifyAbility577 `bns:"modify-ability-577" json:"modify-ability-577" xml:"modify-ability-577"`
	EffectModifyAbility578                       EffectModifyAbility578 `bns:"modify-ability-578" json:"modify-ability-578" xml:"modify-ability-578"`
	EffectModifyAbility579                       EffectModifyAbility579 `bns:"modify-ability-579" json:"modify-ability-579" xml:"modify-ability-579"`
	EffectModifyAbility580                       EffectModifyAbility580 `bns:"modify-ability-580" json:"modify-ability-580" xml:"modify-ability-580"`
	EffectModifyAbility581                       EffectModifyAbility581 `bns:"modify-ability-581" json:"modify-ability-581" xml:"modify-ability-581"`
	EffectModifyAbility582                       EffectModifyAbility582 `bns:"modify-ability-582" json:"modify-ability-582" xml:"modify-ability-582"`
	EffectModifyAbility583                       EffectModifyAbility583 `bns:"modify-ability-583" json:"modify-ability-583" xml:"modify-ability-583"`
	EffectModifyAbility584                       EffectModifyAbility584 `bns:"modify-ability-584" json:"modify-ability-584" xml:"modify-ability-584"`
	EffectModifyAbility585                       EffectModifyAbility585 `bns:"modify-ability-585" json:"modify-ability-585" xml:"modify-ability-585"`
	EffectModifyAbility586                       EffectModifyAbility586 `bns:"modify-ability-586" json:"modify-ability-586" xml:"modify-ability-586"`
	EffectModifyAbility587                       EffectModifyAbility587 `bns:"modify-ability-587" json:"modify-ability-587" xml:"modify-ability-587"`
	EffectModifyAbility588                       EffectModifyAbility588 `bns:"modify-ability-588" json:"modify-ability-588" xml:"modify-ability-588"`
	EffectModifyAbility589                       EffectModifyAbility589 `bns:"modify-ability-589" json:"modify-ability-589" xml:"modify-ability-589"`
	EffectModifyAbility590                       EffectModifyAbility590 `bns:"modify-ability-590" json:"modify-ability-590" xml:"modify-ability-590"`
	EffectModifyAbility591                       EffectModifyAbility591 `bns:"modify-ability-591" json:"modify-ability-591" xml:"modify-ability-591"`
	EffectModifyAbility592                       EffectModifyAbility592 `bns:"modify-ability-592" json:"modify-ability-592" xml:"modify-ability-592"`
	EffectModifyAbility593                       EffectModifyAbility593 `bns:"modify-ability-593" json:"modify-ability-593" xml:"modify-ability-593"`
	EffectModifyAbility594                       EffectModifyAbility594 `bns:"modify-ability-594" json:"modify-ability-594" xml:"modify-ability-594"`
	EffectModifyAbility595                       EffectModifyAbility595 `bns:"modify-ability-595" json:"modify-ability-595" xml:"modify-ability-595"`
	EffectModifyAbility596                       EffectModifyAbility596 `bns:"modify-ability-596" json:"modify-ability-596" xml:"modify-ability-596"`
	EffectModifyAbility597                       EffectModifyAbility597 `bns:"modify-ability-597" json:"modify-ability-597" xml:"modify-ability-597"`
	EffectModifyAbility598                       EffectModifyAbility598 `bns:"modify-ability-598" json:"modify-ability-598" xml:"modify-ability-598"`
	EffectModifyAbility599                       EffectModifyAbility599 `bns:"modify-ability-599" json:"modify-ability-599" xml:"modify-ability-599"`
	EffectModifyAbility600                       EffectModifyAbility600 `bns:"modify-ability-600" json:"modify-ability-600" xml:"modify-ability-600"`
	EffectModifyAbility601                       EffectModifyAbility601 `bns:"modify-ability-601" json:"modify-ability-601" xml:"modify-ability-601"`
	EffectModifyAbility602                       EffectModifyAbility602 `bns:"modify-ability-602" json:"modify-ability-602" xml:"modify-ability-602"`
	EffectModifyAbility603                       EffectModifyAbility603 `bns:"modify-ability-603" json:"modify-ability-603" xml:"modify-ability-603"`
	EffectModifyAbility604                       EffectModifyAbility604 `bns:"modify-ability-604" json:"modify-ability-604" xml:"modify-ability-604"`
	EffectModifyAbility605                       EffectModifyAbility605 `bns:"modify-ability-605" json:"modify-ability-605" xml:"modify-ability-605"`
	EffectModifyAbility606                       EffectModifyAbility606 `bns:"modify-ability-606" json:"modify-ability-606" xml:"modify-ability-606"`
	EffectModifyAbility607                       EffectModifyAbility607 `bns:"modify-ability-607" json:"modify-ability-607" xml:"modify-ability-607"`
	EffectModifyAbility608                       EffectModifyAbility608 `bns:"modify-ability-608" json:"modify-ability-608" xml:"modify-ability-608"`
	EffectModifyAbility609                       EffectModifyAbility609 `bns:"modify-ability-609" json:"modify-ability-609" xml:"modify-ability-609"`
	EffectModifyAbility610                       EffectModifyAbility610 `bns:"modify-ability-610" json:"modify-ability-610" xml:"modify-ability-610"`
	EffectModifyAbility611                       EffectModifyAbility611 `bns:"modify-ability-611" json:"modify-ability-611" xml:"modify-ability-611"`
	EffectModifyAbility612                       EffectModifyAbility612 `bns:"modify-ability-612" json:"modify-ability-612" xml:"modify-ability-612"`
	EffectModifyAbility613                       EffectModifyAbility613 `bns:"modify-ability-613" json:"modify-ability-613" xml:"modify-ability-613"`
	EffectModifyAbility614                       EffectModifyAbility614 `bns:"modify-ability-614" json:"modify-ability-614" xml:"modify-ability-614"`
	EffectModifyAbility615                       EffectModifyAbility615 `bns:"modify-ability-615" json:"modify-ability-615" xml:"modify-ability-615"`
	EffectModifyAbility616                       EffectModifyAbility616 `bns:"modify-ability-616" json:"modify-ability-616" xml:"modify-ability-616"`
	EffectModifyAbility617                       EffectModifyAbility617 `bns:"modify-ability-617" json:"modify-ability-617" xml:"modify-ability-617"`
	EffectModifyAbility618                       EffectModifyAbility618 `bns:"modify-ability-618" json:"modify-ability-618" xml:"modify-ability-618"`
	EffectModifyAbility619                       EffectModifyAbility619 `bns:"modify-ability-619" json:"modify-ability-619" xml:"modify-ability-619"`
	EffectModifyAbility620                       EffectModifyAbility620 `bns:"modify-ability-620" json:"modify-ability-620" xml:"modify-ability-620"`
	EffectModifyAbility621                       EffectModifyAbility621 `bns:"modify-ability-621" json:"modify-ability-621" xml:"modify-ability-621"`
	EffectModifyAbility622                       EffectModifyAbility622 `bns:"modify-ability-622" json:"modify-ability-622" xml:"modify-ability-622"`
	EffectModifyAbility623                       EffectModifyAbility623 `bns:"modify-ability-623" json:"modify-ability-623" xml:"modify-ability-623"`
	EffectModifyAbility624                       EffectModifyAbility624 `bns:"modify-ability-624" json:"modify-ability-624" xml:"modify-ability-624"`
	EffectModifyAbility625                       EffectModifyAbility625 `bns:"modify-ability-625" json:"modify-ability-625" xml:"modify-ability-625"`
	EffectModifyAbility626                       EffectModifyAbility626 `bns:"modify-ability-626" json:"modify-ability-626" xml:"modify-ability-626"`
	EffectModifyAbility627                       EffectModifyAbility627 `bns:"modify-ability-627" json:"modify-ability-627" xml:"modify-ability-627"`
	EffectModifyAbility628                       EffectModifyAbility628 `bns:"modify-ability-628" json:"modify-ability-628" xml:"modify-ability-628"`
	EffectModifyAbility629                       EffectModifyAbility629 `bns:"modify-ability-629" json:"modify-ability-629" xml:"modify-ability-629"`
	EffectModifyAbility630                       EffectModifyAbility630 `bns:"modify-ability-630" json:"modify-ability-630" xml:"modify-ability-630"`
	EffectModifyAbility631                       EffectModifyAbility631 `bns:"modify-ability-631" json:"modify-ability-631" xml:"modify-ability-631"`
	EffectModifyAbility632                       EffectModifyAbility632 `bns:"modify-ability-632" json:"modify-ability-632" xml:"modify-ability-632"`
	EffectModifyAbility633                       EffectModifyAbility633 `bns:"modify-ability-633" json:"modify-ability-633" xml:"modify-ability-633"`
	EffectModifyAbility634                       EffectModifyAbility634 `bns:"modify-ability-634" json:"modify-ability-634" xml:"modify-ability-634"`
	EffectModifyAbility635                       EffectModifyAbility635 `bns:"modify-ability-635" json:"modify-ability-635" xml:"modify-ability-635"`
	EffectModifyAbility636                       EffectModifyAbility636 `bns:"modify-ability-636" json:"modify-ability-636" xml:"modify-ability-636"`
	EffectModifyAbility637                       EffectModifyAbility637 `bns:"modify-ability-637" json:"modify-ability-637" xml:"modify-ability-637"`
	EffectModifyAbility638                       EffectModifyAbility638 `bns:"modify-ability-638" json:"modify-ability-638" xml:"modify-ability-638"`
	EffectModifyAbility639                       EffectModifyAbility639 `bns:"modify-ability-639" json:"modify-ability-639" xml:"modify-ability-639"`
	EffectModifyAbility640                       EffectModifyAbility640 `bns:"modify-ability-640" json:"modify-ability-640" xml:"modify-ability-640"`
	EffectModifyAbility641                       EffectModifyAbility641 `bns:"modify-ability-641" json:"modify-ability-641" xml:"modify-ability-641"`
	EffectModifyAbility642                       EffectModifyAbility642 `bns:"modify-ability-642" json:"modify-ability-642" xml:"modify-ability-642"`
	EffectModifyAbility643                       EffectModifyAbility643 `bns:"modify-ability-643" json:"modify-ability-643" xml:"modify-ability-643"`
	EffectModifyAbility644                       EffectModifyAbility644 `bns:"modify-ability-644" json:"modify-ability-644" xml:"modify-ability-644"`
	EffectModifyAbility645                       EffectModifyAbility645 `bns:"modify-ability-645" json:"modify-ability-645" xml:"modify-ability-645"`
	EffectModifyAbility646                       EffectModifyAbility646 `bns:"modify-ability-646" json:"modify-ability-646" xml:"modify-ability-646"`
	EffectModifyAbility647                       EffectModifyAbility647 `bns:"modify-ability-647" json:"modify-ability-647" xml:"modify-ability-647"`
	EffectModifyAbility648                       EffectModifyAbility648 `bns:"modify-ability-648" json:"modify-ability-648" xml:"modify-ability-648"`
	EffectModifyAbility649                       EffectModifyAbility649 `bns:"modify-ability-649" json:"modify-ability-649" xml:"modify-ability-649"`
	EffectModifyAbility650                       EffectModifyAbility650 `bns:"modify-ability-650" json:"modify-ability-650" xml:"modify-ability-650"`
	EffectGlyphConditionEvent1                   EffectGlyphConditionEvent1 `bns:"glyph-condition-event-1" json:"glyph-condition-event-1" xml:"glyph-condition-event-1"`
	EffectGlyphConditionEvent2                   EffectGlyphConditionEvent2 `bns:"glyph-condition-event-2" json:"glyph-condition-event-2" xml:"glyph-condition-event-2"`
	EffectGlyphConditionEvent3                   EffectGlyphConditionEvent3 `bns:"glyph-condition-event-3" json:"glyph-condition-event-3" xml:"glyph-condition-event-3"`
	EffectGlyphConditionEvent4                   EffectGlyphConditionEvent4 `bns:"glyph-condition-event-4" json:"glyph-condition-event-4" xml:"glyph-condition-event-4"`
	EffectGlyphConditionEvent5                   EffectGlyphConditionEvent5 `bns:"glyph-condition-event-5" json:"glyph-condition-event-5" xml:"glyph-condition-event-5"`
	EffectGlyphConditionEvent6                   EffectGlyphConditionEvent6 `bns:"glyph-condition-event-6" json:"glyph-condition-event-6" xml:"glyph-condition-event-6"`
	EffectGlyphConditionEvent7                   EffectGlyphConditionEvent7 `bns:"glyph-condition-event-7" json:"glyph-condition-event-7" xml:"glyph-condition-event-7"`
	EffectGlyphConditionEvent8                   EffectGlyphConditionEvent8 `bns:"glyph-condition-event-8" json:"glyph-condition-event-8" xml:"glyph-condition-event-8"`
	EffectGlyphConditionEvent9                   EffectGlyphConditionEvent9 `bns:"glyph-condition-event-9" json:"glyph-condition-event-9" xml:"glyph-condition-event-9"`
	EffectGlyphConditionEvent10                  EffectGlyphConditionEvent10 `bns:"glyph-condition-event-10" json:"glyph-condition-event-10" xml:"glyph-condition-event-10"`
	EffectGlyphConditionEvent11                  EffectGlyphConditionEvent11 `bns:"glyph-condition-event-11" json:"glyph-condition-event-11" xml:"glyph-condition-event-11"`
	EffectGlyphConditionEvent12                  EffectGlyphConditionEvent12 `bns:"glyph-condition-event-12" json:"glyph-condition-event-12" xml:"glyph-condition-event-12"`
	EffectGlyphConditionEvent13                  EffectGlyphConditionEvent13 `bns:"glyph-condition-event-13" json:"glyph-condition-event-13" xml:"glyph-condition-event-13"`
	EffectGlyphConditionEvent14                  EffectGlyphConditionEvent14 `bns:"glyph-condition-event-14" json:"glyph-condition-event-14" xml:"glyph-condition-event-14"`
	EffectGlyphConditionEvent15                  EffectGlyphConditionEvent15 `bns:"glyph-condition-event-15" json:"glyph-condition-event-15" xml:"glyph-condition-event-15"`
	EffectGlyphConditionEvent16                  EffectGlyphConditionEvent16 `bns:"glyph-condition-event-16" json:"glyph-condition-event-16" xml:"glyph-condition-event-16"`
	EffectGlyphConditionEvent17                  EffectGlyphConditionEvent17 `bns:"glyph-condition-event-17" json:"glyph-condition-event-17" xml:"glyph-condition-event-17"`
	EffectGlyphConditionEvent18                  EffectGlyphConditionEvent18 `bns:"glyph-condition-event-18" json:"glyph-condition-event-18" xml:"glyph-condition-event-18"`
	EffectGlyphConditionEvent19                  EffectGlyphConditionEvent19 `bns:"glyph-condition-event-19" json:"glyph-condition-event-19" xml:"glyph-condition-event-19"`
	EffectGlyphConditionEvent20                  EffectGlyphConditionEvent20 `bns:"glyph-condition-event-20" json:"glyph-condition-event-20" xml:"glyph-condition-event-20"`
	EffectGlyphConditionEvent21                  EffectGlyphConditionEvent21 `bns:"glyph-condition-event-21" json:"glyph-condition-event-21" xml:"glyph-condition-event-21"`
	EffectGlyphConditionEvent22                  EffectGlyphConditionEvent22 `bns:"glyph-condition-event-22" json:"glyph-condition-event-22" xml:"glyph-condition-event-22"`
	EffectGlyphConditionEvent23                  EffectGlyphConditionEvent23 `bns:"glyph-condition-event-23" json:"glyph-condition-event-23" xml:"glyph-condition-event-23"`
	EffectGlyphConditionEvent24                  EffectGlyphConditionEvent24 `bns:"glyph-condition-event-24" json:"glyph-condition-event-24" xml:"glyph-condition-event-24"`
	EffectGlyphConditionEvent25                  EffectGlyphConditionEvent25 `bns:"glyph-condition-event-25" json:"glyph-condition-event-25" xml:"glyph-condition-event-25"`
	EffectGlyphConditionEvent26                  EffectGlyphConditionEvent26 `bns:"glyph-condition-event-26" json:"glyph-condition-event-26" xml:"glyph-condition-event-26"`
	EffectGlyphConditionEvent27                  EffectGlyphConditionEvent27 `bns:"glyph-condition-event-27" json:"glyph-condition-event-27" xml:"glyph-condition-event-27"`
	EffectGlyphConditionEvent28                  EffectGlyphConditionEvent28 `bns:"glyph-condition-event-28" json:"glyph-condition-event-28" xml:"glyph-condition-event-28"`
	EffectGlyphConditionEvent29                  EffectGlyphConditionEvent29 `bns:"glyph-condition-event-29" json:"glyph-condition-event-29" xml:"glyph-condition-event-29"`
	EffectGlyphConditionEvent30                  EffectGlyphConditionEvent30 `bns:"glyph-condition-event-30" json:"glyph-condition-event-30" xml:"glyph-condition-event-30"`
	EffectGlyphConditionEvent31                  EffectGlyphConditionEvent31 `bns:"glyph-condition-event-31" json:"glyph-condition-event-31" xml:"glyph-condition-event-31"`
	EffectGlyphConditionEvent32                  EffectGlyphConditionEvent32 `bns:"glyph-condition-event-32" json:"glyph-condition-event-32" xml:"glyph-condition-event-32"`
	EffectGlyphConditionEvent33                  EffectGlyphConditionEvent33 `bns:"glyph-condition-event-33" json:"glyph-condition-event-33" xml:"glyph-condition-event-33"`
	EffectGlyphConditionEvent34                  EffectGlyphConditionEvent34 `bns:"glyph-condition-event-34" json:"glyph-condition-event-34" xml:"glyph-condition-event-34"`
	EffectGlyphConditionEvent35                  EffectGlyphConditionEvent35 `bns:"glyph-condition-event-35" json:"glyph-condition-event-35" xml:"glyph-condition-event-35"`
	EffectGlyphConditionEvent36                  EffectGlyphConditionEvent36 `bns:"glyph-condition-event-36" json:"glyph-condition-event-36" xml:"glyph-condition-event-36"`
	EffectGlyphConditionEvent37                  EffectGlyphConditionEvent37 `bns:"glyph-condition-event-37" json:"glyph-condition-event-37" xml:"glyph-condition-event-37"`
	EffectGlyphConditionEvent38                  EffectGlyphConditionEvent38 `bns:"glyph-condition-event-38" json:"glyph-condition-event-38" xml:"glyph-condition-event-38"`
	EffectGlyphConditionEvent39                  EffectGlyphConditionEvent39 `bns:"glyph-condition-event-39" json:"glyph-condition-event-39" xml:"glyph-condition-event-39"`
	EffectGlyphConditionEvent40                  EffectGlyphConditionEvent40 `bns:"glyph-condition-event-40" json:"glyph-condition-event-40" xml:"glyph-condition-event-40"`
	EffectGlyphConditionEvent41                  EffectGlyphConditionEvent41 `bns:"glyph-condition-event-41" json:"glyph-condition-event-41" xml:"glyph-condition-event-41"`
	EffectGlyphConditionEvent42                  EffectGlyphConditionEvent42 `bns:"glyph-condition-event-42" json:"glyph-condition-event-42" xml:"glyph-condition-event-42"`
	EffectGlyphConditionEvent43                  EffectGlyphConditionEvent43 `bns:"glyph-condition-event-43" json:"glyph-condition-event-43" xml:"glyph-condition-event-43"`
	EffectGlyphConditionEvent44                  EffectGlyphConditionEvent44 `bns:"glyph-condition-event-44" json:"glyph-condition-event-44" xml:"glyph-condition-event-44"`
	EffectGlyphConditionEvent45                  EffectGlyphConditionEvent45 `bns:"glyph-condition-event-45" json:"glyph-condition-event-45" xml:"glyph-condition-event-45"`
	EffectGlyphConditionEvent46                  EffectGlyphConditionEvent46 `bns:"glyph-condition-event-46" json:"glyph-condition-event-46" xml:"glyph-condition-event-46"`
	EffectGlyphConditionEvent47                  EffectGlyphConditionEvent47 `bns:"glyph-condition-event-47" json:"glyph-condition-event-47" xml:"glyph-condition-event-47"`
	EffectGlyphConditionEvent48                  EffectGlyphConditionEvent48 `bns:"glyph-condition-event-48" json:"glyph-condition-event-48" xml:"glyph-condition-event-48"`
	EffectGlyphConditionEvent49                  EffectGlyphConditionEvent49 `bns:"glyph-condition-event-49" json:"glyph-condition-event-49" xml:"glyph-condition-event-49"`
	EffectGlyphConditionEvent50                  EffectGlyphConditionEvent50 `bns:"glyph-condition-event-50" json:"glyph-condition-event-50" xml:"glyph-condition-event-50"`
	EffectGlyphConditionEvent51                  EffectGlyphConditionEvent51 `bns:"glyph-condition-event-51" json:"glyph-condition-event-51" xml:"glyph-condition-event-51"`
	EffectGlyphConditionEvent52                  EffectGlyphConditionEvent52 `bns:"glyph-condition-event-52" json:"glyph-condition-event-52" xml:"glyph-condition-event-52"`
	EffectGlyphConditionEvent53                  EffectGlyphConditionEvent53 `bns:"glyph-condition-event-53" json:"glyph-condition-event-53" xml:"glyph-condition-event-53"`
	EffectGlyphConditionEvent54                  EffectGlyphConditionEvent54 `bns:"glyph-condition-event-54" json:"glyph-condition-event-54" xml:"glyph-condition-event-54"`
	EffectGlyphConditionEvent55                  EffectGlyphConditionEvent55 `bns:"glyph-condition-event-55" json:"glyph-condition-event-55" xml:"glyph-condition-event-55"`
	EffectGlyphConditionEvent56                  EffectGlyphConditionEvent56 `bns:"glyph-condition-event-56" json:"glyph-condition-event-56" xml:"glyph-condition-event-56"`
	EffectGlyphConditionEvent57                  EffectGlyphConditionEvent57 `bns:"glyph-condition-event-57" json:"glyph-condition-event-57" xml:"glyph-condition-event-57"`
	EffectGlyphConditionEvent58                  EffectGlyphConditionEvent58 `bns:"glyph-condition-event-58" json:"glyph-condition-event-58" xml:"glyph-condition-event-58"`
	EffectGlyphConditionEvent59                  EffectGlyphConditionEvent59 `bns:"glyph-condition-event-59" json:"glyph-condition-event-59" xml:"glyph-condition-event-59"`
	EffectGlyphConditionEvent60                  EffectGlyphConditionEvent60 `bns:"glyph-condition-event-60" json:"glyph-condition-event-60" xml:"glyph-condition-event-60"`
	EffectGlyphConditionEvent61                  EffectGlyphConditionEvent61 `bns:"glyph-condition-event-61" json:"glyph-condition-event-61" xml:"glyph-condition-event-61"`
	EffectGlyphConditionEvent62                  EffectGlyphConditionEvent62 `bns:"glyph-condition-event-62" json:"glyph-condition-event-62" xml:"glyph-condition-event-62"`
	EffectGlyphConditionEvent63                  EffectGlyphConditionEvent63 `bns:"glyph-condition-event-63" json:"glyph-condition-event-63" xml:"glyph-condition-event-63"`
	EffectGlyphConditionEvent64                  EffectGlyphConditionEvent64 `bns:"glyph-condition-event-64" json:"glyph-condition-event-64" xml:"glyph-condition-event-64"`
	EffectGlyphConditionEvent65                  EffectGlyphConditionEvent65 `bns:"glyph-condition-event-65" json:"glyph-condition-event-65" xml:"glyph-condition-event-65"`
	EffectGlyphConditionEvent66                  EffectGlyphConditionEvent66 `bns:"glyph-condition-event-66" json:"glyph-condition-event-66" xml:"glyph-condition-event-66"`
	EffectGlyphConditionEvent67                  EffectGlyphConditionEvent67 `bns:"glyph-condition-event-67" json:"glyph-condition-event-67" xml:"glyph-condition-event-67"`
	EffectGlyphConditionEvent68                  EffectGlyphConditionEvent68 `bns:"glyph-condition-event-68" json:"glyph-condition-event-68" xml:"glyph-condition-event-68"`
	EffectGlyphConditionEvent69                  EffectGlyphConditionEvent69 `bns:"glyph-condition-event-69" json:"glyph-condition-event-69" xml:"glyph-condition-event-69"`
	EffectGlyphConditionEvent70                  EffectGlyphConditionEvent70 `bns:"glyph-condition-event-70" json:"glyph-condition-event-70" xml:"glyph-condition-event-70"`
	EffectGlyphConditionEvent71                  EffectGlyphConditionEvent71 `bns:"glyph-condition-event-71" json:"glyph-condition-event-71" xml:"glyph-condition-event-71"`
	EffectGlyphConditionEvent72                  EffectGlyphConditionEvent72 `bns:"glyph-condition-event-72" json:"glyph-condition-event-72" xml:"glyph-condition-event-72"`
	EffectGlyphConditionEvent73                  EffectGlyphConditionEvent73 `bns:"glyph-condition-event-73" json:"glyph-condition-event-73" xml:"glyph-condition-event-73"`
	EffectGlyphConditionEvent74                  EffectGlyphConditionEvent74 `bns:"glyph-condition-event-74" json:"glyph-condition-event-74" xml:"glyph-condition-event-74"`
	EffectGlyphConditionEvent75                  EffectGlyphConditionEvent75 `bns:"glyph-condition-event-75" json:"glyph-condition-event-75" xml:"glyph-condition-event-75"`
	EffectGlyphConditionEvent76                  EffectGlyphConditionEvent76 `bns:"glyph-condition-event-76" json:"glyph-condition-event-76" xml:"glyph-condition-event-76"`
	EffectGlyphConditionEvent77                  EffectGlyphConditionEvent77 `bns:"glyph-condition-event-77" json:"glyph-condition-event-77" xml:"glyph-condition-event-77"`
	EffectGlyphConditionEvent78                  EffectGlyphConditionEvent78 `bns:"glyph-condition-event-78" json:"glyph-condition-event-78" xml:"glyph-condition-event-78"`
	EffectGlyphConditionEvent79                  EffectGlyphConditionEvent79 `bns:"glyph-condition-event-79" json:"glyph-condition-event-79" xml:"glyph-condition-event-79"`
	EffectGlyphConditionEvent80                  EffectGlyphConditionEvent80 `bns:"glyph-condition-event-80" json:"glyph-condition-event-80" xml:"glyph-condition-event-80"`
	EffectGlyphConditionEvent81                  EffectGlyphConditionEvent81 `bns:"glyph-condition-event-81" json:"glyph-condition-event-81" xml:"glyph-condition-event-81"`
	EffectGlyphConditionEvent82                  EffectGlyphConditionEvent82 `bns:"glyph-condition-event-82" json:"glyph-condition-event-82" xml:"glyph-condition-event-82"`
	EffectGlyphConditionEvent83                  EffectGlyphConditionEvent83 `bns:"glyph-condition-event-83" json:"glyph-condition-event-83" xml:"glyph-condition-event-83"`
	EffectGlyphConditionEvent84                  EffectGlyphConditionEvent84 `bns:"glyph-condition-event-84" json:"glyph-condition-event-84" xml:"glyph-condition-event-84"`
	EffectGlyphConditionEvent85                  EffectGlyphConditionEvent85 `bns:"glyph-condition-event-85" json:"glyph-condition-event-85" xml:"glyph-condition-event-85"`
	EffectGlyphConditionEvent86                  EffectGlyphConditionEvent86 `bns:"glyph-condition-event-86" json:"glyph-condition-event-86" xml:"glyph-condition-event-86"`
	EffectGlyphConditionEvent87                  EffectGlyphConditionEvent87 `bns:"glyph-condition-event-87" json:"glyph-condition-event-87" xml:"glyph-condition-event-87"`
	EffectGlyphConditionEvent88                  EffectGlyphConditionEvent88 `bns:"glyph-condition-event-88" json:"glyph-condition-event-88" xml:"glyph-condition-event-88"`
	EffectGlyphConditionEvent89                  EffectGlyphConditionEvent89 `bns:"glyph-condition-event-89" json:"glyph-condition-event-89" xml:"glyph-condition-event-89"`
	EffectGlyphConditionEvent90                  EffectGlyphConditionEvent90 `bns:"glyph-condition-event-90" json:"glyph-condition-event-90" xml:"glyph-condition-event-90"`
	EffectGlyphConditionEvent91                  EffectGlyphConditionEvent91 `bns:"glyph-condition-event-91" json:"glyph-condition-event-91" xml:"glyph-condition-event-91"`
	EffectGlyphConditionEvent92                  EffectGlyphConditionEvent92 `bns:"glyph-condition-event-92" json:"glyph-condition-event-92" xml:"glyph-condition-event-92"`
	EffectGlyphConditionEvent93                  EffectGlyphConditionEvent93 `bns:"glyph-condition-event-93" json:"glyph-condition-event-93" xml:"glyph-condition-event-93"`
	EffectGlyphConditionEvent94                  EffectGlyphConditionEvent94 `bns:"glyph-condition-event-94" json:"glyph-condition-event-94" xml:"glyph-condition-event-94"`
	EffectGlyphConditionEvent95                  EffectGlyphConditionEvent95 `bns:"glyph-condition-event-95" json:"glyph-condition-event-95" xml:"glyph-condition-event-95"`
	EffectGlyphConditionEvent96                  EffectGlyphConditionEvent96 `bns:"glyph-condition-event-96" json:"glyph-condition-event-96" xml:"glyph-condition-event-96"`
	EffectGlyphConditionEvent97                  EffectGlyphConditionEvent97 `bns:"glyph-condition-event-97" json:"glyph-condition-event-97" xml:"glyph-condition-event-97"`
	EffectGlyphConditionEvent98                  EffectGlyphConditionEvent98 `bns:"glyph-condition-event-98" json:"glyph-condition-event-98" xml:"glyph-condition-event-98"`
	EffectGlyphConditionEvent99                  EffectGlyphConditionEvent99 `bns:"glyph-condition-event-99" json:"glyph-condition-event-99" xml:"glyph-condition-event-99"`
	EffectGlyphConditionEvent100                 EffectGlyphConditionEvent100 `bns:"glyph-condition-event-100" json:"glyph-condition-event-100" xml:"glyph-condition-event-100"`
	EffectCommonConditionEvent1                  EffectCommonConditionEvent1 `bns:"common-condition-event-1" json:"common-condition-event-1" xml:"common-condition-event-1"`
	EffectCommonConditionEvent2                  EffectCommonConditionEvent2 `bns:"common-condition-event-2" json:"common-condition-event-2" xml:"common-condition-event-2"`
	EffectCommonConditionEvent3                  EffectCommonConditionEvent3 `bns:"common-condition-event-3" json:"common-condition-event-3" xml:"common-condition-event-3"`
	EffectCommonConditionEvent4                  EffectCommonConditionEvent4 `bns:"common-condition-event-4" json:"common-condition-event-4" xml:"common-condition-event-4"`
	EffectCommonConditionEvent5                  EffectCommonConditionEvent5 `bns:"common-condition-event-5" json:"common-condition-event-5" xml:"common-condition-event-5"`
	EffectCommonConditionEvent6                  EffectCommonConditionEvent6 `bns:"common-condition-event-6" json:"common-condition-event-6" xml:"common-condition-event-6"`
	EffectCommonConditionEvent7                  EffectCommonConditionEvent7 `bns:"common-condition-event-7" json:"common-condition-event-7" xml:"common-condition-event-7"`
	EffectCommonConditionEvent8                  EffectCommonConditionEvent8 `bns:"common-condition-event-8" json:"common-condition-event-8" xml:"common-condition-event-8"`
	EffectCommonConditionEvent9                  EffectCommonConditionEvent9 `bns:"common-condition-event-9" json:"common-condition-event-9" xml:"common-condition-event-9"`
	EffectCommonConditionEvent10                 EffectCommonConditionEvent10 `bns:"common-condition-event-10" json:"common-condition-event-10" xml:"common-condition-event-10"`
	EffectCommonConditionEvent11                 EffectCommonConditionEvent11 `bns:"common-condition-event-11" json:"common-condition-event-11" xml:"common-condition-event-11"`
	EffectCommonConditionEvent12                 EffectCommonConditionEvent12 `bns:"common-condition-event-12" json:"common-condition-event-12" xml:"common-condition-event-12"`
	EffectCommonConditionEvent13                 EffectCommonConditionEvent13 `bns:"common-condition-event-13" json:"common-condition-event-13" xml:"common-condition-event-13"`
	EffectCommonConditionEvent14                 EffectCommonConditionEvent14 `bns:"common-condition-event-14" json:"common-condition-event-14" xml:"common-condition-event-14"`
	EffectCommonConditionEvent15                 EffectCommonConditionEvent15 `bns:"common-condition-event-15" json:"common-condition-event-15" xml:"common-condition-event-15"`
	EffectCommonConditionEvent16                 EffectCommonConditionEvent16 `bns:"common-condition-event-16" json:"common-condition-event-16" xml:"common-condition-event-16"`
	EffectCommonConditionEvent17                 EffectCommonConditionEvent17 `bns:"common-condition-event-17" json:"common-condition-event-17" xml:"common-condition-event-17"`
	EffectCommonConditionEvent18                 EffectCommonConditionEvent18 `bns:"common-condition-event-18" json:"common-condition-event-18" xml:"common-condition-event-18"`
	EffectCommonConditionEvent19                 EffectCommonConditionEvent19 `bns:"common-condition-event-19" json:"common-condition-event-19" xml:"common-condition-event-19"`
	EffectCommonConditionEvent20                 EffectCommonConditionEvent20 `bns:"common-condition-event-20" json:"common-condition-event-20" xml:"common-condition-event-20"`
	EffectEquip                                  EffectEquip `bns:"equip" json:"equip" xml:"equip"`
	EffectModifyMoveSpeed                        EffectModifyMoveSpeed `bns:"modify-move-speed" json:"modify-move-speed" xml:"modify-move-speed"`
	EffectModifyCastSpeed                        EffectModifyCastSpeed `bns:"modify-cast-speed" json:"modify-cast-speed" xml:"modify-cast-speed"`
	EffectDull                                   EffectDull `bns:"dull" json:"dull" xml:"dull"`
	EffectInitializeRecycleGroup                 EffectInitializeRecycleGroup `bns:"initialize-recycle-group" json:"initialize-recycle-group" xml:"initialize-recycle-group"`
	EffectModifyRecycleTime                      EffectModifyRecycleTime `bns:"modify-recycle-time" json:"modify-recycle-time" xml:"modify-recycle-time"`
	EffectSetRecycleTime                         EffectSetRecycleTime `bns:"set-recycle-time" json:"set-recycle-time" xml:"set-recycle-time"`
	EffectInitializeConditionEventRecycleGroup   EffectInitializeConditionEventRecycleGroup `bns:"initialize-condition-event-recycle-group" json:"initialize-condition-event-recycle-group" xml:"initialize-condition-event-recycle-group"`
	EffectIntervalMeleePhysicalDamage            EffectIntervalMeleePhysicalDamage `bns:"interval-melee-physical-damage" json:"interval-melee-physical-damage" xml:"interval-melee-physical-damage"`
	EffectIntervalRangePhysicalDamage            EffectIntervalRangePhysicalDamage `bns:"interval-range-physical-damage" json:"interval-range-physical-damage" xml:"interval-range-physical-damage"`
	EffectIntervalForceDamage                    EffectIntervalForceDamage `bns:"interval-force-damage" json:"interval-force-damage" xml:"interval-force-damage"`
	EffectBurn                                   EffectBurn `bns:"burn" json:"burn" xml:"burn"`
	EffectBindingSkillStep                       EffectBindingSkillStep `bns:"binding-skill-step" json:"binding-skill-step" xml:"binding-skill-step"`
	EffectRecallToCaster                         EffectRecallToCaster `bns:"recall-to-caster" json:"recall-to-caster" xml:"recall-to-caster"`
	EffectRecallToPosition                       EffectRecallToPosition `bns:"recall-to-position" json:"recall-to-position" xml:"recall-to-position"`
	EffectEmbersExplosionTimer                   EffectEmbersExplosionTimer `bns:"embers-explosion-timer" json:"embers-explosion-timer" xml:"embers-explosion-timer"`
	EffectReplacePosition                        EffectReplacePosition `bns:"replace-position" json:"replace-position" xml:"replace-position"`
	EffectPoison                                 EffectPoison `bns:"poison" json:"poison" xml:"poison"`
	EffectPoison2                                EffectPoison2 `bns:"poison2" json:"poison2" xml:"poison2"`
	EffectPoisonExplosion                        EffectPoisonExplosion `bns:"poison-explosion" json:"poison-explosion" xml:"poison-explosion"`
	EffectPoison2Explosion                       EffectPoison2Explosion `bns:"poison2-explosion" json:"poison2-explosion" xml:"poison2-explosion"`
	EffectAppliedPoison                          EffectAppliedPoison `bns:"applied-poison" json:"applied-poison" xml:"applied-poison"`
	EffectSpiderWeb                              EffectSpiderWeb `bns:"spider-web" json:"spider-web" xml:"spider-web"`
	EffectTimeBomb                               EffectTimeBomb `bns:"time-bomb" json:"time-bomb" xml:"time-bomb"`
	EffectDefenceBlock                           EffectDefenceBlock `bns:"defence-block" json:"defence-block" xml:"defence-block"`
	EffectDashBlock                              EffectDashBlock `bns:"dash-block" json:"dash-block" xml:"dash-block"`
	EffectDexterity                              EffectDexterity `bns:"dexterity" json:"dexterity" xml:"dexterity"`
	EffectHelpRestoration                        EffectHelpRestoration `bns:"help-restoration" json:"help-restoration" xml:"help-restoration"`
	EffectGrade                                  EffectGrade `bns:"grade" json:"grade" xml:"grade"`
	EffectRechargeHeartCount                     EffectRechargeHeartCount `bns:"recharge-heart-count" json:"recharge-heart-count" xml:"recharge-heart-count"`
	EffectSafetyArea                             EffectSafetyArea `bns:"safety-area" json:"safety-area" xml:"safety-area"`
	EffectRechargeGuildBattleField               EffectRechargeGuildBattleField `bns:"recharge-guild-battle-field" json:"recharge-guild-battle-field" xml:"recharge-guild-battle-field"`
	EffectEnableGuildBattleField                 EffectEnableGuildBattleField `bns:"enable-guild-battle-field" json:"enable-guild-battle-field" xml:"enable-guild-battle-field"`
	EffectDebuffGuildBattleField                 EffectDebuffGuildBattleField `bns:"debuff-guild-battle-field" json:"debuff-guild-battle-field" xml:"debuff-guild-battle-field"`
	EffectDuelInterference                       EffectDuelInterference `bns:"duel-interference" json:"duel-interference" xml:"duel-interference"`
	EffectBreakState                             EffectBreakState `bns:"break-state" json:"break-state" xml:"break-state"`
	EffectBreakGaugeBlock                        EffectBreakGaugeBlock `bns:"break-gauge-block" json:"break-gauge-block" xml:"break-gauge-block"`
	EffectModifyDamageSystematization            EffectModifyDamageSystematization `bns:"modify-damage-systematization" json:"modify-damage-systematization" xml:"modify-damage-systematization"`
	EffectDash                                   EffectDash `bns:"dash" json:"dash" xml:"dash"`
	EffectFallDamage                             EffectFallDamage `bns:"fall-damage" json:"fall-damage" xml:"fall-damage"`
	EffectAirdash                                EffectAirdash `bns:"airdash" json:"airdash" xml:"airdash"`
	EffectExhaustion                             EffectExhaustion `bns:"exhaustion" json:"exhaustion" xml:"exhaustion"`
	EffectReviveExceptRule                       EffectReviveExceptRule `bns:"revive-except-rule" json:"revive-except-rule" xml:"revive-except-rule"`
	EffectUseHeartCount                          EffectUseHeartCount `bns:"use-heart-count" json:"use-heart-count" xml:"use-heart-count"`
	EffectItemAbility                            EffectItemAbility `bns:"item-ability" json:"item-ability" xml:"item-ability"`
	EffectAchievementAbility                     EffectAchievementAbility `bns:"achievement-ability" json:"achievement-ability" xml:"achievement-ability"`
	EffectCompletedAchievement                   EffectCompletedAchievement `bns:"completed-achievement" json:"completed-achievement" xml:"completed-achievement"`
	EffectChangedProperty                        EffectChangedProperty `bns:"changed-property" json:"changed-property" xml:"changed-property"`
	EffectOceanic                                EffectOceanic `bns:"oceanic" json:"oceanic" xml:"oceanic"`
	EffectFallDeath                              EffectFallDeath `bns:"fall-death" json:"fall-death" xml:"fall-death"`
	EffectAirKnockback                           EffectAirKnockback `bns:"air-knockback" json:"air-knockback" xml:"air-knockback"`
	EffectSetGhostType                           EffectSetGhostType `bns:"set-ghost-type" json:"set-ghost-type" xml:"set-ghost-type"`
	EffectDuelFighterChange                      EffectDuelFighterChange `bns:"duel-fighter-change" json:"duel-fighter-change" xml:"duel-fighter-change"`
	EffectDuelFighterTimeLimit                   EffectDuelFighterTimeLimit `bns:"duel-fighter-time-limit" json:"duel-fighter-time-limit" xml:"duel-fighter-time-limit"`
	EffectMasteryStatEquip                       EffectMasteryStatEquip `bns:"mastery-stat-equip" json:"mastery-stat-equip" xml:"mastery-stat-equip"`
	EffectShooterLockOn                          EffectShooterLockOn `bns:"shooter-lock-on" json:"shooter-lock-on" xml:"shooter-lock-on"`
	EffectAttackGlide                            EffectAttackGlide `bns:"attack-glide" json:"attack-glide" xml:"attack-glide"`
	EffectSecondGaugePoint                       EffectSecondGaugePoint `bns:"second-gauge-point" json:"second-gauge-point" xml:"second-gauge-point"`
	EffectIntervalSecondGaugePoint               EffectIntervalSecondGaugePoint `bns:"interval-second-gauge-point" json:"interval-second-gauge-point" xml:"interval-second-gauge-point"`
	EffectStopSecondGaugePoint                   EffectStopSecondGaugePoint `bns:"stop-second-gauge-point" json:"stop-second-gauge-point" xml:"stop-second-gauge-point"`
	EffectSetSecondGaugePoint                    EffectSetSecondGaugePoint `bns:"set-second-gauge-point" json:"set-second-gauge-point" xml:"set-second-gauge-point"`
	EffectParticleSocket                         EffectParticleSocket `bns:"particle-socket" json:"particle-socket" xml:"particle-socket"`
	EffectSetAppearance                          EffectSetAppearance `bns:"set-appearance" json:"set-appearance" xml:"set-appearance"`
	EffectBoutiqueFree                           EffectBoutiqueFree `bns:"boutique-free" json:"boutique-free" xml:"boutique-free"`
	EffectDifficultyTypeDispelAttributeHpDamage  EffectDifficultyTypeDispelAttributeHpDamage `bns:"difficulty-type-dispel-attribute-hp-damage" json:"difficulty-type-dispel-attribute-hp-damage" xml:"difficulty-type-dispel-attribute-hp-damage"`
	EffectSealedDungeonDispelAttributeHpDamage   EffectSealedDungeonDispelAttributeHpDamage `bns:"sealed-dungeon-dispel-attribute-hp-damage" json:"sealed-dungeon-dispel-attribute-hp-damage" xml:"sealed-dungeon-dispel-attribute-hp-damage"`
	EffectSoulMask1                              EffectSoulMask1 `bns:"soul-mask-1" json:"soul-mask-1" xml:"soul-mask-1"`
	EffectSoulMask2                              EffectSoulMask2 `bns:"soul-mask-2" json:"soul-mask-2" xml:"soul-mask-2"`
	EffectNpcChangeAppearance                    EffectNpcChangeAppearance `bns:"npc-change-appearance" json:"npc-change-appearance" xml:"npc-change-appearance"`
	EffectModifyHyperEnergy                      EffectModifyHyperEnergy `bns:"modify-hyper-energy" json:"modify-hyper-energy" xml:"modify-hyper-energy"`
	EffectModifyAbilityByCaster                  EffectModifyAbilityByCaster `bns:"modify-ability-by-caster" json:"modify-ability-by-caster" xml:"modify-ability-by-caster"`
}

// 指定表名
func (Effect) TableName() string {
	return "EffectData.xml"
}

// 指定版本
func (Effect) TableVersion() string {
	return "45.2"
}


// EffectBuffType 枚举类型定义
type EffectBuffType string

const (
	EffectBuffType_INSTANT EffectBuffType = "instant"
	EffectBuffType_BUFF EffectBuffType = "buff"
	EffectBuffType_DEBUFF EffectBuffType = "debuff"
	EffectBuffType_BINDING_SKILL_STEP EffectBuffType = "binding-skill-step"
	EffectBuffType_FACTION_SCORE EffectBuffType = "faction-score"
	EffectBuffType_STATIC_COUNT_BUFF EffectBuffType = "static-count-buff"
	EffectBuffType_SOUL_MASK EffectBuffType = "soul-mask"
)

func (t *EffectBuffType) UnmarshalText(text []byte) error {
	*t = EffectBuffType(string(text))
	return nil
}


// EffectBindingSkillStepType 枚举类型定义
type EffectBindingSkillStepType string

const (
	EffectBindingSkillStepType_EXECUTE EffectBindingSkillStepType = "execute"
	EffectBindingSkillStepType_SKILL EffectBindingSkillStepType = "skill"
)

func (t *EffectBindingSkillStepType) UnmarshalText(text []byte) error {
	*t = EffectBindingSkillStepType(string(text))
	return nil
}


// EffectImmuneBreakerAttribute 枚举类型定义
type EffectImmuneBreakerAttribute string

const (
	EffectImmuneBreakerAttribute_NONE EffectImmuneBreakerAttribute = "none"
	EffectImmuneBreakerAttribute_회복 EffectImmuneBreakerAttribute = "회복"
	EffectImmuneBreakerAttribute_진드기 EffectImmuneBreakerAttribute = "진드기"
	EffectImmuneBreakerAttribute_불 EffectImmuneBreakerAttribute = "불"
	EffectImmuneBreakerAttribute_은사 EffectImmuneBreakerAttribute = "은사"
	EffectImmuneBreakerAttribute_거미줄 EffectImmuneBreakerAttribute = "거미줄"
	EffectImmuneBreakerAttribute_독 EffectImmuneBreakerAttribute = "독"
	EffectImmuneBreakerAttribute_은신 EffectImmuneBreakerAttribute = "은신"
	EffectImmuneBreakerAttribute_투명 EffectImmuneBreakerAttribute = "투명"
	EffectImmuneBreakerAttribute_광기 EffectImmuneBreakerAttribute = "광기"
	EffectImmuneBreakerAttribute_얼음감옥 EffectImmuneBreakerAttribute = "얼음감옥"
	EffectImmuneBreakerAttribute_독나방 EffectImmuneBreakerAttribute = "독나방"
	EffectImmuneBreakerAttribute_가젯드랍 EffectImmuneBreakerAttribute = "가젯드랍"
	EffectImmuneBreakerAttribute_다운 EffectImmuneBreakerAttribute = "다운"
	EffectImmuneBreakerAttribute_넉백대시 EffectImmuneBreakerAttribute = "넉백대시"
	EffectImmuneBreakerAttribute_방어불가 EffectImmuneBreakerAttribute = "방어불가"
	EffectImmuneBreakerAttribute_도발 EffectImmuneBreakerAttribute = "도발"
	EffectImmuneBreakerAttribute_도망 EffectImmuneBreakerAttribute = "도망"
	EffectImmuneBreakerAttribute_이동불가 EffectImmuneBreakerAttribute = "이동불가"
	EffectImmuneBreakerAttribute_대시불가 EffectImmuneBreakerAttribute = "대시불가"
	EffectImmuneBreakerAttribute_감속 EffectImmuneBreakerAttribute = "감속"
	EffectImmuneBreakerAttribute_기절 EffectImmuneBreakerAttribute = "기절"
	EffectImmuneBreakerAttribute_얼어붙음 EffectImmuneBreakerAttribute = "얼어붙음"
	EffectImmuneBreakerAttribute_행동불가 EffectImmuneBreakerAttribute = "행동불가"
	EffectImmuneBreakerAttribute_출혈 EffectImmuneBreakerAttribute = "출혈"
	EffectImmuneBreakerAttribute_치유 EffectImmuneBreakerAttribute = "치유"
	EffectImmuneBreakerAttribute_얼음 EffectImmuneBreakerAttribute = "얼음"
	EffectImmuneBreakerAttribute_맹독 EffectImmuneBreakerAttribute = "맹독"
	EffectImmuneBreakerAttribute_막기 EffectImmuneBreakerAttribute = "막기"
	EffectImmuneBreakerAttribute_속박 EffectImmuneBreakerAttribute = "속박"
	EffectImmuneBreakerAttribute_제압 EffectImmuneBreakerAttribute = "제압"
	EffectImmuneBreakerAttribute_위치바꾸기 EffectImmuneBreakerAttribute = "위치바꾸기"
	EffectImmuneBreakerAttribute_장악연계 EffectImmuneBreakerAttribute = "장악연계"
	EffectImmuneBreakerAttribute_무적 EffectImmuneBreakerAttribute = "무적"
	EffectImmuneBreakerAttribute_멍해짐 EffectImmuneBreakerAttribute = "멍해짐"
	EffectImmuneBreakerAttribute_앞차기 EffectImmuneBreakerAttribute = "앞차기"
	EffectImmuneBreakerAttribute_혼절 EffectImmuneBreakerAttribute = "혼절"
	EffectImmuneBreakerAttribute_광폭해짐 EffectImmuneBreakerAttribute = "광폭해짐"
	EffectImmuneBreakerAttribute_공중 EffectImmuneBreakerAttribute = "공중"
	EffectImmuneBreakerAttribute_그로기 EffectImmuneBreakerAttribute = "그로기"
	EffectImmuneBreakerAttribute_난무 EffectImmuneBreakerAttribute = "난무"
	EffectImmuneBreakerAttribute_넉백 EffectImmuneBreakerAttribute = "넉백"
	EffectImmuneBreakerAttribute_흡공 EffectImmuneBreakerAttribute = "흡공"
	EffectImmuneBreakerAttribute_퀘스트_1 EffectImmuneBreakerAttribute = "퀘스트-1"
	EffectImmuneBreakerAttribute_퀘스트_2 EffectImmuneBreakerAttribute = "퀘스트-2"
	EffectImmuneBreakerAttribute_퀘스트_3 EffectImmuneBreakerAttribute = "퀘스트-3"
	EffectImmuneBreakerAttribute_퀘스트_4 EffectImmuneBreakerAttribute = "퀘스트-4"
	EffectImmuneBreakerAttribute_퀘스트_5 EffectImmuneBreakerAttribute = "퀘스트-5"
	EffectImmuneBreakerAttribute_대상공중 EffectImmuneBreakerAttribute = "대상공중"
	EffectImmuneBreakerAttribute_보스_1 EffectImmuneBreakerAttribute = "보스-1"
	EffectImmuneBreakerAttribute_보스_2 EffectImmuneBreakerAttribute = "보스-2"
	EffectImmuneBreakerAttribute_보스_3 EffectImmuneBreakerAttribute = "보스-3"
	EffectImmuneBreakerAttribute_보스대쉬 EffectImmuneBreakerAttribute = "보스대쉬"
	EffectImmuneBreakerAttribute_그림자 EffectImmuneBreakerAttribute = "그림자"
	EffectImmuneBreakerAttribute_중첩불가1 EffectImmuneBreakerAttribute = "중첩불가1"
	EffectImmuneBreakerAttribute_중첩불가2 EffectImmuneBreakerAttribute = "중첩불가2"
	EffectImmuneBreakerAttribute_조건만족 EffectImmuneBreakerAttribute = "조건만족"
	EffectImmuneBreakerAttribute_소환사독 EffectImmuneBreakerAttribute = "소환사독"
	EffectImmuneBreakerAttribute_탱킹장판 EffectImmuneBreakerAttribute = "탱킹장판"
	EffectImmuneBreakerAttribute_검막 EffectImmuneBreakerAttribute = "검막"
	EffectImmuneBreakerAttribute_비트 EffectImmuneBreakerAttribute = "비트"
	EffectImmuneBreakerAttribute_홍옥 EffectImmuneBreakerAttribute = "홍옥"
	EffectImmuneBreakerAttribute_녹주석 EffectImmuneBreakerAttribute = "녹주석"
	EffectImmuneBreakerAttribute_보스저항_1 EffectImmuneBreakerAttribute = "보스저항-1"
	EffectImmuneBreakerAttribute_보스저항_2 EffectImmuneBreakerAttribute = "보스저항-2"
	EffectImmuneBreakerAttribute_보스저항_3 EffectImmuneBreakerAttribute = "보스저항-3"
	EffectImmuneBreakerAttribute_보스저항_4 EffectImmuneBreakerAttribute = "보스저항-4"
	EffectImmuneBreakerAttribute_보스저항_5 EffectImmuneBreakerAttribute = "보스저항-5"
	EffectImmuneBreakerAttribute_낙인저항_1 EffectImmuneBreakerAttribute = "낙인저항-1"
	EffectImmuneBreakerAttribute_낙인저항_2 EffectImmuneBreakerAttribute = "낙인저항-2"
	EffectImmuneBreakerAttribute_낙인저항_3 EffectImmuneBreakerAttribute = "낙인저항-3"
	EffectImmuneBreakerAttribute_낙인저항_4 EffectImmuneBreakerAttribute = "낙인저항-4"
	EffectImmuneBreakerAttribute_마성_1 EffectImmuneBreakerAttribute = "마성-1"
	EffectImmuneBreakerAttribute_마성_2 EffectImmuneBreakerAttribute = "마성-2"
	EffectImmuneBreakerAttribute_마성_3 EffectImmuneBreakerAttribute = "마성-3"
	EffectImmuneBreakerAttribute_마성_4 EffectImmuneBreakerAttribute = "마성-4"
	EffectImmuneBreakerAttribute_주술체 EffectImmuneBreakerAttribute = "주술체"
	EffectImmuneBreakerAttribute_소울 EffectImmuneBreakerAttribute = "소울"
	EffectImmuneBreakerAttribute_부적 EffectImmuneBreakerAttribute = "부적"
	EffectImmuneBreakerAttribute_환마 EffectImmuneBreakerAttribute = "환마"
	EffectImmuneBreakerAttribute_반사 EffectImmuneBreakerAttribute = "반사"
	EffectImmuneBreakerAttribute_NPC_1 EffectImmuneBreakerAttribute = "NPC-1"
	EffectImmuneBreakerAttribute_NPC_2 EffectImmuneBreakerAttribute = "NPC-2"
	EffectImmuneBreakerAttribute_NPC_3 EffectImmuneBreakerAttribute = "NPC-3"
	EffectImmuneBreakerAttribute_NPC_4 EffectImmuneBreakerAttribute = "NPC-4"
	EffectImmuneBreakerAttribute_NPC_5 EffectImmuneBreakerAttribute = "NPC-5"
	EffectImmuneBreakerAttribute_NPC_6 EffectImmuneBreakerAttribute = "NPC-6"
	EffectImmuneBreakerAttribute_NPC_7 EffectImmuneBreakerAttribute = "NPC-7"
	EffectImmuneBreakerAttribute_NPC_8 EffectImmuneBreakerAttribute = "NPC-8"
	EffectImmuneBreakerAttribute_NPC_9 EffectImmuneBreakerAttribute = "NPC-9"
	EffectImmuneBreakerAttribute_NPC_10 EffectImmuneBreakerAttribute = "NPC-10"
	EffectImmuneBreakerAttribute_낙인저항_5 EffectImmuneBreakerAttribute = "낙인저항-5"
	EffectImmuneBreakerAttribute_낙인저항_6 EffectImmuneBreakerAttribute = "낙인저항-6"
	EffectImmuneBreakerAttribute_낙인저항_7 EffectImmuneBreakerAttribute = "낙인저항-7"
	EffectImmuneBreakerAttribute_낙인저항_8 EffectImmuneBreakerAttribute = "낙인저항-8"
	EffectImmuneBreakerAttribute_클래스_1 EffectImmuneBreakerAttribute = "클래스-1"
	EffectImmuneBreakerAttribute_클래스_2 EffectImmuneBreakerAttribute = "클래스-2"
	EffectImmuneBreakerAttribute_클래스_3 EffectImmuneBreakerAttribute = "클래스-3"
	EffectImmuneBreakerAttribute_클래스_4 EffectImmuneBreakerAttribute = "클래스-4"
	EffectImmuneBreakerAttribute_클래스_5 EffectImmuneBreakerAttribute = "클래스-5"
	EffectImmuneBreakerAttribute_클래스_6 EffectImmuneBreakerAttribute = "클래스-6"
	EffectImmuneBreakerAttribute_클래스_7 EffectImmuneBreakerAttribute = "클래스-7"
	EffectImmuneBreakerAttribute_클래스_8 EffectImmuneBreakerAttribute = "클래스-8"
	EffectImmuneBreakerAttribute_클래스_9 EffectImmuneBreakerAttribute = "클래스-9"
	EffectImmuneBreakerAttribute_클래스_10 EffectImmuneBreakerAttribute = "클래스-10"
	EffectImmuneBreakerAttribute_클래스_11 EffectImmuneBreakerAttribute = "클래스-11"
	EffectImmuneBreakerAttribute_클래스_12 EffectImmuneBreakerAttribute = "클래스-12"
	EffectImmuneBreakerAttribute_클래스_13 EffectImmuneBreakerAttribute = "클래스-13"
	EffectImmuneBreakerAttribute_클래스_14 EffectImmuneBreakerAttribute = "클래스-14"
	EffectImmuneBreakerAttribute_클래스_15 EffectImmuneBreakerAttribute = "클래스-15"
	EffectImmuneBreakerAttribute_클래스_16 EffectImmuneBreakerAttribute = "클래스-16"
	EffectImmuneBreakerAttribute_클래스_17 EffectImmuneBreakerAttribute = "클래스-17"
	EffectImmuneBreakerAttribute_클래스_18 EffectImmuneBreakerAttribute = "클래스-18"
	EffectImmuneBreakerAttribute_클래스_19 EffectImmuneBreakerAttribute = "클래스-19"
	EffectImmuneBreakerAttribute_클래스_20 EffectImmuneBreakerAttribute = "클래스-20"
	EffectImmuneBreakerAttribute_클래스_21 EffectImmuneBreakerAttribute = "클래스-21"
	EffectImmuneBreakerAttribute_클래스_22 EffectImmuneBreakerAttribute = "클래스-22"
	EffectImmuneBreakerAttribute_클래스_23 EffectImmuneBreakerAttribute = "클래스-23"
	EffectImmuneBreakerAttribute_클래스_24 EffectImmuneBreakerAttribute = "클래스-24"
	EffectImmuneBreakerAttribute_클래스_25 EffectImmuneBreakerAttribute = "클래스-25"
	EffectImmuneBreakerAttribute_클래스_26 EffectImmuneBreakerAttribute = "클래스-26"
	EffectImmuneBreakerAttribute_클래스_27 EffectImmuneBreakerAttribute = "클래스-27"
	EffectImmuneBreakerAttribute_클래스_28 EffectImmuneBreakerAttribute = "클래스-28"
	EffectImmuneBreakerAttribute_클래스_29 EffectImmuneBreakerAttribute = "클래스-29"
	EffectImmuneBreakerAttribute_클래스_30 EffectImmuneBreakerAttribute = "클래스-30"
	EffectImmuneBreakerAttribute_클래스_31 EffectImmuneBreakerAttribute = "클래스-31"
	EffectImmuneBreakerAttribute_클래스_32 EffectImmuneBreakerAttribute = "클래스-32"
	EffectImmuneBreakerAttribute_클래스_33 EffectImmuneBreakerAttribute = "클래스-33"
	EffectImmuneBreakerAttribute_클래스_34 EffectImmuneBreakerAttribute = "클래스-34"
	EffectImmuneBreakerAttribute_클래스_35 EffectImmuneBreakerAttribute = "클래스-35"
	EffectImmuneBreakerAttribute_클래스_36 EffectImmuneBreakerAttribute = "클래스-36"
	EffectImmuneBreakerAttribute_클래스_37 EffectImmuneBreakerAttribute = "클래스-37"
	EffectImmuneBreakerAttribute_클래스_38 EffectImmuneBreakerAttribute = "클래스-38"
	EffectImmuneBreakerAttribute_클래스_39 EffectImmuneBreakerAttribute = "클래스-39"
	EffectImmuneBreakerAttribute_클래스_40 EffectImmuneBreakerAttribute = "클래스-40"
	EffectImmuneBreakerAttribute_클래스_41 EffectImmuneBreakerAttribute = "클래스-41"
	EffectImmuneBreakerAttribute_클래스_42 EffectImmuneBreakerAttribute = "클래스-42"
	EffectImmuneBreakerAttribute_클래스_43 EffectImmuneBreakerAttribute = "클래스-43"
	EffectImmuneBreakerAttribute_클래스_44 EffectImmuneBreakerAttribute = "클래스-44"
	EffectImmuneBreakerAttribute_클래스_45 EffectImmuneBreakerAttribute = "클래스-45"
	EffectImmuneBreakerAttribute_클래스_46 EffectImmuneBreakerAttribute = "클래스-46"
	EffectImmuneBreakerAttribute_클래스_47 EffectImmuneBreakerAttribute = "클래스-47"
	EffectImmuneBreakerAttribute_클래스_48 EffectImmuneBreakerAttribute = "클래스-48"
	EffectImmuneBreakerAttribute_클래스_49 EffectImmuneBreakerAttribute = "클래스-49"
	EffectImmuneBreakerAttribute_클래스_50 EffectImmuneBreakerAttribute = "클래스-50"
	EffectImmuneBreakerAttribute_클래스_51 EffectImmuneBreakerAttribute = "클래스-51"
	EffectImmuneBreakerAttribute_클래스_52 EffectImmuneBreakerAttribute = "클래스-52"
	EffectImmuneBreakerAttribute_클래스_53 EffectImmuneBreakerAttribute = "클래스-53"
	EffectImmuneBreakerAttribute_클래스_54 EffectImmuneBreakerAttribute = "클래스-54"
	EffectImmuneBreakerAttribute_클래스_55 EffectImmuneBreakerAttribute = "클래스-55"
	EffectImmuneBreakerAttribute_클래스_56 EffectImmuneBreakerAttribute = "클래스-56"
	EffectImmuneBreakerAttribute_클래스_57 EffectImmuneBreakerAttribute = "클래스-57"
	EffectImmuneBreakerAttribute_클래스_58 EffectImmuneBreakerAttribute = "클래스-58"
	EffectImmuneBreakerAttribute_클래스_59 EffectImmuneBreakerAttribute = "클래스-59"
	EffectImmuneBreakerAttribute_클래스_60 EffectImmuneBreakerAttribute = "클래스-60"
	EffectImmuneBreakerAttribute_아이템조건_1 EffectImmuneBreakerAttribute = "아이템조건-1"
	EffectImmuneBreakerAttribute_어택글라이드 EffectImmuneBreakerAttribute = "어택글라이드"
	EffectImmuneBreakerAttribute_문양_1 EffectImmuneBreakerAttribute = "문양-1"
	EffectImmuneBreakerAttribute_문양_2 EffectImmuneBreakerAttribute = "문양-2"
	EffectImmuneBreakerAttribute_문양_3 EffectImmuneBreakerAttribute = "문양-3"
	EffectImmuneBreakerAttribute_문양_4 EffectImmuneBreakerAttribute = "문양-4"
	EffectImmuneBreakerAttribute_문양_5 EffectImmuneBreakerAttribute = "문양-5"
	EffectImmuneBreakerAttribute_문양_6 EffectImmuneBreakerAttribute = "문양-6"
	EffectImmuneBreakerAttribute_문양_7 EffectImmuneBreakerAttribute = "문양-7"
	EffectImmuneBreakerAttribute_문양_8 EffectImmuneBreakerAttribute = "문양-8"
	EffectImmuneBreakerAttribute_문양_9 EffectImmuneBreakerAttribute = "문양-9"
	EffectImmuneBreakerAttribute_문양_10 EffectImmuneBreakerAttribute = "문양-10"
	EffectImmuneBreakerAttribute_문양_11 EffectImmuneBreakerAttribute = "문양-11"
	EffectImmuneBreakerAttribute_문양_12 EffectImmuneBreakerAttribute = "문양-12"
	EffectImmuneBreakerAttribute_문양_13 EffectImmuneBreakerAttribute = "문양-13"
	EffectImmuneBreakerAttribute_문양_14 EffectImmuneBreakerAttribute = "문양-14"
	EffectImmuneBreakerAttribute_문양_15 EffectImmuneBreakerAttribute = "문양-15"
	EffectImmuneBreakerAttribute_문양_16 EffectImmuneBreakerAttribute = "문양-16"
	EffectImmuneBreakerAttribute_문양_17 EffectImmuneBreakerAttribute = "문양-17"
	EffectImmuneBreakerAttribute_문양_18 EffectImmuneBreakerAttribute = "문양-18"
	EffectImmuneBreakerAttribute_문양_19 EffectImmuneBreakerAttribute = "문양-19"
	EffectImmuneBreakerAttribute_문양_20 EffectImmuneBreakerAttribute = "문양-20"
	EffectImmuneBreakerAttribute_기믹_1 EffectImmuneBreakerAttribute = "기믹-1"
	EffectImmuneBreakerAttribute_기믹_2 EffectImmuneBreakerAttribute = "기믹-2"
	EffectImmuneBreakerAttribute_기믹_3 EffectImmuneBreakerAttribute = "기믹-3"
	EffectImmuneBreakerAttribute_기믹_4 EffectImmuneBreakerAttribute = "기믹-4"
	EffectImmuneBreakerAttribute_기믹_5 EffectImmuneBreakerAttribute = "기믹-5"
	EffectImmuneBreakerAttribute_던전보스_1 EffectImmuneBreakerAttribute = "던전보스-1"
	EffectImmuneBreakerAttribute_기믹_6 EffectImmuneBreakerAttribute = "기믹-6"
	EffectImmuneBreakerAttribute_기믹_7 EffectImmuneBreakerAttribute = "기믹-7"
	EffectImmuneBreakerAttribute_기믹_8 EffectImmuneBreakerAttribute = "기믹-8"
	EffectImmuneBreakerAttribute_기믹_9 EffectImmuneBreakerAttribute = "기믹-9"
	EffectImmuneBreakerAttribute_기믹_10 EffectImmuneBreakerAttribute = "기믹-10"
	EffectImmuneBreakerAttribute_중첩불가3 EffectImmuneBreakerAttribute = "중첩불가3"
)

func (t *EffectImmuneBreakerAttribute) UnmarshalText(text []byte) error {
	*t = EffectImmuneBreakerAttribute(string(text))
	return nil
}


// EffectAttribute 枚举类型定义
type EffectAttribute string

const (
	EffectAttribute_NONE EffectAttribute = "none"
	EffectAttribute_회복 EffectAttribute = "회복"
	EffectAttribute_진드기 EffectAttribute = "진드기"
	EffectAttribute_불 EffectAttribute = "불"
	EffectAttribute_은사 EffectAttribute = "은사"
	EffectAttribute_거미줄 EffectAttribute = "거미줄"
	EffectAttribute_독 EffectAttribute = "독"
	EffectAttribute_은신 EffectAttribute = "은신"
	EffectAttribute_투명 EffectAttribute = "투명"
	EffectAttribute_광기 EffectAttribute = "광기"
	EffectAttribute_얼음감옥 EffectAttribute = "얼음감옥"
	EffectAttribute_독나방 EffectAttribute = "독나방"
	EffectAttribute_가젯드랍 EffectAttribute = "가젯드랍"
	EffectAttribute_다운 EffectAttribute = "다운"
	EffectAttribute_넉백대시 EffectAttribute = "넉백대시"
	EffectAttribute_방어불가 EffectAttribute = "방어불가"
	EffectAttribute_도발 EffectAttribute = "도발"
	EffectAttribute_도망 EffectAttribute = "도망"
	EffectAttribute_이동불가 EffectAttribute = "이동불가"
	EffectAttribute_대시불가 EffectAttribute = "대시불가"
	EffectAttribute_감속 EffectAttribute = "감속"
	EffectAttribute_기절 EffectAttribute = "기절"
	EffectAttribute_얼어붙음 EffectAttribute = "얼어붙음"
	EffectAttribute_행동불가 EffectAttribute = "행동불가"
	EffectAttribute_출혈 EffectAttribute = "출혈"
	EffectAttribute_치유 EffectAttribute = "치유"
	EffectAttribute_얼음 EffectAttribute = "얼음"
	EffectAttribute_맹독 EffectAttribute = "맹독"
	EffectAttribute_막기 EffectAttribute = "막기"
	EffectAttribute_속박 EffectAttribute = "속박"
	EffectAttribute_제압 EffectAttribute = "제압"
	EffectAttribute_위치바꾸기 EffectAttribute = "위치바꾸기"
	EffectAttribute_장악연계 EffectAttribute = "장악연계"
	EffectAttribute_무적 EffectAttribute = "무적"
	EffectAttribute_멍해짐 EffectAttribute = "멍해짐"
	EffectAttribute_앞차기 EffectAttribute = "앞차기"
	EffectAttribute_혼절 EffectAttribute = "혼절"
	EffectAttribute_광폭해짐 EffectAttribute = "광폭해짐"
	EffectAttribute_공중 EffectAttribute = "공중"
	EffectAttribute_그로기 EffectAttribute = "그로기"
	EffectAttribute_난무 EffectAttribute = "난무"
	EffectAttribute_넉백 EffectAttribute = "넉백"
	EffectAttribute_흡공 EffectAttribute = "흡공"
	EffectAttribute_퀘스트_1 EffectAttribute = "퀘스트-1"
	EffectAttribute_퀘스트_2 EffectAttribute = "퀘스트-2"
	EffectAttribute_퀘스트_3 EffectAttribute = "퀘스트-3"
	EffectAttribute_퀘스트_4 EffectAttribute = "퀘스트-4"
	EffectAttribute_퀘스트_5 EffectAttribute = "퀘스트-5"
	EffectAttribute_대상공중 EffectAttribute = "대상공중"
	EffectAttribute_보스_1 EffectAttribute = "보스-1"
	EffectAttribute_보스_2 EffectAttribute = "보스-2"
	EffectAttribute_보스_3 EffectAttribute = "보스-3"
	EffectAttribute_보스대쉬 EffectAttribute = "보스대쉬"
	EffectAttribute_그림자 EffectAttribute = "그림자"
	EffectAttribute_중첩불가1 EffectAttribute = "중첩불가1"
	EffectAttribute_중첩불가2 EffectAttribute = "중첩불가2"
	EffectAttribute_조건만족 EffectAttribute = "조건만족"
	EffectAttribute_소환사독 EffectAttribute = "소환사독"
	EffectAttribute_탱킹장판 EffectAttribute = "탱킹장판"
	EffectAttribute_검막 EffectAttribute = "검막"
	EffectAttribute_비트 EffectAttribute = "비트"
	EffectAttribute_홍옥 EffectAttribute = "홍옥"
	EffectAttribute_녹주석 EffectAttribute = "녹주석"
	EffectAttribute_보스저항_1 EffectAttribute = "보스저항-1"
	EffectAttribute_보스저항_2 EffectAttribute = "보스저항-2"
	EffectAttribute_보스저항_3 EffectAttribute = "보스저항-3"
	EffectAttribute_보스저항_4 EffectAttribute = "보스저항-4"
	EffectAttribute_보스저항_5 EffectAttribute = "보스저항-5"
	EffectAttribute_낙인저항_1 EffectAttribute = "낙인저항-1"
	EffectAttribute_낙인저항_2 EffectAttribute = "낙인저항-2"
	EffectAttribute_낙인저항_3 EffectAttribute = "낙인저항-3"
	EffectAttribute_낙인저항_4 EffectAttribute = "낙인저항-4"
	EffectAttribute_마성_1 EffectAttribute = "마성-1"
	EffectAttribute_마성_2 EffectAttribute = "마성-2"
	EffectAttribute_마성_3 EffectAttribute = "마성-3"
	EffectAttribute_마성_4 EffectAttribute = "마성-4"
	EffectAttribute_주술체 EffectAttribute = "주술체"
	EffectAttribute_소울 EffectAttribute = "소울"
	EffectAttribute_부적 EffectAttribute = "부적"
	EffectAttribute_환마 EffectAttribute = "환마"
	EffectAttribute_반사 EffectAttribute = "반사"
	EffectAttribute_NPC_1 EffectAttribute = "NPC-1"
	EffectAttribute_NPC_2 EffectAttribute = "NPC-2"
	EffectAttribute_NPC_3 EffectAttribute = "NPC-3"
	EffectAttribute_NPC_4 EffectAttribute = "NPC-4"
	EffectAttribute_NPC_5 EffectAttribute = "NPC-5"
	EffectAttribute_NPC_6 EffectAttribute = "NPC-6"
	EffectAttribute_NPC_7 EffectAttribute = "NPC-7"
	EffectAttribute_NPC_8 EffectAttribute = "NPC-8"
	EffectAttribute_NPC_9 EffectAttribute = "NPC-9"
	EffectAttribute_NPC_10 EffectAttribute = "NPC-10"
	EffectAttribute_낙인저항_5 EffectAttribute = "낙인저항-5"
	EffectAttribute_낙인저항_6 EffectAttribute = "낙인저항-6"
	EffectAttribute_낙인저항_7 EffectAttribute = "낙인저항-7"
	EffectAttribute_낙인저항_8 EffectAttribute = "낙인저항-8"
	EffectAttribute_클래스_1 EffectAttribute = "클래스-1"
	EffectAttribute_클래스_2 EffectAttribute = "클래스-2"
	EffectAttribute_클래스_3 EffectAttribute = "클래스-3"
	EffectAttribute_클래스_4 EffectAttribute = "클래스-4"
	EffectAttribute_클래스_5 EffectAttribute = "클래스-5"
	EffectAttribute_클래스_6 EffectAttribute = "클래스-6"
	EffectAttribute_클래스_7 EffectAttribute = "클래스-7"
	EffectAttribute_클래스_8 EffectAttribute = "클래스-8"
	EffectAttribute_클래스_9 EffectAttribute = "클래스-9"
	EffectAttribute_클래스_10 EffectAttribute = "클래스-10"
	EffectAttribute_클래스_11 EffectAttribute = "클래스-11"
	EffectAttribute_클래스_12 EffectAttribute = "클래스-12"
	EffectAttribute_클래스_13 EffectAttribute = "클래스-13"
	EffectAttribute_클래스_14 EffectAttribute = "클래스-14"
	EffectAttribute_클래스_15 EffectAttribute = "클래스-15"
	EffectAttribute_클래스_16 EffectAttribute = "클래스-16"
	EffectAttribute_클래스_17 EffectAttribute = "클래스-17"
	EffectAttribute_클래스_18 EffectAttribute = "클래스-18"
	EffectAttribute_클래스_19 EffectAttribute = "클래스-19"
	EffectAttribute_클래스_20 EffectAttribute = "클래스-20"
	EffectAttribute_클래스_21 EffectAttribute = "클래스-21"
	EffectAttribute_클래스_22 EffectAttribute = "클래스-22"
	EffectAttribute_클래스_23 EffectAttribute = "클래스-23"
	EffectAttribute_클래스_24 EffectAttribute = "클래스-24"
	EffectAttribute_클래스_25 EffectAttribute = "클래스-25"
	EffectAttribute_클래스_26 EffectAttribute = "클래스-26"
	EffectAttribute_클래스_27 EffectAttribute = "클래스-27"
	EffectAttribute_클래스_28 EffectAttribute = "클래스-28"
	EffectAttribute_클래스_29 EffectAttribute = "클래스-29"
	EffectAttribute_클래스_30 EffectAttribute = "클래스-30"
	EffectAttribute_클래스_31 EffectAttribute = "클래스-31"
	EffectAttribute_클래스_32 EffectAttribute = "클래스-32"
	EffectAttribute_클래스_33 EffectAttribute = "클래스-33"
	EffectAttribute_클래스_34 EffectAttribute = "클래스-34"
	EffectAttribute_클래스_35 EffectAttribute = "클래스-35"
	EffectAttribute_클래스_36 EffectAttribute = "클래스-36"
	EffectAttribute_클래스_37 EffectAttribute = "클래스-37"
	EffectAttribute_클래스_38 EffectAttribute = "클래스-38"
	EffectAttribute_클래스_39 EffectAttribute = "클래스-39"
	EffectAttribute_클래스_40 EffectAttribute = "클래스-40"
	EffectAttribute_클래스_41 EffectAttribute = "클래스-41"
	EffectAttribute_클래스_42 EffectAttribute = "클래스-42"
	EffectAttribute_클래스_43 EffectAttribute = "클래스-43"
	EffectAttribute_클래스_44 EffectAttribute = "클래스-44"
	EffectAttribute_클래스_45 EffectAttribute = "클래스-45"
	EffectAttribute_클래스_46 EffectAttribute = "클래스-46"
	EffectAttribute_클래스_47 EffectAttribute = "클래스-47"
	EffectAttribute_클래스_48 EffectAttribute = "클래스-48"
	EffectAttribute_클래스_49 EffectAttribute = "클래스-49"
	EffectAttribute_클래스_50 EffectAttribute = "클래스-50"
	EffectAttribute_클래스_51 EffectAttribute = "클래스-51"
	EffectAttribute_클래스_52 EffectAttribute = "클래스-52"
	EffectAttribute_클래스_53 EffectAttribute = "클래스-53"
	EffectAttribute_클래스_54 EffectAttribute = "클래스-54"
	EffectAttribute_클래스_55 EffectAttribute = "클래스-55"
	EffectAttribute_클래스_56 EffectAttribute = "클래스-56"
	EffectAttribute_클래스_57 EffectAttribute = "클래스-57"
	EffectAttribute_클래스_58 EffectAttribute = "클래스-58"
	EffectAttribute_클래스_59 EffectAttribute = "클래스-59"
	EffectAttribute_클래스_60 EffectAttribute = "클래스-60"
	EffectAttribute_아이템조건_1 EffectAttribute = "아이템조건-1"
	EffectAttribute_어택글라이드 EffectAttribute = "어택글라이드"
	EffectAttribute_문양_1 EffectAttribute = "문양-1"
	EffectAttribute_문양_2 EffectAttribute = "문양-2"
	EffectAttribute_문양_3 EffectAttribute = "문양-3"
	EffectAttribute_문양_4 EffectAttribute = "문양-4"
	EffectAttribute_문양_5 EffectAttribute = "문양-5"
	EffectAttribute_문양_6 EffectAttribute = "문양-6"
	EffectAttribute_문양_7 EffectAttribute = "문양-7"
	EffectAttribute_문양_8 EffectAttribute = "문양-8"
	EffectAttribute_문양_9 EffectAttribute = "문양-9"
	EffectAttribute_문양_10 EffectAttribute = "문양-10"
	EffectAttribute_문양_11 EffectAttribute = "문양-11"
	EffectAttribute_문양_12 EffectAttribute = "문양-12"
	EffectAttribute_문양_13 EffectAttribute = "문양-13"
	EffectAttribute_문양_14 EffectAttribute = "문양-14"
	EffectAttribute_문양_15 EffectAttribute = "문양-15"
	EffectAttribute_문양_16 EffectAttribute = "문양-16"
	EffectAttribute_문양_17 EffectAttribute = "문양-17"
	EffectAttribute_문양_18 EffectAttribute = "문양-18"
	EffectAttribute_문양_19 EffectAttribute = "문양-19"
	EffectAttribute_문양_20 EffectAttribute = "문양-20"
	EffectAttribute_기믹_1 EffectAttribute = "기믹-1"
	EffectAttribute_기믹_2 EffectAttribute = "기믹-2"
	EffectAttribute_기믹_3 EffectAttribute = "기믹-3"
	EffectAttribute_기믹_4 EffectAttribute = "기믹-4"
	EffectAttribute_기믹_5 EffectAttribute = "기믹-5"
	EffectAttribute_던전보스_1 EffectAttribute = "던전보스-1"
	EffectAttribute_기믹_6 EffectAttribute = "기믹-6"
	EffectAttribute_기믹_7 EffectAttribute = "기믹-7"
	EffectAttribute_기믹_8 EffectAttribute = "기믹-8"
	EffectAttribute_기믹_9 EffectAttribute = "기믹-9"
	EffectAttribute_기믹_10 EffectAttribute = "기믹-10"
	EffectAttribute_중첩불가3 EffectAttribute = "중첩불가3"
)

func (t *EffectAttribute) UnmarshalText(text []byte) error {
	*t = EffectAttribute(string(text))
	return nil
}


// EffectImmuneAttribute 枚举类型定义
type EffectImmuneAttribute string

const (
	EffectImmuneAttribute_NONE EffectImmuneAttribute = "none"
	EffectImmuneAttribute_회복 EffectImmuneAttribute = "회복"
	EffectImmuneAttribute_진드기 EffectImmuneAttribute = "진드기"
	EffectImmuneAttribute_불 EffectImmuneAttribute = "불"
	EffectImmuneAttribute_은사 EffectImmuneAttribute = "은사"
	EffectImmuneAttribute_거미줄 EffectImmuneAttribute = "거미줄"
	EffectImmuneAttribute_독 EffectImmuneAttribute = "독"
	EffectImmuneAttribute_은신 EffectImmuneAttribute = "은신"
	EffectImmuneAttribute_투명 EffectImmuneAttribute = "투명"
	EffectImmuneAttribute_광기 EffectImmuneAttribute = "광기"
	EffectImmuneAttribute_얼음감옥 EffectImmuneAttribute = "얼음감옥"
	EffectImmuneAttribute_독나방 EffectImmuneAttribute = "독나방"
	EffectImmuneAttribute_가젯드랍 EffectImmuneAttribute = "가젯드랍"
	EffectImmuneAttribute_다운 EffectImmuneAttribute = "다운"
	EffectImmuneAttribute_넉백대시 EffectImmuneAttribute = "넉백대시"
	EffectImmuneAttribute_방어불가 EffectImmuneAttribute = "방어불가"
	EffectImmuneAttribute_도발 EffectImmuneAttribute = "도발"
	EffectImmuneAttribute_도망 EffectImmuneAttribute = "도망"
	EffectImmuneAttribute_이동불가 EffectImmuneAttribute = "이동불가"
	EffectImmuneAttribute_대시불가 EffectImmuneAttribute = "대시불가"
	EffectImmuneAttribute_감속 EffectImmuneAttribute = "감속"
	EffectImmuneAttribute_기절 EffectImmuneAttribute = "기절"
	EffectImmuneAttribute_얼어붙음 EffectImmuneAttribute = "얼어붙음"
	EffectImmuneAttribute_행동불가 EffectImmuneAttribute = "행동불가"
	EffectImmuneAttribute_출혈 EffectImmuneAttribute = "출혈"
	EffectImmuneAttribute_치유 EffectImmuneAttribute = "치유"
	EffectImmuneAttribute_얼음 EffectImmuneAttribute = "얼음"
	EffectImmuneAttribute_맹독 EffectImmuneAttribute = "맹독"
	EffectImmuneAttribute_막기 EffectImmuneAttribute = "막기"
	EffectImmuneAttribute_속박 EffectImmuneAttribute = "속박"
	EffectImmuneAttribute_제압 EffectImmuneAttribute = "제압"
	EffectImmuneAttribute_위치바꾸기 EffectImmuneAttribute = "위치바꾸기"
	EffectImmuneAttribute_장악연계 EffectImmuneAttribute = "장악연계"
	EffectImmuneAttribute_무적 EffectImmuneAttribute = "무적"
	EffectImmuneAttribute_멍해짐 EffectImmuneAttribute = "멍해짐"
	EffectImmuneAttribute_앞차기 EffectImmuneAttribute = "앞차기"
	EffectImmuneAttribute_혼절 EffectImmuneAttribute = "혼절"
	EffectImmuneAttribute_광폭해짐 EffectImmuneAttribute = "광폭해짐"
	EffectImmuneAttribute_공중 EffectImmuneAttribute = "공중"
	EffectImmuneAttribute_그로기 EffectImmuneAttribute = "그로기"
	EffectImmuneAttribute_난무 EffectImmuneAttribute = "난무"
	EffectImmuneAttribute_넉백 EffectImmuneAttribute = "넉백"
	EffectImmuneAttribute_흡공 EffectImmuneAttribute = "흡공"
	EffectImmuneAttribute_퀘스트_1 EffectImmuneAttribute = "퀘스트-1"
	EffectImmuneAttribute_퀘스트_2 EffectImmuneAttribute = "퀘스트-2"
	EffectImmuneAttribute_퀘스트_3 EffectImmuneAttribute = "퀘스트-3"
	EffectImmuneAttribute_퀘스트_4 EffectImmuneAttribute = "퀘스트-4"
	EffectImmuneAttribute_퀘스트_5 EffectImmuneAttribute = "퀘스트-5"
	EffectImmuneAttribute_대상공중 EffectImmuneAttribute = "대상공중"
	EffectImmuneAttribute_보스_1 EffectImmuneAttribute = "보스-1"
	EffectImmuneAttribute_보스_2 EffectImmuneAttribute = "보스-2"
	EffectImmuneAttribute_보스_3 EffectImmuneAttribute = "보스-3"
	EffectImmuneAttribute_보스대쉬 EffectImmuneAttribute = "보스대쉬"
	EffectImmuneAttribute_그림자 EffectImmuneAttribute = "그림자"
	EffectImmuneAttribute_중첩불가1 EffectImmuneAttribute = "중첩불가1"
	EffectImmuneAttribute_중첩불가2 EffectImmuneAttribute = "중첩불가2"
	EffectImmuneAttribute_조건만족 EffectImmuneAttribute = "조건만족"
	EffectImmuneAttribute_소환사독 EffectImmuneAttribute = "소환사독"
	EffectImmuneAttribute_탱킹장판 EffectImmuneAttribute = "탱킹장판"
	EffectImmuneAttribute_검막 EffectImmuneAttribute = "검막"
	EffectImmuneAttribute_비트 EffectImmuneAttribute = "비트"
	EffectImmuneAttribute_홍옥 EffectImmuneAttribute = "홍옥"
	EffectImmuneAttribute_녹주석 EffectImmuneAttribute = "녹주석"
	EffectImmuneAttribute_보스저항_1 EffectImmuneAttribute = "보스저항-1"
	EffectImmuneAttribute_보스저항_2 EffectImmuneAttribute = "보스저항-2"
	EffectImmuneAttribute_보스저항_3 EffectImmuneAttribute = "보스저항-3"
	EffectImmuneAttribute_보스저항_4 EffectImmuneAttribute = "보스저항-4"
	EffectImmuneAttribute_보스저항_5 EffectImmuneAttribute = "보스저항-5"
	EffectImmuneAttribute_낙인저항_1 EffectImmuneAttribute = "낙인저항-1"
	EffectImmuneAttribute_낙인저항_2 EffectImmuneAttribute = "낙인저항-2"
	EffectImmuneAttribute_낙인저항_3 EffectImmuneAttribute = "낙인저항-3"
	EffectImmuneAttribute_낙인저항_4 EffectImmuneAttribute = "낙인저항-4"
	EffectImmuneAttribute_마성_1 EffectImmuneAttribute = "마성-1"
	EffectImmuneAttribute_마성_2 EffectImmuneAttribute = "마성-2"
	EffectImmuneAttribute_마성_3 EffectImmuneAttribute = "마성-3"
	EffectImmuneAttribute_마성_4 EffectImmuneAttribute = "마성-4"
	EffectImmuneAttribute_주술체 EffectImmuneAttribute = "주술체"
	EffectImmuneAttribute_소울 EffectImmuneAttribute = "소울"
	EffectImmuneAttribute_부적 EffectImmuneAttribute = "부적"
	EffectImmuneAttribute_환마 EffectImmuneAttribute = "환마"
	EffectImmuneAttribute_반사 EffectImmuneAttribute = "반사"
	EffectImmuneAttribute_NPC_1 EffectImmuneAttribute = "NPC-1"
	EffectImmuneAttribute_NPC_2 EffectImmuneAttribute = "NPC-2"
	EffectImmuneAttribute_NPC_3 EffectImmuneAttribute = "NPC-3"
	EffectImmuneAttribute_NPC_4 EffectImmuneAttribute = "NPC-4"
	EffectImmuneAttribute_NPC_5 EffectImmuneAttribute = "NPC-5"
	EffectImmuneAttribute_NPC_6 EffectImmuneAttribute = "NPC-6"
	EffectImmuneAttribute_NPC_7 EffectImmuneAttribute = "NPC-7"
	EffectImmuneAttribute_NPC_8 EffectImmuneAttribute = "NPC-8"
	EffectImmuneAttribute_NPC_9 EffectImmuneAttribute = "NPC-9"
	EffectImmuneAttribute_NPC_10 EffectImmuneAttribute = "NPC-10"
	EffectImmuneAttribute_낙인저항_5 EffectImmuneAttribute = "낙인저항-5"
	EffectImmuneAttribute_낙인저항_6 EffectImmuneAttribute = "낙인저항-6"
	EffectImmuneAttribute_낙인저항_7 EffectImmuneAttribute = "낙인저항-7"
	EffectImmuneAttribute_낙인저항_8 EffectImmuneAttribute = "낙인저항-8"
	EffectImmuneAttribute_클래스_1 EffectImmuneAttribute = "클래스-1"
	EffectImmuneAttribute_클래스_2 EffectImmuneAttribute = "클래스-2"
	EffectImmuneAttribute_클래스_3 EffectImmuneAttribute = "클래스-3"
	EffectImmuneAttribute_클래스_4 EffectImmuneAttribute = "클래스-4"
	EffectImmuneAttribute_클래스_5 EffectImmuneAttribute = "클래스-5"
	EffectImmuneAttribute_클래스_6 EffectImmuneAttribute = "클래스-6"
	EffectImmuneAttribute_클래스_7 EffectImmuneAttribute = "클래스-7"
	EffectImmuneAttribute_클래스_8 EffectImmuneAttribute = "클래스-8"
	EffectImmuneAttribute_클래스_9 EffectImmuneAttribute = "클래스-9"
	EffectImmuneAttribute_클래스_10 EffectImmuneAttribute = "클래스-10"
	EffectImmuneAttribute_클래스_11 EffectImmuneAttribute = "클래스-11"
	EffectImmuneAttribute_클래스_12 EffectImmuneAttribute = "클래스-12"
	EffectImmuneAttribute_클래스_13 EffectImmuneAttribute = "클래스-13"
	EffectImmuneAttribute_클래스_14 EffectImmuneAttribute = "클래스-14"
	EffectImmuneAttribute_클래스_15 EffectImmuneAttribute = "클래스-15"
	EffectImmuneAttribute_클래스_16 EffectImmuneAttribute = "클래스-16"
	EffectImmuneAttribute_클래스_17 EffectImmuneAttribute = "클래스-17"
	EffectImmuneAttribute_클래스_18 EffectImmuneAttribute = "클래스-18"
	EffectImmuneAttribute_클래스_19 EffectImmuneAttribute = "클래스-19"
	EffectImmuneAttribute_클래스_20 EffectImmuneAttribute = "클래스-20"
	EffectImmuneAttribute_클래스_21 EffectImmuneAttribute = "클래스-21"
	EffectImmuneAttribute_클래스_22 EffectImmuneAttribute = "클래스-22"
	EffectImmuneAttribute_클래스_23 EffectImmuneAttribute = "클래스-23"
	EffectImmuneAttribute_클래스_24 EffectImmuneAttribute = "클래스-24"
	EffectImmuneAttribute_클래스_25 EffectImmuneAttribute = "클래스-25"
	EffectImmuneAttribute_클래스_26 EffectImmuneAttribute = "클래스-26"
	EffectImmuneAttribute_클래스_27 EffectImmuneAttribute = "클래스-27"
	EffectImmuneAttribute_클래스_28 EffectImmuneAttribute = "클래스-28"
	EffectImmuneAttribute_클래스_29 EffectImmuneAttribute = "클래스-29"
	EffectImmuneAttribute_클래스_30 EffectImmuneAttribute = "클래스-30"
	EffectImmuneAttribute_클래스_31 EffectImmuneAttribute = "클래스-31"
	EffectImmuneAttribute_클래스_32 EffectImmuneAttribute = "클래스-32"
	EffectImmuneAttribute_클래스_33 EffectImmuneAttribute = "클래스-33"
	EffectImmuneAttribute_클래스_34 EffectImmuneAttribute = "클래스-34"
	EffectImmuneAttribute_클래스_35 EffectImmuneAttribute = "클래스-35"
	EffectImmuneAttribute_클래스_36 EffectImmuneAttribute = "클래스-36"
	EffectImmuneAttribute_클래스_37 EffectImmuneAttribute = "클래스-37"
	EffectImmuneAttribute_클래스_38 EffectImmuneAttribute = "클래스-38"
	EffectImmuneAttribute_클래스_39 EffectImmuneAttribute = "클래스-39"
	EffectImmuneAttribute_클래스_40 EffectImmuneAttribute = "클래스-40"
	EffectImmuneAttribute_클래스_41 EffectImmuneAttribute = "클래스-41"
	EffectImmuneAttribute_클래스_42 EffectImmuneAttribute = "클래스-42"
	EffectImmuneAttribute_클래스_43 EffectImmuneAttribute = "클래스-43"
	EffectImmuneAttribute_클래스_44 EffectImmuneAttribute = "클래스-44"
	EffectImmuneAttribute_클래스_45 EffectImmuneAttribute = "클래스-45"
	EffectImmuneAttribute_클래스_46 EffectImmuneAttribute = "클래스-46"
	EffectImmuneAttribute_클래스_47 EffectImmuneAttribute = "클래스-47"
	EffectImmuneAttribute_클래스_48 EffectImmuneAttribute = "클래스-48"
	EffectImmuneAttribute_클래스_49 EffectImmuneAttribute = "클래스-49"
	EffectImmuneAttribute_클래스_50 EffectImmuneAttribute = "클래스-50"
	EffectImmuneAttribute_클래스_51 EffectImmuneAttribute = "클래스-51"
	EffectImmuneAttribute_클래스_52 EffectImmuneAttribute = "클래스-52"
	EffectImmuneAttribute_클래스_53 EffectImmuneAttribute = "클래스-53"
	EffectImmuneAttribute_클래스_54 EffectImmuneAttribute = "클래스-54"
	EffectImmuneAttribute_클래스_55 EffectImmuneAttribute = "클래스-55"
	EffectImmuneAttribute_클래스_56 EffectImmuneAttribute = "클래스-56"
	EffectImmuneAttribute_클래스_57 EffectImmuneAttribute = "클래스-57"
	EffectImmuneAttribute_클래스_58 EffectImmuneAttribute = "클래스-58"
	EffectImmuneAttribute_클래스_59 EffectImmuneAttribute = "클래스-59"
	EffectImmuneAttribute_클래스_60 EffectImmuneAttribute = "클래스-60"
	EffectImmuneAttribute_아이템조건_1 EffectImmuneAttribute = "아이템조건-1"
	EffectImmuneAttribute_어택글라이드 EffectImmuneAttribute = "어택글라이드"
	EffectImmuneAttribute_문양_1 EffectImmuneAttribute = "문양-1"
	EffectImmuneAttribute_문양_2 EffectImmuneAttribute = "문양-2"
	EffectImmuneAttribute_문양_3 EffectImmuneAttribute = "문양-3"
	EffectImmuneAttribute_문양_4 EffectImmuneAttribute = "문양-4"
	EffectImmuneAttribute_문양_5 EffectImmuneAttribute = "문양-5"
	EffectImmuneAttribute_문양_6 EffectImmuneAttribute = "문양-6"
	EffectImmuneAttribute_문양_7 EffectImmuneAttribute = "문양-7"
	EffectImmuneAttribute_문양_8 EffectImmuneAttribute = "문양-8"
	EffectImmuneAttribute_문양_9 EffectImmuneAttribute = "문양-9"
	EffectImmuneAttribute_문양_10 EffectImmuneAttribute = "문양-10"
	EffectImmuneAttribute_문양_11 EffectImmuneAttribute = "문양-11"
	EffectImmuneAttribute_문양_12 EffectImmuneAttribute = "문양-12"
	EffectImmuneAttribute_문양_13 EffectImmuneAttribute = "문양-13"
	EffectImmuneAttribute_문양_14 EffectImmuneAttribute = "문양-14"
	EffectImmuneAttribute_문양_15 EffectImmuneAttribute = "문양-15"
	EffectImmuneAttribute_문양_16 EffectImmuneAttribute = "문양-16"
	EffectImmuneAttribute_문양_17 EffectImmuneAttribute = "문양-17"
	EffectImmuneAttribute_문양_18 EffectImmuneAttribute = "문양-18"
	EffectImmuneAttribute_문양_19 EffectImmuneAttribute = "문양-19"
	EffectImmuneAttribute_문양_20 EffectImmuneAttribute = "문양-20"
	EffectImmuneAttribute_기믹_1 EffectImmuneAttribute = "기믹-1"
	EffectImmuneAttribute_기믹_2 EffectImmuneAttribute = "기믹-2"
	EffectImmuneAttribute_기믹_3 EffectImmuneAttribute = "기믹-3"
	EffectImmuneAttribute_기믹_4 EffectImmuneAttribute = "기믹-4"
	EffectImmuneAttribute_기믹_5 EffectImmuneAttribute = "기믹-5"
	EffectImmuneAttribute_던전보스_1 EffectImmuneAttribute = "던전보스-1"
	EffectImmuneAttribute_기믹_6 EffectImmuneAttribute = "기믹-6"
	EffectImmuneAttribute_기믹_7 EffectImmuneAttribute = "기믹-7"
	EffectImmuneAttribute_기믹_8 EffectImmuneAttribute = "기믹-8"
	EffectImmuneAttribute_기믹_9 EffectImmuneAttribute = "기믹-9"
	EffectImmuneAttribute_기믹_10 EffectImmuneAttribute = "기믹-10"
	EffectImmuneAttribute_중첩불가3 EffectImmuneAttribute = "중첩불가3"
)

func (t *EffectImmuneAttribute) UnmarshalText(text []byte) error {
	*t = EffectImmuneAttribute(string(text))
	return nil
}


// EffectFlag 枚举类型定义
type EffectFlag string

const (
	EffectFlag_NONE EffectFlag = "none"
	EffectFlag_STUN EffectFlag = "stun"
	EffectFlag_AIRDASH EffectFlag = "airdash"
	EffectFlag_KNOCKBACK EffectFlag = "knockback"
	EffectFlag_BIND_PHANTOM EffectFlag = "bind-phantom"
	EffectFlag_LINK EffectFlag = "link"
	EffectFlag_DETECTION EffectFlag = "detection"
	EffectFlag_INTERNAL_INJURY EffectFlag = "internal-injury"
	EffectFlag_IMMEDIATELY_EXEC EffectFlag = "immediately-exec"
	EffectFlag_CONCENTRATION EffectFlag = "concentration"
	EffectFlag_INFINITY_SHOT EffectFlag = "infinity-shot"
	EffectFlag_DOWN EffectFlag = "down"
	EffectFlag_SWOON EffectFlag = "swoon"
	EffectFlag_DEFENCE EffectFlag = "defence"
	EffectFlag_KNEEL EffectFlag = "kneel"
	EffectFlag_PROVOCATION EffectFlag = "provocation"
	EffectFlag_MIDAIR_1 EffectFlag = "midair-1"
	EffectFlag_MIDAIR_2 EffectFlag = "midair-2"
	EffectFlag_MIDAIR_3 EffectFlag = "midair-3"
	EffectFlag_FROSTBITE EffectFlag = "frostbite"
	EffectFlag_MAGNETIC_SEAL EffectFlag = "magnetic-seal"
	EffectFlag_FAST_FREEZING EffectFlag = "fast-freezing"
	EffectFlag_RUPTURE EffectFlag = "rupture"
	EffectFlag_IMPREGNABILITY EffectFlag = "impregnability"
	EffectFlag_PRICKBLOOD EffectFlag = "prickblood"
	EffectFlag_WILDFIRE_1 EffectFlag = "wildfire-1"
	EffectFlag_WILDFIRE_2 EffectFlag = "wildfire-2"
	EffectFlag_WILDFIRE_3 EffectFlag = "wildfire-3"
	EffectFlag_HIDE EffectFlag = "hide"
	EffectFlag_BURROW EffectFlag = "burrow"
	EffectFlag_SMOKESCREEN EffectFlag = "smokescreen"
	EffectFlag_EMBERS EffectFlag = "embers"
	EffectFlag_POISON EffectFlag = "poison"
	EffectFlag_APPLIED_POISON EffectFlag = "applied-poison"
	EffectFlag_SPIDER_WEB EffectFlag = "spider-web"
	EffectFlag_TIME_BOMB EffectFlag = "time-bomb"
	EffectFlag_DEFENCE_BLOCK EffectFlag = "defence-block"
	EffectFlag_DASH_BLOCK EffectFlag = "dash-block"
	EffectFlag_DEXTERITY EffectFlag = "dexterity"
	EffectFlag_SOULBLADE_1 EffectFlag = "soulblade-1"
	EffectFlag_SOULBLADE_2 EffectFlag = "soulblade-2"
	EffectFlag_SOULBLADE_3 EffectFlag = "soulblade-3"
	EffectFlag_JOINT EffectFlag = "joint"
	EffectFlag_FLYDRAGON EffectFlag = "flydragon"
	EffectFlag_LANDDRAGON EffectFlag = "landdragon"
	EffectFlag_SILVERWEB_1 EffectFlag = "silverweb-1"
	EffectFlag_SILVERWEB_2 EffectFlag = "silverweb-2"
	EffectFlag_JUSTGUARD EffectFlag = "justguard"
	EffectFlag_FORCE_FLAG_1 EffectFlag = "force-flag-1"
	EffectFlag_FORCE_FLAG_2 EffectFlag = "force-flag-2"
	EffectFlag_FORCE_FLAG_3 EffectFlag = "force-flag-3"
	EffectFlag_CATCHSHIELD EffectFlag = "catchshield"
	EffectFlag_POUNDSHORT EffectFlag = "poundshort"
	EffectFlag_AXECHOPSHORT EffectFlag = "axechopshort"
	EffectFlag_SWINGSTRIKESHORT EffectFlag = "swingstrikeshort"
	EffectFlag_CHILBLAIN EffectFlag = "chilblain"
	EffectFlag_FRONTDOWN EffectFlag = "frontdown"
	EffectFlag_BLEEDING EffectFlag = "bleeding"
	EffectFlag_NPC_STATE_1 EffectFlag = "npc-state-1"
	EffectFlag_NPC_STATE_2 EffectFlag = "npc-state-2"
	EffectFlag_NPC_STATE_3 EffectFlag = "npc-state-3"
	EffectFlag_NPC_STATE_4 EffectFlag = "npc-state-4"
	EffectFlag_NPC_STATE_5 EffectFlag = "npc-state-5"
	EffectFlag_NPC_STATE_6 EffectFlag = "npc-state-6"
	EffectFlag_NPC_STATE_7 EffectFlag = "npc-state-7"
	EffectFlag_NPC_STATE_8 EffectFlag = "npc-state-8"
	EffectFlag_HARDWALL_BREAK EffectFlag = "hardwall-break"
	EffectFlag_REACT_LINK EffectFlag = "react-link"
	EffectFlag_COUNTER EffectFlag = "counter"
	EffectFlag_SHADOW EffectFlag = "Shadow"
	EffectFlag_SHURIKEN EffectFlag = "Shuriken"
	EffectFlag_INSTANTKICK EffectFlag = "Instantkick"
	EffectFlag_HYPERKICK EffectFlag = "Hyperkick"
	EffectFlag_SAVER EffectFlag = "Saver"
	EffectFlag_HEARTSTAB EffectFlag = "HeartStab"
	EffectFlag_LEAFDODGE EffectFlag = "LeafDodge"
	EffectFlag_DRAGONKICK EffectFlag = "DragonKick"
	EffectFlag_BURSTBLOW EffectFlag = "BurstBlow"
	EffectFlag_BLOOD EffectFlag = "Blood"
	EffectFlag_BLOODFULLSTACK EffectFlag = "BloodFullStack"
	EffectFlag_POISON2 EffectFlag = "Poison2"
	EffectFlag_POISON2FULLSTACK EffectFlag = "Poison2FullStack"
	EffectFlag_TANKINGDRAIN EffectFlag = "TankingDrain"
	EffectFlag_EMBERFULLSTACK EffectFlag = "EmberFullStack"
	EffectFlag_POISONFULLSTACK EffectFlag = "PoisonFullStack"
	EffectFlag_FIREBIT EffectFlag = "FireBit"
	EffectFlag_FIREBITFULLSTACK EffectFlag = "FireBitFullStack"
	EffectFlag_ICEBIT EffectFlag = "IceBit"
	EffectFlag_HOLE EffectFlag = "Hole"
	EffectFlag_HOLEFULLSTACK EffectFlag = "HoleFullStack"
	EffectFlag_BUBBLE EffectFlag = "Bubble"
	EffectFlag_SWALLOW EffectFlag = "Swallow"
	EffectFlag_FIREBIT2 EffectFlag = "FireBit2"
	EffectFlag_ICEBIT2 EffectFlag = "IceBit2"
	EffectFlag_ICEBITFULLSTACK EffectFlag = "IceBitFullStack"
	EffectFlag_FIREWALL1 EffectFlag = "FireWall1"
	EffectFlag_FIREWALL2 EffectFlag = "FireWall2"
	EffectFlag_FIREWALL3 EffectFlag = "FireWall3"
	EffectFlag_FIREWALL4 EffectFlag = "FireWall4"
	EffectFlag_HIGHKICK EffectFlag = "HighKick"
	EffectFlag_ABDOMEN EffectFlag = "Abdomen"
	EffectFlag_SHORTBURST EffectFlag = "ShortBurst"
	EffectFlag_MARTIALFULLHIT EffectFlag = "MartialFullHit"
	EffectFlag_SMASH EffectFlag = "Smash"
	EffectFlag_HOLE1 EffectFlag = "Hole1"
	EffectFlag_HOLE2 EffectFlag = "Hole2"
	EffectFlag_HOLE3 EffectFlag = "Hole3"
	EffectFlag_TARGETHOLE1 EffectFlag = "TargetHole1"
	EffectFlag_TARGETHOLE2 EffectFlag = "TargetHole2"
	EffectFlag_TARGETHOLE3 EffectFlag = "TargetHole3"
	EffectFlag_HORNET EffectFlag = "Hornet"
	EffectFlag_MORNINGGLORY EffectFlag = "MorningGlory"
	EffectFlag_CANNOT_RESURRECT EffectFlag = "cannot-resurrect"
	EffectFlag_ENABLE_GUILD_BATTLE_FIELD EffectFlag = "enable-guild-battle-field"
	EffectFlag_IMMUNE_LINK EffectFlag = "Immune-link"
	EffectFlag_GHOSTX0 EffectFlag = "GhostX0"
	EffectFlag_GHOSTX1 EffectFlag = "GhostX1"
	EffectFlag_GHOSTX2 EffectFlag = "GhostX2"
	EffectFlag_GHOSTX3 EffectFlag = "GhostX3"
	EffectFlag_THORNBUS EffectFlag = "Thornbus"
	EffectFlag_BLOODBURST EffectFlag = "BloodBurst"
	EffectFlag_ADVENTMARK1 EffectFlag = "AdventMark1"
	EffectFlag_ADVENTMARK2 EffectFlag = "AdventMark2"
	EffectFlag_HYPERMOVE EffectFlag = "HyperMove"
	EffectFlag_TALISMAN EffectFlag = "Talisman"
	EffectFlag_SPECTOR01 EffectFlag = "Spector01"
	EffectFlag_SPECTOR02 EffectFlag = "Spector02"
	EffectFlag_SPECTOR03 EffectFlag = "Spector03"
	EffectFlag_PHANTOMSOUL EffectFlag = "Phantomsoul"
	EffectFlag_BLUESKY EffectFlag = "BlueSky"
	EffectFlag_EGOAUTOPARRY EffectFlag = "EgoAutoParry"
	EffectFlag_PIERCE EffectFlag = "Pierce"
	EffectFlag_BURN EffectFlag = "burn"
	EffectFlag_ATTACKGLIDE EffectFlag = "AttackGlide"
	EffectFlag_SECONDGAUGESTOPPED EffectFlag = "SecondGaugeStopped"
	EffectFlag_BIGBOSSJUMP EffectFlag = "BigBossJump"
	EffectFlag_BIGBOSSSTATE_1 EffectFlag = "BigBossState-1"
	EffectFlag_JOBSKILLFLAG_1 EffectFlag = "JobSkillFlag-1"
	EffectFlag_JOBSKILLFLAG_2 EffectFlag = "JobSkillFlag-2"
	EffectFlag_JOBSKILLFLAG_3 EffectFlag = "JobSkillFlag-3"
	EffectFlag_JOBSKILLFLAG_4 EffectFlag = "JobSkillFlag-4"
	EffectFlag_JOBSKILLFLAG_5 EffectFlag = "JobSkillFlag-5"
	EffectFlag_JOBSKILLFLAG_6 EffectFlag = "JobSkillFlag-6"
	EffectFlag_JOBSKILLFLAG_7 EffectFlag = "JobSkillFlag-7"
	EffectFlag_JOBSKILLFLAG_8 EffectFlag = "JobSkillFlag-8"
	EffectFlag_JOBSKILLFLAG_9 EffectFlag = "JobSkillFlag-9"
	EffectFlag_JOBSKILLFLAG_10 EffectFlag = "JobSkillFlag-10"
	EffectFlag_JOBSKILLFLAG_11 EffectFlag = "JobSkillFlag-11"
	EffectFlag_JOBSKILLFLAG_12 EffectFlag = "JobSkillFlag-12"
	EffectFlag_JOBSKILLFLAG_13 EffectFlag = "JobSkillFlag-13"
	EffectFlag_JOBSKILLFLAG_14 EffectFlag = "JobSkillFlag-14"
	EffectFlag_JOBSKILLFLAG_15 EffectFlag = "JobSkillFlag-15"
	EffectFlag_JOBSKILLFLAG_16 EffectFlag = "JobSkillFlag-16"
	EffectFlag_JOBSKILLFLAG_17 EffectFlag = "JobSkillFlag-17"
	EffectFlag_JOBSKILLFLAG_18 EffectFlag = "JobSkillFlag-18"
	EffectFlag_JOBSKILLFLAG_19 EffectFlag = "JobSkillFlag-19"
	EffectFlag_JOBSKILLFLAG_20 EffectFlag = "JobSkillFlag-20"
	EffectFlag_JOBSKILLFLAG_21 EffectFlag = "JobSkillFlag-21"
	EffectFlag_JOBSKILLFLAG_22 EffectFlag = "JobSkillFlag-22"
	EffectFlag_JOBSKILLFLAG_23 EffectFlag = "JobSkillFlag-23"
	EffectFlag_JOBSKILLFLAG_24 EffectFlag = "JobSkillFlag-24"
	EffectFlag_JOBSKILLFLAG_25 EffectFlag = "JobSkillFlag-25"
	EffectFlag_JOBSKILLFLAG_26 EffectFlag = "JobSkillFlag-26"
	EffectFlag_JOBSKILLFLAG_27 EffectFlag = "JobSkillFlag-27"
	EffectFlag_JOBSKILLFLAG_28 EffectFlag = "JobSkillFlag-28"
	EffectFlag_JOBSKILLFLAG_29 EffectFlag = "JobSkillFlag-29"
	EffectFlag_JOBSKILLFLAG_30 EffectFlag = "JobSkillFlag-30"
	EffectFlag_JOBSKILLFLAG_31 EffectFlag = "JobSkillFlag-31"
	EffectFlag_JOBSKILLFLAG_32 EffectFlag = "JobSkillFlag-32"
	EffectFlag_JOBSKILLFLAG_33 EffectFlag = "JobSkillFlag-33"
	EffectFlag_JOBSKILLFLAG_34 EffectFlag = "JobSkillFlag-34"
	EffectFlag_JOBSKILLFLAG_35 EffectFlag = "JobSkillFlag-35"
	EffectFlag_JOBSKILLFLAG_36 EffectFlag = "JobSkillFlag-36"
	EffectFlag_JOBSKILLFLAG_37 EffectFlag = "JobSkillFlag-37"
	EffectFlag_JOBSKILLFLAG_38 EffectFlag = "JobSkillFlag-38"
	EffectFlag_JOBSKILLFLAG_39 EffectFlag = "JobSkillFlag-39"
	EffectFlag_JOBSKILLFLAG_40 EffectFlag = "JobSkillFlag-40"
	EffectFlag_JOBSKILLFLAG_41 EffectFlag = "JobSkillFlag-41"
	EffectFlag_JOBSKILLFLAG_42 EffectFlag = "JobSkillFlag-42"
	EffectFlag_JOBSKILLFLAG_43 EffectFlag = "JobSkillFlag-43"
	EffectFlag_JOBSKILLFLAG_44 EffectFlag = "JobSkillFlag-44"
	EffectFlag_JOBSKILLFLAG_45 EffectFlag = "JobSkillFlag-45"
	EffectFlag_JOBSKILLFLAG_46 EffectFlag = "JobSkillFlag-46"
	EffectFlag_JOBSKILLFLAG_47 EffectFlag = "JobSkillFlag-47"
	EffectFlag_JOBSKILLFLAG_48 EffectFlag = "JobSkillFlag-48"
	EffectFlag_JOBSKILLFLAG_49 EffectFlag = "JobSkillFlag-49"
	EffectFlag_JOBSKILLFLAG_50 EffectFlag = "JobSkillFlag-50"
	EffectFlag_JOBSKILLFLAG_51 EffectFlag = "JobSkillFlag-51"
	EffectFlag_JOBSKILLFLAG_52 EffectFlag = "JobSkillFlag-52"
	EffectFlag_JOBSKILLFLAG_53 EffectFlag = "JobSkillFlag-53"
	EffectFlag_JOBSKILLFLAG_54 EffectFlag = "JobSkillFlag-54"
	EffectFlag_JOBSKILLFLAG_55 EffectFlag = "JobSkillFlag-55"
	EffectFlag_JOBSKILLFLAG_56 EffectFlag = "JobSkillFlag-56"
	EffectFlag_NPC_SKILL_1 EffectFlag = "npc-skill-1"
	EffectFlag_NPC_SKILL_2 EffectFlag = "npc-skill-2"
	EffectFlag_NPC_SKILL_3 EffectFlag = "npc-skill-3"
	EffectFlag_NPC_SKILL_4 EffectFlag = "npc-skill-4"
	EffectFlag_NPC_SKILL_5 EffectFlag = "npc-skill-5"
	EffectFlag_NPC_SKILL_6 EffectFlag = "npc-skill-6"
	EffectFlag_NPC_SKILL_7 EffectFlag = "npc-skill-7"
	EffectFlag_NPC_SKILL_8 EffectFlag = "npc-skill-8"
	EffectFlag_NPC_SKILL_9 EffectFlag = "npc-skill-9"
	EffectFlag_NPC_SKILL_10 EffectFlag = "npc-skill-10"
	EffectFlag_NPC_SKILL_11 EffectFlag = "npc-skill-11"
	EffectFlag_NPC_SKILL_12 EffectFlag = "npc-skill-12"
	EffectFlag_STUN_MISS EffectFlag = "stun-miss"
	EffectFlag_DOWN_MISS EffectFlag = "down-miss"
	EffectFlag_STRUGGLE EffectFlag = "Struggle"
	EffectFlag_BOUTIQUEFREE EffectFlag = "boutiquefree"
	EffectFlag_TUMBLING_BLOCK EffectFlag = "tumbling-block"
	EffectFlag_PEACEAREA EffectFlag = "PeaceArea"
	EffectFlag_PERFECT_DODGED EffectFlag = "perfect-dodged"
	EffectFlag_KNEEL_MISS EffectFlag = "kneel-miss"
	EffectFlag_GLYPH_1 EffectFlag = "glyph-1"
	EffectFlag_GLYPH_2 EffectFlag = "glyph-2"
	EffectFlag_GLYPH_3 EffectFlag = "glyph-3"
	EffectFlag_GLYPH_4 EffectFlag = "glyph-4"
	EffectFlag_GLYPH_5 EffectFlag = "glyph-5"
	EffectFlag_GLYPH_6 EffectFlag = "glyph-6"
	EffectFlag_GLYPH_7 EffectFlag = "glyph-7"
	EffectFlag_GLYPH_8 EffectFlag = "glyph-8"
	EffectFlag_GLYPH_9 EffectFlag = "glyph-9"
	EffectFlag_GLYPH_10 EffectFlag = "glyph-10"
	EffectFlag_GLYPH_11 EffectFlag = "glyph-11"
	EffectFlag_GLYPH_12 EffectFlag = "glyph-12"
	EffectFlag_GLYPH_13 EffectFlag = "glyph-13"
	EffectFlag_GLYPH_14 EffectFlag = "glyph-14"
	EffectFlag_GLYPH_15 EffectFlag = "glyph-15"
	EffectFlag_GLYPH_16 EffectFlag = "glyph-16"
	EffectFlag_GLYPH_17 EffectFlag = "glyph-17"
	EffectFlag_GLYPH_18 EffectFlag = "glyph-18"
	EffectFlag_GLYPH_19 EffectFlag = "glyph-19"
	EffectFlag_GLYPH_20 EffectFlag = "glyph-20"
	EffectFlag_BREAK_1 EffectFlag = "Break-1"
	EffectFlag_BREAK_2 EffectFlag = "Break-2"
	EffectFlag_BREAK_3 EffectFlag = "Break-3"
	EffectFlag_CONDITION_EVENT_1 EffectFlag = "condition-event-1"
	EffectFlag_CONDITION_EVENT_2 EffectFlag = "condition-event-2"
	EffectFlag_CONDITION_EVENT_3 EffectFlag = "condition-event-3"
	EffectFlag_CONDITION_EVENT_4 EffectFlag = "condition-event-4"
	EffectFlag_CONDITION_EVENT_5 EffectFlag = "condition-event-5"
	EffectFlag_CONDITION_EVENT_6 EffectFlag = "condition-event-6"
	EffectFlag_CONDITION_EVENT_7 EffectFlag = "condition-event-7"
	EffectFlag_CONDITION_EVENT_8 EffectFlag = "condition-event-8"
	EffectFlag_CONDITION_EVENT_9 EffectFlag = "condition-event-9"
	EffectFlag_CONDITION_EVENT_10 EffectFlag = "condition-event-10"
	EffectFlag_LINKED EffectFlag = "linked"
)

func (t *EffectFlag) UnmarshalText(text []byte) error {
	*t = EffectFlag(string(text))
	return nil
}


// EffectMaxStackFlag 枚举类型定义
type EffectMaxStackFlag string

const (
	EffectMaxStackFlag_NONE EffectMaxStackFlag = "none"
	EffectMaxStackFlag_STUN EffectMaxStackFlag = "stun"
	EffectMaxStackFlag_AIRDASH EffectMaxStackFlag = "airdash"
	EffectMaxStackFlag_KNOCKBACK EffectMaxStackFlag = "knockback"
	EffectMaxStackFlag_BIND_PHANTOM EffectMaxStackFlag = "bind-phantom"
	EffectMaxStackFlag_LINK EffectMaxStackFlag = "link"
	EffectMaxStackFlag_DETECTION EffectMaxStackFlag = "detection"
	EffectMaxStackFlag_INTERNAL_INJURY EffectMaxStackFlag = "internal-injury"
	EffectMaxStackFlag_IMMEDIATELY_EXEC EffectMaxStackFlag = "immediately-exec"
	EffectMaxStackFlag_CONCENTRATION EffectMaxStackFlag = "concentration"
	EffectMaxStackFlag_INFINITY_SHOT EffectMaxStackFlag = "infinity-shot"
	EffectMaxStackFlag_DOWN EffectMaxStackFlag = "down"
	EffectMaxStackFlag_SWOON EffectMaxStackFlag = "swoon"
	EffectMaxStackFlag_DEFENCE EffectMaxStackFlag = "defence"
	EffectMaxStackFlag_KNEEL EffectMaxStackFlag = "kneel"
	EffectMaxStackFlag_PROVOCATION EffectMaxStackFlag = "provocation"
	EffectMaxStackFlag_MIDAIR_1 EffectMaxStackFlag = "midair-1"
	EffectMaxStackFlag_MIDAIR_2 EffectMaxStackFlag = "midair-2"
	EffectMaxStackFlag_MIDAIR_3 EffectMaxStackFlag = "midair-3"
	EffectMaxStackFlag_FROSTBITE EffectMaxStackFlag = "frostbite"
	EffectMaxStackFlag_MAGNETIC_SEAL EffectMaxStackFlag = "magnetic-seal"
	EffectMaxStackFlag_FAST_FREEZING EffectMaxStackFlag = "fast-freezing"
	EffectMaxStackFlag_RUPTURE EffectMaxStackFlag = "rupture"
	EffectMaxStackFlag_IMPREGNABILITY EffectMaxStackFlag = "impregnability"
	EffectMaxStackFlag_PRICKBLOOD EffectMaxStackFlag = "prickblood"
	EffectMaxStackFlag_WILDFIRE_1 EffectMaxStackFlag = "wildfire-1"
	EffectMaxStackFlag_WILDFIRE_2 EffectMaxStackFlag = "wildfire-2"
	EffectMaxStackFlag_WILDFIRE_3 EffectMaxStackFlag = "wildfire-3"
	EffectMaxStackFlag_HIDE EffectMaxStackFlag = "hide"
	EffectMaxStackFlag_BURROW EffectMaxStackFlag = "burrow"
	EffectMaxStackFlag_SMOKESCREEN EffectMaxStackFlag = "smokescreen"
	EffectMaxStackFlag_EMBERS EffectMaxStackFlag = "embers"
	EffectMaxStackFlag_POISON EffectMaxStackFlag = "poison"
	EffectMaxStackFlag_APPLIED_POISON EffectMaxStackFlag = "applied-poison"
	EffectMaxStackFlag_SPIDER_WEB EffectMaxStackFlag = "spider-web"
	EffectMaxStackFlag_TIME_BOMB EffectMaxStackFlag = "time-bomb"
	EffectMaxStackFlag_DEFENCE_BLOCK EffectMaxStackFlag = "defence-block"
	EffectMaxStackFlag_DASH_BLOCK EffectMaxStackFlag = "dash-block"
	EffectMaxStackFlag_DEXTERITY EffectMaxStackFlag = "dexterity"
	EffectMaxStackFlag_SOULBLADE_1 EffectMaxStackFlag = "soulblade-1"
	EffectMaxStackFlag_SOULBLADE_2 EffectMaxStackFlag = "soulblade-2"
	EffectMaxStackFlag_SOULBLADE_3 EffectMaxStackFlag = "soulblade-3"
	EffectMaxStackFlag_JOINT EffectMaxStackFlag = "joint"
	EffectMaxStackFlag_FLYDRAGON EffectMaxStackFlag = "flydragon"
	EffectMaxStackFlag_LANDDRAGON EffectMaxStackFlag = "landdragon"
	EffectMaxStackFlag_SILVERWEB_1 EffectMaxStackFlag = "silverweb-1"
	EffectMaxStackFlag_SILVERWEB_2 EffectMaxStackFlag = "silverweb-2"
	EffectMaxStackFlag_JUSTGUARD EffectMaxStackFlag = "justguard"
	EffectMaxStackFlag_FORCE_FLAG_1 EffectMaxStackFlag = "force-flag-1"
	EffectMaxStackFlag_FORCE_FLAG_2 EffectMaxStackFlag = "force-flag-2"
	EffectMaxStackFlag_FORCE_FLAG_3 EffectMaxStackFlag = "force-flag-3"
	EffectMaxStackFlag_CATCHSHIELD EffectMaxStackFlag = "catchshield"
	EffectMaxStackFlag_POUNDSHORT EffectMaxStackFlag = "poundshort"
	EffectMaxStackFlag_AXECHOPSHORT EffectMaxStackFlag = "axechopshort"
	EffectMaxStackFlag_SWINGSTRIKESHORT EffectMaxStackFlag = "swingstrikeshort"
	EffectMaxStackFlag_CHILBLAIN EffectMaxStackFlag = "chilblain"
	EffectMaxStackFlag_FRONTDOWN EffectMaxStackFlag = "frontdown"
	EffectMaxStackFlag_BLEEDING EffectMaxStackFlag = "bleeding"
	EffectMaxStackFlag_NPC_STATE_1 EffectMaxStackFlag = "npc-state-1"
	EffectMaxStackFlag_NPC_STATE_2 EffectMaxStackFlag = "npc-state-2"
	EffectMaxStackFlag_NPC_STATE_3 EffectMaxStackFlag = "npc-state-3"
	EffectMaxStackFlag_NPC_STATE_4 EffectMaxStackFlag = "npc-state-4"
	EffectMaxStackFlag_NPC_STATE_5 EffectMaxStackFlag = "npc-state-5"
	EffectMaxStackFlag_NPC_STATE_6 EffectMaxStackFlag = "npc-state-6"
	EffectMaxStackFlag_NPC_STATE_7 EffectMaxStackFlag = "npc-state-7"
	EffectMaxStackFlag_NPC_STATE_8 EffectMaxStackFlag = "npc-state-8"
	EffectMaxStackFlag_HARDWALL_BREAK EffectMaxStackFlag = "hardwall-break"
	EffectMaxStackFlag_REACT_LINK EffectMaxStackFlag = "react-link"
	EffectMaxStackFlag_COUNTER EffectMaxStackFlag = "counter"
	EffectMaxStackFlag_SHADOW EffectMaxStackFlag = "Shadow"
	EffectMaxStackFlag_SHURIKEN EffectMaxStackFlag = "Shuriken"
	EffectMaxStackFlag_INSTANTKICK EffectMaxStackFlag = "Instantkick"
	EffectMaxStackFlag_HYPERKICK EffectMaxStackFlag = "Hyperkick"
	EffectMaxStackFlag_SAVER EffectMaxStackFlag = "Saver"
	EffectMaxStackFlag_HEARTSTAB EffectMaxStackFlag = "HeartStab"
	EffectMaxStackFlag_LEAFDODGE EffectMaxStackFlag = "LeafDodge"
	EffectMaxStackFlag_DRAGONKICK EffectMaxStackFlag = "DragonKick"
	EffectMaxStackFlag_BURSTBLOW EffectMaxStackFlag = "BurstBlow"
	EffectMaxStackFlag_BLOOD EffectMaxStackFlag = "Blood"
	EffectMaxStackFlag_BLOODFULLSTACK EffectMaxStackFlag = "BloodFullStack"
	EffectMaxStackFlag_POISON2 EffectMaxStackFlag = "Poison2"
	EffectMaxStackFlag_POISON2FULLSTACK EffectMaxStackFlag = "Poison2FullStack"
	EffectMaxStackFlag_TANKINGDRAIN EffectMaxStackFlag = "TankingDrain"
	EffectMaxStackFlag_EMBERFULLSTACK EffectMaxStackFlag = "EmberFullStack"
	EffectMaxStackFlag_POISONFULLSTACK EffectMaxStackFlag = "PoisonFullStack"
	EffectMaxStackFlag_FIREBIT EffectMaxStackFlag = "FireBit"
	EffectMaxStackFlag_FIREBITFULLSTACK EffectMaxStackFlag = "FireBitFullStack"
	EffectMaxStackFlag_ICEBIT EffectMaxStackFlag = "IceBit"
	EffectMaxStackFlag_HOLE EffectMaxStackFlag = "Hole"
	EffectMaxStackFlag_HOLEFULLSTACK EffectMaxStackFlag = "HoleFullStack"
	EffectMaxStackFlag_BUBBLE EffectMaxStackFlag = "Bubble"
	EffectMaxStackFlag_SWALLOW EffectMaxStackFlag = "Swallow"
	EffectMaxStackFlag_FIREBIT2 EffectMaxStackFlag = "FireBit2"
	EffectMaxStackFlag_ICEBIT2 EffectMaxStackFlag = "IceBit2"
	EffectMaxStackFlag_ICEBITFULLSTACK EffectMaxStackFlag = "IceBitFullStack"
	EffectMaxStackFlag_FIREWALL1 EffectMaxStackFlag = "FireWall1"
	EffectMaxStackFlag_FIREWALL2 EffectMaxStackFlag = "FireWall2"
	EffectMaxStackFlag_FIREWALL3 EffectMaxStackFlag = "FireWall3"
	EffectMaxStackFlag_FIREWALL4 EffectMaxStackFlag = "FireWall4"
	EffectMaxStackFlag_HIGHKICK EffectMaxStackFlag = "HighKick"
	EffectMaxStackFlag_ABDOMEN EffectMaxStackFlag = "Abdomen"
	EffectMaxStackFlag_SHORTBURST EffectMaxStackFlag = "ShortBurst"
	EffectMaxStackFlag_MARTIALFULLHIT EffectMaxStackFlag = "MartialFullHit"
	EffectMaxStackFlag_SMASH EffectMaxStackFlag = "Smash"
	EffectMaxStackFlag_HOLE1 EffectMaxStackFlag = "Hole1"
	EffectMaxStackFlag_HOLE2 EffectMaxStackFlag = "Hole2"
	EffectMaxStackFlag_HOLE3 EffectMaxStackFlag = "Hole3"
	EffectMaxStackFlag_TARGETHOLE1 EffectMaxStackFlag = "TargetHole1"
	EffectMaxStackFlag_TARGETHOLE2 EffectMaxStackFlag = "TargetHole2"
	EffectMaxStackFlag_TARGETHOLE3 EffectMaxStackFlag = "TargetHole3"
	EffectMaxStackFlag_HORNET EffectMaxStackFlag = "Hornet"
	EffectMaxStackFlag_MORNINGGLORY EffectMaxStackFlag = "MorningGlory"
	EffectMaxStackFlag_CANNOT_RESURRECT EffectMaxStackFlag = "cannot-resurrect"
	EffectMaxStackFlag_ENABLE_GUILD_BATTLE_FIELD EffectMaxStackFlag = "enable-guild-battle-field"
	EffectMaxStackFlag_IMMUNE_LINK EffectMaxStackFlag = "Immune-link"
	EffectMaxStackFlag_GHOSTX0 EffectMaxStackFlag = "GhostX0"
	EffectMaxStackFlag_GHOSTX1 EffectMaxStackFlag = "GhostX1"
	EffectMaxStackFlag_GHOSTX2 EffectMaxStackFlag = "GhostX2"
	EffectMaxStackFlag_GHOSTX3 EffectMaxStackFlag = "GhostX3"
	EffectMaxStackFlag_THORNBUS EffectMaxStackFlag = "Thornbus"
	EffectMaxStackFlag_BLOODBURST EffectMaxStackFlag = "BloodBurst"
	EffectMaxStackFlag_ADVENTMARK1 EffectMaxStackFlag = "AdventMark1"
	EffectMaxStackFlag_ADVENTMARK2 EffectMaxStackFlag = "AdventMark2"
	EffectMaxStackFlag_HYPERMOVE EffectMaxStackFlag = "HyperMove"
	EffectMaxStackFlag_TALISMAN EffectMaxStackFlag = "Talisman"
	EffectMaxStackFlag_SPECTOR01 EffectMaxStackFlag = "Spector01"
	EffectMaxStackFlag_SPECTOR02 EffectMaxStackFlag = "Spector02"
	EffectMaxStackFlag_SPECTOR03 EffectMaxStackFlag = "Spector03"
	EffectMaxStackFlag_PHANTOMSOUL EffectMaxStackFlag = "Phantomsoul"
	EffectMaxStackFlag_BLUESKY EffectMaxStackFlag = "BlueSky"
	EffectMaxStackFlag_EGOAUTOPARRY EffectMaxStackFlag = "EgoAutoParry"
	EffectMaxStackFlag_PIERCE EffectMaxStackFlag = "Pierce"
	EffectMaxStackFlag_BURN EffectMaxStackFlag = "burn"
	EffectMaxStackFlag_ATTACKGLIDE EffectMaxStackFlag = "AttackGlide"
	EffectMaxStackFlag_SECONDGAUGESTOPPED EffectMaxStackFlag = "SecondGaugeStopped"
	EffectMaxStackFlag_BIGBOSSJUMP EffectMaxStackFlag = "BigBossJump"
	EffectMaxStackFlag_BIGBOSSSTATE_1 EffectMaxStackFlag = "BigBossState-1"
	EffectMaxStackFlag_JOBSKILLFLAG_1 EffectMaxStackFlag = "JobSkillFlag-1"
	EffectMaxStackFlag_JOBSKILLFLAG_2 EffectMaxStackFlag = "JobSkillFlag-2"
	EffectMaxStackFlag_JOBSKILLFLAG_3 EffectMaxStackFlag = "JobSkillFlag-3"
	EffectMaxStackFlag_JOBSKILLFLAG_4 EffectMaxStackFlag = "JobSkillFlag-4"
	EffectMaxStackFlag_JOBSKILLFLAG_5 EffectMaxStackFlag = "JobSkillFlag-5"
	EffectMaxStackFlag_JOBSKILLFLAG_6 EffectMaxStackFlag = "JobSkillFlag-6"
	EffectMaxStackFlag_JOBSKILLFLAG_7 EffectMaxStackFlag = "JobSkillFlag-7"
	EffectMaxStackFlag_JOBSKILLFLAG_8 EffectMaxStackFlag = "JobSkillFlag-8"
	EffectMaxStackFlag_JOBSKILLFLAG_9 EffectMaxStackFlag = "JobSkillFlag-9"
	EffectMaxStackFlag_JOBSKILLFLAG_10 EffectMaxStackFlag = "JobSkillFlag-10"
	EffectMaxStackFlag_JOBSKILLFLAG_11 EffectMaxStackFlag = "JobSkillFlag-11"
	EffectMaxStackFlag_JOBSKILLFLAG_12 EffectMaxStackFlag = "JobSkillFlag-12"
	EffectMaxStackFlag_JOBSKILLFLAG_13 EffectMaxStackFlag = "JobSkillFlag-13"
	EffectMaxStackFlag_JOBSKILLFLAG_14 EffectMaxStackFlag = "JobSkillFlag-14"
	EffectMaxStackFlag_JOBSKILLFLAG_15 EffectMaxStackFlag = "JobSkillFlag-15"
	EffectMaxStackFlag_JOBSKILLFLAG_16 EffectMaxStackFlag = "JobSkillFlag-16"
	EffectMaxStackFlag_JOBSKILLFLAG_17 EffectMaxStackFlag = "JobSkillFlag-17"
	EffectMaxStackFlag_JOBSKILLFLAG_18 EffectMaxStackFlag = "JobSkillFlag-18"
	EffectMaxStackFlag_JOBSKILLFLAG_19 EffectMaxStackFlag = "JobSkillFlag-19"
	EffectMaxStackFlag_JOBSKILLFLAG_20 EffectMaxStackFlag = "JobSkillFlag-20"
	EffectMaxStackFlag_JOBSKILLFLAG_21 EffectMaxStackFlag = "JobSkillFlag-21"
	EffectMaxStackFlag_JOBSKILLFLAG_22 EffectMaxStackFlag = "JobSkillFlag-22"
	EffectMaxStackFlag_JOBSKILLFLAG_23 EffectMaxStackFlag = "JobSkillFlag-23"
	EffectMaxStackFlag_JOBSKILLFLAG_24 EffectMaxStackFlag = "JobSkillFlag-24"
	EffectMaxStackFlag_JOBSKILLFLAG_25 EffectMaxStackFlag = "JobSkillFlag-25"
	EffectMaxStackFlag_JOBSKILLFLAG_26 EffectMaxStackFlag = "JobSkillFlag-26"
	EffectMaxStackFlag_JOBSKILLFLAG_27 EffectMaxStackFlag = "JobSkillFlag-27"
	EffectMaxStackFlag_JOBSKILLFLAG_28 EffectMaxStackFlag = "JobSkillFlag-28"
	EffectMaxStackFlag_JOBSKILLFLAG_29 EffectMaxStackFlag = "JobSkillFlag-29"
	EffectMaxStackFlag_JOBSKILLFLAG_30 EffectMaxStackFlag = "JobSkillFlag-30"
	EffectMaxStackFlag_JOBSKILLFLAG_31 EffectMaxStackFlag = "JobSkillFlag-31"
	EffectMaxStackFlag_JOBSKILLFLAG_32 EffectMaxStackFlag = "JobSkillFlag-32"
	EffectMaxStackFlag_JOBSKILLFLAG_33 EffectMaxStackFlag = "JobSkillFlag-33"
	EffectMaxStackFlag_JOBSKILLFLAG_34 EffectMaxStackFlag = "JobSkillFlag-34"
	EffectMaxStackFlag_JOBSKILLFLAG_35 EffectMaxStackFlag = "JobSkillFlag-35"
	EffectMaxStackFlag_JOBSKILLFLAG_36 EffectMaxStackFlag = "JobSkillFlag-36"
	EffectMaxStackFlag_JOBSKILLFLAG_37 EffectMaxStackFlag = "JobSkillFlag-37"
	EffectMaxStackFlag_JOBSKILLFLAG_38 EffectMaxStackFlag = "JobSkillFlag-38"
	EffectMaxStackFlag_JOBSKILLFLAG_39 EffectMaxStackFlag = "JobSkillFlag-39"
	EffectMaxStackFlag_JOBSKILLFLAG_40 EffectMaxStackFlag = "JobSkillFlag-40"
	EffectMaxStackFlag_JOBSKILLFLAG_41 EffectMaxStackFlag = "JobSkillFlag-41"
	EffectMaxStackFlag_JOBSKILLFLAG_42 EffectMaxStackFlag = "JobSkillFlag-42"
	EffectMaxStackFlag_JOBSKILLFLAG_43 EffectMaxStackFlag = "JobSkillFlag-43"
	EffectMaxStackFlag_JOBSKILLFLAG_44 EffectMaxStackFlag = "JobSkillFlag-44"
	EffectMaxStackFlag_JOBSKILLFLAG_45 EffectMaxStackFlag = "JobSkillFlag-45"
	EffectMaxStackFlag_JOBSKILLFLAG_46 EffectMaxStackFlag = "JobSkillFlag-46"
	EffectMaxStackFlag_JOBSKILLFLAG_47 EffectMaxStackFlag = "JobSkillFlag-47"
	EffectMaxStackFlag_JOBSKILLFLAG_48 EffectMaxStackFlag = "JobSkillFlag-48"
	EffectMaxStackFlag_JOBSKILLFLAG_49 EffectMaxStackFlag = "JobSkillFlag-49"
	EffectMaxStackFlag_JOBSKILLFLAG_50 EffectMaxStackFlag = "JobSkillFlag-50"
	EffectMaxStackFlag_JOBSKILLFLAG_51 EffectMaxStackFlag = "JobSkillFlag-51"
	EffectMaxStackFlag_JOBSKILLFLAG_52 EffectMaxStackFlag = "JobSkillFlag-52"
	EffectMaxStackFlag_JOBSKILLFLAG_53 EffectMaxStackFlag = "JobSkillFlag-53"
	EffectMaxStackFlag_JOBSKILLFLAG_54 EffectMaxStackFlag = "JobSkillFlag-54"
	EffectMaxStackFlag_JOBSKILLFLAG_55 EffectMaxStackFlag = "JobSkillFlag-55"
	EffectMaxStackFlag_JOBSKILLFLAG_56 EffectMaxStackFlag = "JobSkillFlag-56"
	EffectMaxStackFlag_NPC_SKILL_1 EffectMaxStackFlag = "npc-skill-1"
	EffectMaxStackFlag_NPC_SKILL_2 EffectMaxStackFlag = "npc-skill-2"
	EffectMaxStackFlag_NPC_SKILL_3 EffectMaxStackFlag = "npc-skill-3"
	EffectMaxStackFlag_NPC_SKILL_4 EffectMaxStackFlag = "npc-skill-4"
	EffectMaxStackFlag_NPC_SKILL_5 EffectMaxStackFlag = "npc-skill-5"
	EffectMaxStackFlag_NPC_SKILL_6 EffectMaxStackFlag = "npc-skill-6"
	EffectMaxStackFlag_NPC_SKILL_7 EffectMaxStackFlag = "npc-skill-7"
	EffectMaxStackFlag_NPC_SKILL_8 EffectMaxStackFlag = "npc-skill-8"
	EffectMaxStackFlag_NPC_SKILL_9 EffectMaxStackFlag = "npc-skill-9"
	EffectMaxStackFlag_NPC_SKILL_10 EffectMaxStackFlag = "npc-skill-10"
	EffectMaxStackFlag_NPC_SKILL_11 EffectMaxStackFlag = "npc-skill-11"
	EffectMaxStackFlag_NPC_SKILL_12 EffectMaxStackFlag = "npc-skill-12"
	EffectMaxStackFlag_STUN_MISS EffectMaxStackFlag = "stun-miss"
	EffectMaxStackFlag_DOWN_MISS EffectMaxStackFlag = "down-miss"
	EffectMaxStackFlag_STRUGGLE EffectMaxStackFlag = "Struggle"
	EffectMaxStackFlag_BOUTIQUEFREE EffectMaxStackFlag = "boutiquefree"
	EffectMaxStackFlag_TUMBLING_BLOCK EffectMaxStackFlag = "tumbling-block"
	EffectMaxStackFlag_PEACEAREA EffectMaxStackFlag = "PeaceArea"
	EffectMaxStackFlag_PERFECT_DODGED EffectMaxStackFlag = "perfect-dodged"
	EffectMaxStackFlag_KNEEL_MISS EffectMaxStackFlag = "kneel-miss"
	EffectMaxStackFlag_GLYPH_1 EffectMaxStackFlag = "glyph-1"
	EffectMaxStackFlag_GLYPH_2 EffectMaxStackFlag = "glyph-2"
	EffectMaxStackFlag_GLYPH_3 EffectMaxStackFlag = "glyph-3"
	EffectMaxStackFlag_GLYPH_4 EffectMaxStackFlag = "glyph-4"
	EffectMaxStackFlag_GLYPH_5 EffectMaxStackFlag = "glyph-5"
	EffectMaxStackFlag_GLYPH_6 EffectMaxStackFlag = "glyph-6"
	EffectMaxStackFlag_GLYPH_7 EffectMaxStackFlag = "glyph-7"
	EffectMaxStackFlag_GLYPH_8 EffectMaxStackFlag = "glyph-8"
	EffectMaxStackFlag_GLYPH_9 EffectMaxStackFlag = "glyph-9"
	EffectMaxStackFlag_GLYPH_10 EffectMaxStackFlag = "glyph-10"
	EffectMaxStackFlag_GLYPH_11 EffectMaxStackFlag = "glyph-11"
	EffectMaxStackFlag_GLYPH_12 EffectMaxStackFlag = "glyph-12"
	EffectMaxStackFlag_GLYPH_13 EffectMaxStackFlag = "glyph-13"
	EffectMaxStackFlag_GLYPH_14 EffectMaxStackFlag = "glyph-14"
	EffectMaxStackFlag_GLYPH_15 EffectMaxStackFlag = "glyph-15"
	EffectMaxStackFlag_GLYPH_16 EffectMaxStackFlag = "glyph-16"
	EffectMaxStackFlag_GLYPH_17 EffectMaxStackFlag = "glyph-17"
	EffectMaxStackFlag_GLYPH_18 EffectMaxStackFlag = "glyph-18"
	EffectMaxStackFlag_GLYPH_19 EffectMaxStackFlag = "glyph-19"
	EffectMaxStackFlag_GLYPH_20 EffectMaxStackFlag = "glyph-20"
	EffectMaxStackFlag_BREAK_1 EffectMaxStackFlag = "Break-1"
	EffectMaxStackFlag_BREAK_2 EffectMaxStackFlag = "Break-2"
	EffectMaxStackFlag_BREAK_3 EffectMaxStackFlag = "Break-3"
	EffectMaxStackFlag_CONDITION_EVENT_1 EffectMaxStackFlag = "condition-event-1"
	EffectMaxStackFlag_CONDITION_EVENT_2 EffectMaxStackFlag = "condition-event-2"
	EffectMaxStackFlag_CONDITION_EVENT_3 EffectMaxStackFlag = "condition-event-3"
	EffectMaxStackFlag_CONDITION_EVENT_4 EffectMaxStackFlag = "condition-event-4"
	EffectMaxStackFlag_CONDITION_EVENT_5 EffectMaxStackFlag = "condition-event-5"
	EffectMaxStackFlag_CONDITION_EVENT_6 EffectMaxStackFlag = "condition-event-6"
	EffectMaxStackFlag_CONDITION_EVENT_7 EffectMaxStackFlag = "condition-event-7"
	EffectMaxStackFlag_CONDITION_EVENT_8 EffectMaxStackFlag = "condition-event-8"
	EffectMaxStackFlag_CONDITION_EVENT_9 EffectMaxStackFlag = "condition-event-9"
	EffectMaxStackFlag_CONDITION_EVENT_10 EffectMaxStackFlag = "condition-event-10"
	EffectMaxStackFlag_LINKED EffectMaxStackFlag = "linked"
)

func (t *EffectMaxStackFlag) UnmarshalText(text []byte) error {
	*t = EffectMaxStackFlag(string(text))
	return nil
}


// EffectFunction 枚举类型定义
type EffectFunction string

const (
	EffectFunction_NONE EffectFunction = "none"
	EffectFunction_BLOCK_MOVE EffectFunction = "block-move"
	EffectFunction_BLOCK_ROTATE EffectFunction = "block-rotate"
	EffectFunction_BLOCK_SKILL EffectFunction = "block-skill"
	EffectFunction_BLOCK_PHYSICAL_SKILL EffectFunction = "block-physical-skill"
	EffectFunction_BLOCK_FORCE_SKILL EffectFunction = "block-force-skill"
	EffectFunction_IMMUNE_DAMAGE EffectFunction = "immune-damage"
	EffectFunction_IMMUNE_DEATH EffectFunction = "immune-death"
	EffectFunction_IMMUNE_DEBUFF EffectFunction = "immune-debuff"
	EffectFunction_IMMUNE_CASTING_DELAY EffectFunction = "immune-casting-delay"
	EffectFunction_BLOCK_DODGE EffectFunction = "block-dodge"
	EffectFunction_BLOCK_BOUNCE EffectFunction = "block-bounce"
	EffectFunction_BLOCK_PARRY EffectFunction = "block-parry"
	EffectFunction_BLOCK_PERFECT_PARRY EffectFunction = "block-perfect-parry"
	EffectFunction_BLOCK_JUMP EffectFunction = "block-jump"
	EffectFunction_BLOCK_HYPER EffectFunction = "block-hyper"
	EffectFunction_FRONT_PERFECT_PARRY EffectFunction = "front-perfect-parry"
	EffectFunction_BACK_PERFECT_PARRY EffectFunction = "back-perfect-parry"
	EffectFunction_FRONT_BOUNCE EffectFunction = "front-bounce"
	EffectFunction_BACK_BOUNCE EffectFunction = "back-bounce"
)

func (t *EffectFunction) UnmarshalText(text []byte) error {
	*t = EffectFunction(string(text))
	return nil
}


// EffectDetachSlot 枚举类型定义
type EffectDetachSlot string

const (
	EffectDetachSlot_NONE EffectDetachSlot = "none"
	EffectDetachSlot_OTHER EffectDetachSlot = "other"
	EffectDetachSlot_ATTACK_HIT EffectDetachSlot = "attack-hit"
	EffectDetachSlot_ATTACK_MISS EffectDetachSlot = "attack-miss"
	EffectDetachSlot_ATTACK_DODGE EffectDetachSlot = "attack-dodge"
	EffectDetachSlot_ATTACK_PARRY EffectDetachSlot = "attack-parry"
	EffectDetachSlot_ATTACK_PERFECT_PARRY EffectDetachSlot = "attack-perfect-parry"
	EffectDetachSlot_ATTACK_BOUNCE EffectDetachSlot = "attack-bounce"
	EffectDetachSlot_ATTACK_CRITICAL EffectDetachSlot = "attack-critical"
	EffectDetachSlot_ATTACK_COUNTER EffectDetachSlot = "attack-counter"
	EffectDetachSlot_ATTACKED_HIT EffectDetachSlot = "attacked-hit"
	EffectDetachSlot_ATTACKED_MISS EffectDetachSlot = "attacked-miss"
	EffectDetachSlot_ATTACKED_DODGE EffectDetachSlot = "attacked-dodge"
	EffectDetachSlot_ATTACKED_PARRY EffectDetachSlot = "attacked-parry"
	EffectDetachSlot_ATTACKED_PERFECT_PARRY EffectDetachSlot = "attacked-perfect-parry"
	EffectDetachSlot_ATTACKED_BOUNCE EffectDetachSlot = "attacked-bounce"
	EffectDetachSlot_ATTACKED_CRITICAL EffectDetachSlot = "attacked-critical"
	EffectDetachSlot_ATTACKED_COUNTER EffectDetachSlot = "attacked-counter"
	EffectDetachSlot_CASTING_START EffectDetachSlot = "casting-start"
	EffectDetachSlot_CASTING_END EffectDetachSlot = "casting-end"
	EffectDetachSlot_ATTACK_PERFECT_DODGE EffectDetachSlot = "attack-perfect-dodge"
	EffectDetachSlot_ATTACKED_PERFECT_DODGE EffectDetachSlot = "attacked-perfect-dodge"
)

func (t *EffectDetachSlot) UnmarshalText(text []byte) error {
	*t = EffectDetachSlot(string(text))
	return nil
}


// EffectInhalationLinker 枚举类型定义
type EffectInhalationLinker string

const (
	EffectInhalationLinker_ATTACH EffectInhalationLinker = "attach"
	EffectInhalationLinker_NOT_ATTACH EffectInhalationLinker = "not-attach"
	EffectInhalationLinker_DISPEL EffectInhalationLinker = "dispel"
)

func (t *EffectInhalationLinker) UnmarshalText(text []byte) error {
	*t = EffectInhalationLinker(string(text))
	return nil
}


// EffectInhalationLinked 枚举类型定义
type EffectInhalationLinked string

const (
	EffectInhalationLinked_ATTACH EffectInhalationLinked = "attach"
	EffectInhalationLinked_NOT_ATTACH EffectInhalationLinked = "not-attach"
	EffectInhalationLinked_DISPEL EffectInhalationLinked = "dispel"
)

func (t *EffectInhalationLinked) UnmarshalText(text []byte) error {
	*t = EffectInhalationLinked(string(text))
	return nil
}


// EffectMountLinker 枚举类型定义
type EffectMountLinker string

const (
	EffectMountLinker_ATTACH EffectMountLinker = "attach"
	EffectMountLinker_NOT_ATTACH EffectMountLinker = "not-attach"
	EffectMountLinker_DISPEL EffectMountLinker = "dispel"
)

func (t *EffectMountLinker) UnmarshalText(text []byte) error {
	*t = EffectMountLinker(string(text))
	return nil
}


// EffectMountLinked 枚举类型定义
type EffectMountLinked string

const (
	EffectMountLinked_ATTACH EffectMountLinked = "attach"
	EffectMountLinked_NOT_ATTACH EffectMountLinked = "not-attach"
	EffectMountLinked_DISPEL EffectMountLinked = "dispel"
)

func (t *EffectMountLinked) UnmarshalText(text []byte) error {
	*t = EffectMountLinked(string(text))
	return nil
}


// EffectCatchLinker 枚举类型定义
type EffectCatchLinker string

const (
	EffectCatchLinker_ATTACH EffectCatchLinker = "attach"
	EffectCatchLinker_NOT_ATTACH EffectCatchLinker = "not-attach"
	EffectCatchLinker_DISPEL EffectCatchLinker = "dispel"
)

func (t *EffectCatchLinker) UnmarshalText(text []byte) error {
	*t = EffectCatchLinker(string(text))
	return nil
}


// EffectCatchLinked 枚举类型定义
type EffectCatchLinked string

const (
	EffectCatchLinked_ATTACH EffectCatchLinked = "attach"
	EffectCatchLinked_NOT_ATTACH EffectCatchLinked = "not-attach"
	EffectCatchLinked_DISPEL EffectCatchLinked = "dispel"
)

func (t *EffectCatchLinked) UnmarshalText(text []byte) error {
	*t = EffectCatchLinked(string(text))
	return nil
}


// EffectEventEffectTarget 枚举类型定义
type EffectEventEffectTarget string

const (
	EffectEventEffectTarget_NONE EffectEventEffectTarget = "none"
	EffectEventEffectTarget_EFFECT_OWNER EffectEventEffectTarget = "effect-owner"
	EffectEventEffectTarget_EFFECT_EVENTER EffectEventEffectTarget = "effect-eventer"
	EffectEventEffectTarget_EFFECT_GIVER EffectEventEffectTarget = "effect-giver"
	EffectEventEffectTarget_SKILL_TARGET EffectEventEffectTarget = "skill-target"
)

func (t *EffectEventEffectTarget) UnmarshalText(text []byte) error {
	*t = EffectEventEffectTarget(string(text))
	return nil
}


// EffectSecondSlotEventEffectTarget 枚举类型定义
type EffectSecondSlotEventEffectTarget string

const (
	EffectSecondSlotEventEffectTarget_NONE EffectSecondSlotEventEffectTarget = "none"
	EffectSecondSlotEventEffectTarget_EFFECT_OWNER EffectSecondSlotEventEffectTarget = "effect-owner"
	EffectSecondSlotEventEffectTarget_EFFECT_EVENTER EffectSecondSlotEventEffectTarget = "effect-eventer"
	EffectSecondSlotEventEffectTarget_EFFECT_GIVER EffectSecondSlotEventEffectTarget = "effect-giver"
	EffectSecondSlotEventEffectTarget_SKILL_TARGET EffectSecondSlotEventEffectTarget = "skill-target"
)

func (t *EffectSecondSlotEventEffectTarget) UnmarshalText(text []byte) error {
	*t = EffectSecondSlotEventEffectTarget(string(text))
	return nil
}


// EffectThirdSlotEventEffectTarget 枚举类型定义
type EffectThirdSlotEventEffectTarget string

const (
	EffectThirdSlotEventEffectTarget_NONE EffectThirdSlotEventEffectTarget = "none"
	EffectThirdSlotEventEffectTarget_EFFECT_OWNER EffectThirdSlotEventEffectTarget = "effect-owner"
	EffectThirdSlotEventEffectTarget_EFFECT_EVENTER EffectThirdSlotEventEffectTarget = "effect-eventer"
	EffectThirdSlotEventEffectTarget_EFFECT_GIVER EffectThirdSlotEventEffectTarget = "effect-giver"
	EffectThirdSlotEventEffectTarget_SKILL_TARGET EffectThirdSlotEventEffectTarget = "skill-target"
)

func (t *EffectThirdSlotEventEffectTarget) UnmarshalText(text []byte) error {
	*t = EffectThirdSlotEventEffectTarget(string(text))
	return nil
}


// EffectFourthSlotEventEffectTarget 枚举类型定义
type EffectFourthSlotEventEffectTarget string

const (
	EffectFourthSlotEventEffectTarget_NONE EffectFourthSlotEventEffectTarget = "none"
	EffectFourthSlotEventEffectTarget_EFFECT_OWNER EffectFourthSlotEventEffectTarget = "effect-owner"
	EffectFourthSlotEventEffectTarget_EFFECT_EVENTER EffectFourthSlotEventEffectTarget = "effect-eventer"
	EffectFourthSlotEventEffectTarget_EFFECT_GIVER EffectFourthSlotEventEffectTarget = "effect-giver"
	EffectFourthSlotEventEffectTarget_SKILL_TARGET EffectFourthSlotEventEffectTarget = "skill-target"
)

func (t *EffectFourthSlotEventEffectTarget) UnmarshalText(text []byte) error {
	*t = EffectFourthSlotEventEffectTarget(string(text))
	return nil
}


// EffectModifyAbility 枚举类型定义
type EffectModifyAbility string

const (
	EffectModifyAbility_CREATURE_FIELD_NONE EffectModifyAbility = "creature_field_none"
	EffectModifyAbility_WORLD_ID EffectModifyAbility = "world-id"
	EffectModifyAbility_RACE EffectModifyAbility = "race"
	EffectModifyAbility_SEX EffectModifyAbility = "sex"
	EffectModifyAbility_JOB EffectModifyAbility = "job"
	EffectModifyAbility_JOB_SPECIALIZATION EffectModifyAbility = "job-specialization"
	EffectModifyAbility_APPEARANCE1 EffectModifyAbility = "appearance1"
	EffectModifyAbility_APPEARANCE2 EffectModifyAbility = "appearance2"
	EffectModifyAbility_APPEARANCE3 EffectModifyAbility = "appearance3"
	EffectModifyAbility_APPEARANCE4 EffectModifyAbility = "appearance4"
	EffectModifyAbility_APPEARANCE5 EffectModifyAbility = "appearance5"
	EffectModifyAbility_APPEARANCE6 EffectModifyAbility = "appearance6"
	EffectModifyAbility_APPEARANCE7 EffectModifyAbility = "appearance7"
	EffectModifyAbility_APPEARANCE8 EffectModifyAbility = "appearance8"
	EffectModifyAbility_APPEARANCE9 EffectModifyAbility = "appearance9"
	EffectModifyAbility_APPEARANCE10 EffectModifyAbility = "appearance10"
	EffectModifyAbility_APPEARANCE11 EffectModifyAbility = "appearance11"
	EffectModifyAbility_APPEARANCE12 EffectModifyAbility = "appearance12"
	EffectModifyAbility_APPEARANCE13 EffectModifyAbility = "appearance13"
	EffectModifyAbility_APPEARANCE14 EffectModifyAbility = "appearance14"
	EffectModifyAbility_APPEARANCE15 EffectModifyAbility = "appearance15"
	EffectModifyAbility_APPEARANCE16 EffectModifyAbility = "appearance16"
	EffectModifyAbility_APPEARANCE17 EffectModifyAbility = "appearance17"
	EffectModifyAbility_APPEARANCE18 EffectModifyAbility = "appearance18"
	EffectModifyAbility_APPEARANCE19 EffectModifyAbility = "appearance19"
	EffectModifyAbility_APPEARANCE20 EffectModifyAbility = "appearance20"
	EffectModifyAbility_APPEARANCE21 EffectModifyAbility = "appearance21"
	EffectModifyAbility_APPEARANCE22 EffectModifyAbility = "appearance22"
	EffectModifyAbility_APPEARANCE23 EffectModifyAbility = "appearance23"
	EffectModifyAbility_APPEARANCE24 EffectModifyAbility = "appearance24"
	EffectModifyAbility_APPEARANCE25 EffectModifyAbility = "appearance25"
	EffectModifyAbility_APPEARANCE26 EffectModifyAbility = "appearance26"
	EffectModifyAbility_APPEARANCE27 EffectModifyAbility = "appearance27"
	EffectModifyAbility_APPEARANCE28 EffectModifyAbility = "appearance28"
	EffectModifyAbility_APPEARANCE29 EffectModifyAbility = "appearance29"
	EffectModifyAbility_APPEARANCE30 EffectModifyAbility = "appearance30"
	EffectModifyAbility_APPEARANCE31 EffectModifyAbility = "appearance31"
	EffectModifyAbility_APPEARANCE32 EffectModifyAbility = "appearance32"
	EffectModifyAbility_APPEARANCE33 EffectModifyAbility = "appearance33"
	EffectModifyAbility_APPEARANCE34 EffectModifyAbility = "appearance34"
	EffectModifyAbility_APPEARANCE35 EffectModifyAbility = "appearance35"
	EffectModifyAbility_APPEARANCE36 EffectModifyAbility = "appearance36"
	EffectModifyAbility_APPEARANCE37 EffectModifyAbility = "appearance37"
	EffectModifyAbility_APPEARANCE38 EffectModifyAbility = "appearance38"
	EffectModifyAbility_APPEARANCE39 EffectModifyAbility = "appearance39"
	EffectModifyAbility_APPEARANCE40 EffectModifyAbility = "appearance40"
	EffectModifyAbility_APPEARANCE41 EffectModifyAbility = "appearance41"
	EffectModifyAbility_APPEARANCE42 EffectModifyAbility = "appearance42"
	EffectModifyAbility_APPEARANCE43 EffectModifyAbility = "appearance43"
	EffectModifyAbility_APPEARANCE44 EffectModifyAbility = "appearance44"
	EffectModifyAbility_APPEARANCE45 EffectModifyAbility = "appearance45"
	EffectModifyAbility_APPEARANCE46 EffectModifyAbility = "appearance46"
	EffectModifyAbility_APPEARANCE47 EffectModifyAbility = "appearance47"
	EffectModifyAbility_APPEARANCE48 EffectModifyAbility = "appearance48"
	EffectModifyAbility_APPEARANCE49 EffectModifyAbility = "appearance49"
	EffectModifyAbility_APPEARANCE50 EffectModifyAbility = "appearance50"
	EffectModifyAbility_APPEARANCE51 EffectModifyAbility = "appearance51"
	EffectModifyAbility_APPEARANCE52 EffectModifyAbility = "appearance52"
	EffectModifyAbility_APPEARANCE53 EffectModifyAbility = "appearance53"
	EffectModifyAbility_APPEARANCE54 EffectModifyAbility = "appearance54"
	EffectModifyAbility_APPEARANCE55 EffectModifyAbility = "appearance55"
	EffectModifyAbility_APPEARANCE56 EffectModifyAbility = "appearance56"
	EffectModifyAbility_APPEARANCE57 EffectModifyAbility = "appearance57"
	EffectModifyAbility_APPEARANCE58 EffectModifyAbility = "appearance58"
	EffectModifyAbility_APPEARANCE59 EffectModifyAbility = "appearance59"
	EffectModifyAbility_APPEARANCE60 EffectModifyAbility = "appearance60"
	EffectModifyAbility_APPEARANCE61 EffectModifyAbility = "appearance61"
	EffectModifyAbility_APPEARANCE62 EffectModifyAbility = "appearance62"
	EffectModifyAbility_APPEARANCE63 EffectModifyAbility = "appearance63"
	EffectModifyAbility_APPEARANCE64 EffectModifyAbility = "appearance64"
	EffectModifyAbility_APPEARANCE65 EffectModifyAbility = "appearance65"
	EffectModifyAbility_APPEARANCE66 EffectModifyAbility = "appearance66"
	EffectModifyAbility_APPEARANCE67 EffectModifyAbility = "appearance67"
	EffectModifyAbility_APPEARANCE68 EffectModifyAbility = "appearance68"
	EffectModifyAbility_APPEARANCE69 EffectModifyAbility = "appearance69"
	EffectModifyAbility_APPEARANCE70 EffectModifyAbility = "appearance70"
	EffectModifyAbility_APPEARANCE71 EffectModifyAbility = "appearance71"
	EffectModifyAbility_APPEARANCE72 EffectModifyAbility = "appearance72"
	EffectModifyAbility_APPEARANCE73 EffectModifyAbility = "appearance73"
	EffectModifyAbility_APPEARANCE74 EffectModifyAbility = "appearance74"
	EffectModifyAbility_APPEARANCE75 EffectModifyAbility = "appearance75"
	EffectModifyAbility_APPEARANCE76 EffectModifyAbility = "appearance76"
	EffectModifyAbility_APPEARANCE77 EffectModifyAbility = "appearance77"
	EffectModifyAbility_APPEARANCE78 EffectModifyAbility = "appearance78"
	EffectModifyAbility_APPEARANCE79 EffectModifyAbility = "appearance79"
	EffectModifyAbility_APPEARANCE80 EffectModifyAbility = "appearance80"
	EffectModifyAbility_APPEARANCE81 EffectModifyAbility = "appearance81"
	EffectModifyAbility_APPEARANCE82 EffectModifyAbility = "appearance82"
	EffectModifyAbility_APPEARANCE83 EffectModifyAbility = "appearance83"
	EffectModifyAbility_APPEARANCE84 EffectModifyAbility = "appearance84"
	EffectModifyAbility_APPEARANCE85 EffectModifyAbility = "appearance85"
	EffectModifyAbility_APPEARANCE86 EffectModifyAbility = "appearance86"
	EffectModifyAbility_APPEARANCE87 EffectModifyAbility = "appearance87"
	EffectModifyAbility_APPEARANCE88 EffectModifyAbility = "appearance88"
	EffectModifyAbility_APPEARANCE89 EffectModifyAbility = "appearance89"
	EffectModifyAbility_APPEARANCE90 EffectModifyAbility = "appearance90"
	EffectModifyAbility_APPEARANCE91 EffectModifyAbility = "appearance91"
	EffectModifyAbility_APPEARANCE92 EffectModifyAbility = "appearance92"
	EffectModifyAbility_APPEARANCE93 EffectModifyAbility = "appearance93"
	EffectModifyAbility_APPEARANCE94 EffectModifyAbility = "appearance94"
	EffectModifyAbility_APPEARANCE95 EffectModifyAbility = "appearance95"
	EffectModifyAbility_APPEARANCE96 EffectModifyAbility = "appearance96"
	EffectModifyAbility_NAME EffectModifyAbility = "name"
	EffectModifyAbility_GEO_ZONE EffectModifyAbility = "geo-zone"
	EffectModifyAbility_X EffectModifyAbility = "x"
	EffectModifyAbility_Y EffectModifyAbility = "y"
	EffectModifyAbility_Z EffectModifyAbility = "z"
	EffectModifyAbility_YAW EffectModifyAbility = "yaw"
	EffectModifyAbility_LEVEL EffectModifyAbility = "level"
	EffectModifyAbility_EXP EffectModifyAbility = "exp"
	EffectModifyAbility_MASTERY_LEVEL EffectModifyAbility = "mastery-level"
	EffectModifyAbility_MASTERY_EXP EffectModifyAbility = "mastery-exp"
	EffectModifyAbility_HP EffectModifyAbility = "hp"
	EffectModifyAbility_GUARD_GAUGE EffectModifyAbility = "guard-gauge"
	EffectModifyAbility_MONEY EffectModifyAbility = "money"
	EffectModifyAbility_MONEY_DIFF EffectModifyAbility = "money-diff"
	EffectModifyAbility_FACTION EffectModifyAbility = "faction"
	EffectModifyAbility_FACTION2 EffectModifyAbility = "faction2"
	EffectModifyAbility_GUILD_ID EffectModifyAbility = "guild-id"
	EffectModifyAbility_ACTIVATED_FACTION EffectModifyAbility = "activated-faction"
	EffectModifyAbility_FACTION_REPUTATION EffectModifyAbility = "faction-reputation"
	EffectModifyAbility_ACHIEVEMENT_ID EffectModifyAbility = "achievement-id"
	EffectModifyAbility_ACHIEVEMENT_STEP EffectModifyAbility = "achievement-step"
	EffectModifyAbility_ABILITY_ACHIEVEMENT_ID EffectModifyAbility = "ability-achievement-id"
	EffectModifyAbility_ABILITY_ACHIEVEMENT_STEP EffectModifyAbility = "ability-achievement-step"
	EffectModifyAbility_SP EffectModifyAbility = "sp"
	EffectModifyAbility_SP2 EffectModifyAbility = "sp2"
	EffectModifyAbility_STANCE EffectModifyAbility = "stance"
	EffectModifyAbility_LINK_TARGET EffectModifyAbility = "link-target"
	EffectModifyAbility_LINK_TYPE EffectModifyAbility = "link-type"
	EffectModifyAbility_LINK_STATE EffectModifyAbility = "link-state"
	EffectModifyAbility_LINK_STAGE EffectModifyAbility = "link-stage"
	EffectModifyAbility_TARGET EffectModifyAbility = "target"
	EffectModifyAbility_ACTION_TYPE EffectModifyAbility = "action-type"
	EffectModifyAbility_ACTION_TARGET EffectModifyAbility = "action-target"
	EffectModifyAbility_ADDITIONAL_HP EffectModifyAbility = "additional-hp"
	EffectModifyAbility_ADDITIONAL_HP2 EffectModifyAbility = "additional-hp2"
	EffectModifyAbility_ADDITIONAL_HP3 EffectModifyAbility = "additional-hp3"
	EffectModifyAbility_EFFECT_ATTRIBUTE EffectModifyAbility = "effect-attribute"
	EffectModifyAbility_EFFECT_ATTRIBUTE_2 EffectModifyAbility = "effect-attribute-2"
	EffectModifyAbility_EFFECT_ATTRIBUTE_3 EffectModifyAbility = "effect-attribute-3"
	EffectModifyAbility_IMMUNE_EFFECT_ATTRIBUTE EffectModifyAbility = "immune-effect-attribute"
	EffectModifyAbility_IMMUNE_EFFECT_ATTRIBUTE_2 EffectModifyAbility = "immune-effect-attribute-2"
	EffectModifyAbility_IMMUNE_EFFECT_ATTRIBUTE_3 EffectModifyAbility = "immune-effect-attribute-3"
	EffectModifyAbility_EFFECT_FLAG EffectModifyAbility = "effect-flag"
	EffectModifyAbility_EFFECT_FLAG_2 EffectModifyAbility = "effect-flag-2"
	EffectModifyAbility_EFFECT_FLAG_3 EffectModifyAbility = "effect-flag-3"
	EffectModifyAbility_EFFECT_FLAG_4 EffectModifyAbility = "effect-flag-4"
	EffectModifyAbility_FIELD_ITEM EffectModifyAbility = "field-item"
	EffectModifyAbility_SUMMONED EffectModifyAbility = "summoned"
	EffectModifyAbility_CONVOY_ID EffectModifyAbility = "convoy-id"
	EffectModifyAbility_TOP_CONTRIBUTION_GROUP_ID EffectModifyAbility = "top-contribution-group-id"
	EffectModifyAbility_INVENTORY_SIZE EffectModifyAbility = "inventory-size"
	EffectModifyAbility_DEPOSITORY_SIZE EffectModifyAbility = "depository-size"
	EffectModifyAbility_DEPOSITORY_2_SIZE EffectModifyAbility = "depository-2-size"
	EffectModifyAbility_WARDROBE_SIZE EffectModifyAbility = "wardrobe-size"
	EffectModifyAbility_PREMIUM_DEPOSITORY_SIZE EffectModifyAbility = "premium-depository-size"
	EffectModifyAbility_BUILDER_RIGHT EffectModifyAbility = "builder-right"
	EffectModifyAbility_SURVEY EffectModifyAbility = "survey"
	EffectModifyAbility_STYLE_SCORE EffectModifyAbility = "style-score"
	EffectModifyAbility_IMMUNE_BREAKER_ATTRIBUTE EffectModifyAbility = "immune-breaker-attribute"
	EffectModifyAbility_IMMUNE_BREAKER_COUNT EffectModifyAbility = "immune-breaker-count"
	EffectModifyAbility_FACTION_SCORE EffectModifyAbility = "faction-score"
	EffectModifyAbility_FACTION_KILLED_COUNT EffectModifyAbility = "faction-killed-count"
	EffectModifyAbility_COMBAT_SIDE EffectModifyAbility = "combat-side"
	EffectModifyAbility_DUEL_POINT EffectModifyAbility = "duel-point"
	EffectModifyAbility_PARTY_BATTLE_POINT EffectModifyAbility = "party-battle-point"
	EffectModifyAbility_FIELD_PLAY_POINT EffectModifyAbility = "field-play-point"
	EffectModifyAbility_LIFE_CONTENTS_POINT EffectModifyAbility = "life-contents-point"
	EffectModifyAbility_DUEL_GRADE EffectModifyAbility = "duel-grade"
	EffectModifyAbility_DUEL_GRADE_TYPE EffectModifyAbility = "duel-grade-type"
	EffectModifyAbility_DEAD EffectModifyAbility = "dead"
	EffectModifyAbility_GM_MODE EffectModifyAbility = "gm-mode"
	EffectModifyAbility_GRADE_LEVEL EffectModifyAbility = "grade-level"
	EffectModifyAbility_GRADE_BROADCAST_BENEFIT_1 EffectModifyAbility = "grade-broadcast-benefit-1"
	EffectModifyAbility_GRADE_BROADCAST_BENEFIT_2 EffectModifyAbility = "grade-broadcast-benefit-2"
	EffectModifyAbility_GRADE_BROADCAST_BENEFIT_3 EffectModifyAbility = "grade-broadcast-benefit-3"
	EffectModifyAbility_GRADE_BROADCAST_BENEFIT_4 EffectModifyAbility = "grade-broadcast-benefit-4"
	EffectModifyAbility_GRADE_BROADCAST_BENEFIT_5 EffectModifyAbility = "grade-broadcast-benefit-5"
	EffectModifyAbility_GRADE_BROADCAST_BENEFIT_6 EffectModifyAbility = "grade-broadcast-benefit-6"
	EffectModifyAbility_GRADE_BROADCAST_BENEFIT_7 EffectModifyAbility = "grade-broadcast-benefit-7"
	EffectModifyAbility_GRADE_BROADCAST_BENEFIT_8 EffectModifyAbility = "grade-broadcast-benefit-8"
	EffectModifyAbility_LOGOUT_TIME EffectModifyAbility = "logout-time"
	EffectModifyAbility_INSTANT_HEART_COUNT EffectModifyAbility = "instant-heart-count"
	EffectModifyAbility_HEART_COUNT EffectModifyAbility = "heart-count"
	EffectModifyAbility_SKILL_SCORE EffectModifyAbility = "skill-score"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_1 EffectModifyAbility = "bound-raid-dungeon-id-1"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_2 EffectModifyAbility = "bound-raid-dungeon-id-2"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_3 EffectModifyAbility = "bound-raid-dungeon-id-3"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_4 EffectModifyAbility = "bound-raid-dungeon-id-4"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_5 EffectModifyAbility = "bound-raid-dungeon-id-5"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_6 EffectModifyAbility = "bound-raid-dungeon-id-6"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_7 EffectModifyAbility = "bound-raid-dungeon-id-7"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_8 EffectModifyAbility = "bound-raid-dungeon-id-8"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_9 EffectModifyAbility = "bound-raid-dungeon-id-9"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_10 EffectModifyAbility = "bound-raid-dungeon-id-10"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_11 EffectModifyAbility = "bound-raid-dungeon-id-11"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_12 EffectModifyAbility = "bound-raid-dungeon-id-12"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_13 EffectModifyAbility = "bound-raid-dungeon-id-13"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_14 EffectModifyAbility = "bound-raid-dungeon-id-14"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_15 EffectModifyAbility = "bound-raid-dungeon-id-15"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_16 EffectModifyAbility = "bound-raid-dungeon-id-16"
	EffectModifyAbility_BOUND_RAID_DUNGEON_ID_17 EffectModifyAbility = "bound-raid-dungeon-id-17"
	EffectModifyAbility_BOSS_SECOND_GAUGE EffectModifyAbility = "boss-second-gauge"
	EffectModifyAbility_ACCUMULATED_DAMAGE_SLOT_TAO EffectModifyAbility = "accumulated-damage-slot-tao"
	EffectModifyAbility_ACCUMULATED_DAMAGE_SLOT_1 EffectModifyAbility = "accumulated-damage-slot-1"
	EffectModifyAbility_ACCUMULATED_DAMAGE_SLOT_2 EffectModifyAbility = "accumulated-damage-slot-2"
	EffectModifyAbility_ACCUMULATED_DAMAGE_SLOT_3 EffectModifyAbility = "accumulated-damage-slot-3"
	EffectModifyAbility_SKILL_SKIN_ID EffectModifyAbility = "skill-skin-id"
	EffectModifyAbility_PVP_MODE_COOLTIME EffectModifyAbility = "pvp-mode-cooltime"
	EffectModifyAbility_GHOST_TYPE EffectModifyAbility = "ghost-type"
	EffectModifyAbility_CHALLENGE_PARTY_ID EffectModifyAbility = "challenge-party-id"
	EffectModifyAbility_CHALLENGE_PARTY_OUT_TIME EffectModifyAbility = "challenge-party-out-time"
	EffectModifyAbility_ACQUIRED_SKILL_BUILD_UP_POINT EffectModifyAbility = "acquired-skill-build-up-point"
	EffectModifyAbility_USABLE_SKILL_BUILD_UP_POINT EffectModifyAbility = "usable-skill-build-up-point"
	EffectModifyAbility_JOB_STYLE EffectModifyAbility = "job-style"
	EffectModifyAbility_ACCOUNT_EXP_TO_ADD EffectModifyAbility = "account-exp-to-add"
	EffectModifyAbility_ACCOUNT_EXP_ADDED EffectModifyAbility = "account-exp-added"
	EffectModifyAbility_ACCOUNT_EXP_ADDED_TIME EffectModifyAbility = "account-exp-added-time"
	EffectModifyAbility_ACCOUNT_EXP_BY_PC EffectModifyAbility = "account-exp-by-pc"
	EffectModifyAbility_ACCOUNT_LEVEL EffectModifyAbility = "account-level"
	EffectModifyAbility_ACCOUNT_EXP EffectModifyAbility = "account-exp"
	EffectModifyAbility_ACCOUNT_EXP_QUOTA_PER_DAY EffectModifyAbility = "account-exp-quota-per-day"
	EffectModifyAbility_ACCOUNT_EXP_LAST_UPDATE_TIME EffectModifyAbility = "account-exp-last-update-time"
	EffectModifyAbility_ACTIVATED_BADGE_PAGE EffectModifyAbility = "activated-badge-page"
	EffectModifyAbility_EQUIP_BADGE_GEAR_SCORE EffectModifyAbility = "equip-badge-gear-score"
	EffectModifyAbility_COMBAT_MODE EffectModifyAbility = "combat-mode"
	EffectModifyAbility_FALLING EffectModifyAbility = "falling"
	EffectModifyAbility_CONVOY EffectModifyAbility = "convoy"
	EffectModifyAbility_ATTACKABLE EffectModifyAbility = "attackable"
	EffectModifyAbility_CASTING EffectModifyAbility = "casting"
	EffectModifyAbility_IMMUNE_BREAKER_DISABLE EffectModifyAbility = "immune-breaker-disable"
	EffectModifyAbility_NPC_INTERACTIVE EffectModifyAbility = "npc-interactive"
	EffectModifyAbility_NPC_TALKABLE EffectModifyAbility = "npc-talkable"
	EffectModifyAbility_SPECIAL_SKILL_GAUGE_FULL EffectModifyAbility = "special-skill-gauge-full"
	EffectModifyAbility_PVP_MODE EffectModifyAbility = "pvp-mode"
	EffectModifyAbility_BREAK_STATE EffectModifyAbility = "break-state"
	EffectModifyAbility_BREAK_GAUGE_BLOCK_STATE EffectModifyAbility = "break-gauge-block-state"
	EffectModifyAbility_PUBLIC_RESERVE_5 EffectModifyAbility = "public-reserve-5"
	EffectModifyAbility_PUBLIC_RESERVE_6 EffectModifyAbility = "public-reserve-6"
	EffectModifyAbility_PUBLIC_RESERVE_7 EffectModifyAbility = "public-reserve-7"
	EffectModifyAbility_PUBLIC_RESERVE_8 EffectModifyAbility = "public-reserve-8"
	EffectModifyAbility_DETECT_HIDING EffectModifyAbility = "detect-hiding"
	EffectModifyAbility_GUILD_INVITATION_REFUSAL EffectModifyAbility = "guild-invitation-refusal"
	EffectModifyAbility_PVP_SAFE_AREA EffectModifyAbility = "pvp-safe-area"
	EffectModifyAbility_ZONE_MOVE_STATE EffectModifyAbility = "zone-move-state"
	EffectModifyAbility_PRIVATE_RESERVE_5 EffectModifyAbility = "private-reserve-5"
	EffectModifyAbility_PRIVATE_RESERVE_6 EffectModifyAbility = "private-reserve-6"
	EffectModifyAbility_PRIVATE_RESERVE_7 EffectModifyAbility = "private-reserve-7"
	EffectModifyAbility_PRIVATE_RESERVE_8 EffectModifyAbility = "private-reserve-8"
	EffectModifyAbility_SLATE_PAGE EffectModifyAbility = "slate-page"
	EffectModifyAbility_GUILD_POINT EffectModifyAbility = "guild-point"
	EffectModifyAbility_ACTIVATED_VEHICLE_ID EffectModifyAbility = "activated-vehicle-id"
	EffectModifyAbility_BREAK_GAUGE EffectModifyAbility = "break-gauge"
	EffectModifyAbility_BREAK_STATE_COUNT EffectModifyAbility = "break-state-count"
	EffectModifyAbility_PERSONAL_RAID_DUNGEON_1_PROGRESS_STEP EffectModifyAbility = "personal-raid-dungeon-1-progress-step"
	EffectModifyAbility_PERSONAL_RAID_DUNGEON_1_EXPIRATION_TIME EffectModifyAbility = "personal-raid-dungeon-1-expiration-time"
	EffectModifyAbility_PERSONAL_RAID_DUNGEON_2_PROGRESS_STEP EffectModifyAbility = "personal-raid-dungeon-2-progress-step"
	EffectModifyAbility_PERSONAL_RAID_DUNGEON_2_EXPIRATION_TIME EffectModifyAbility = "personal-raid-dungeon-2-expiration-time"
	EffectModifyAbility_PERSONAL_RAID_DUNGEON_3_PROGRESS_STEP EffectModifyAbility = "personal-raid-dungeon-3-progress-step"
	EffectModifyAbility_PERSONAL_RAID_DUNGEON_3_EXPIRATION_TIME EffectModifyAbility = "personal-raid-dungeon-3-expiration-time"
	EffectModifyAbility_LOGIN_RESET_TIME EffectModifyAbility = "login-reset-time"
	EffectModifyAbility_ACTIVATED_GLYPH_PAGE EffectModifyAbility = "activated-glyph-page"
	EffectModifyAbility_ACTIVATED_CARD_COLLECTION_PAGE EffectModifyAbility = "activated-card-collection-page"
	EffectModifyAbility_BLUE_VIRTUAL_CURRENCY_QUOTA EffectModifyAbility = "blue-virtual-currency-quota"
	EffectModifyAbility_BLUE_VIRTUAL_CURRENCY_QUOTA_UPDATE_TIME EffectModifyAbility = "blue-virtual-currency-quota-update-time"
	EffectModifyAbility_BLUE_VIRTUAL_CURRENCY_ADDITIONAL_QUOTA EffectModifyAbility = "blue-virtual-currency-additional-quota"
	EffectModifyAbility_ACTIVATED_RELIC_PAGE EffectModifyAbility = "activated-relic-page"
	EffectModifyAbility_COMBAT_POWER EffectModifyAbility = "combat-power"
	EffectModifyAbility_MAX_COMBAT_POWER_VERSION EffectModifyAbility = "max-combat-power-version"
	EffectModifyAbility_MAX_COMBAT_POWER EffectModifyAbility = "max-combat-power"
	EffectModifyAbility_LEVEL_UP_REWARD EffectModifyAbility = "level-up-reward"
	EffectModifyAbility_MAX_HP EffectModifyAbility = "max-hp"
	EffectModifyAbility_MAX_HP_EQUIP EffectModifyAbility = "max-hp-equip"
	EffectModifyAbility_MAX_GUARD_GAUGE EffectModifyAbility = "max-guard-gauge"
	EffectModifyAbility_MAX_GUARD_GAUGE_EQUIP EffectModifyAbility = "max-guard-gauge-equip"
	EffectModifyAbility_MAX_SP EffectModifyAbility = "max-sp"
	EffectModifyAbility_MAX_SP2 EffectModifyAbility = "max-sp2"
	EffectModifyAbility_SPEED EffectModifyAbility = "speed"
	EffectModifyAbility_VEHICLE_SPEED EffectModifyAbility = "vehicle-speed"
	EffectModifyAbility_MODIFY_CAST_SPEED_PERCENT EffectModifyAbility = "modify-cast-speed-percent"
	EffectModifyAbility_HP_REGEN EffectModifyAbility = "hp-regen"
	EffectModifyAbility_HP_REGEN_EQUIP EffectModifyAbility = "hp-regen-equip"
	EffectModifyAbility_HP_REGEN_COMBAT EffectModifyAbility = "hp-regen-combat"
	EffectModifyAbility_HP_REGEN_COMBAT_EQUIP EffectModifyAbility = "hp-regen-combat-equip"
	EffectModifyAbility_ATTACK_HIT_BASE_PERCENT EffectModifyAbility = "attack-hit-base-percent"
	EffectModifyAbility_ATTACK_HIT_VALUE EffectModifyAbility = "attack-hit-value"
	EffectModifyAbility_ATTACK_HIT_VALUE_EQUIP EffectModifyAbility = "attack-hit-value-equip"
	EffectModifyAbility_ATTACK_PIERCE_BASE_PERCENT EffectModifyAbility = "attack-pierce-base-percent"
	EffectModifyAbility_ATTACK_PARRY_PIERCE_PERCENT EffectModifyAbility = "attack-parry-pierce-percent"
	EffectModifyAbility_ATTACK_PIERCE_VALUE EffectModifyAbility = "attack-pierce-value"
	EffectModifyAbility_ATTACK_PIERCE_VALUE_EQUIP EffectModifyAbility = "attack-pierce-value-equip"
	EffectModifyAbility_ATTACK_CRITICAL_BASE_PERCENT EffectModifyAbility = "attack-critical-base-percent"
	EffectModifyAbility_ATTACK_CRITICAL_DAMAGE_PERCENT EffectModifyAbility = "attack-critical-damage-percent"
	EffectModifyAbility_ATTACK_CRITICAL_VALUE EffectModifyAbility = "attack-critical-value"
	EffectModifyAbility_ATTACK_CRITICAL_VALUE_EQUIP EffectModifyAbility = "attack-critical-value-equip"
	EffectModifyAbility_ATTACK_CRITICAL_DAMAGE_VALUE EffectModifyAbility = "attack-critical-damage-value"
	EffectModifyAbility_ATTACK_CRITICAL_DAMAGE_VALUE_EQUIP EffectModifyAbility = "attack-critical-damage-value-equip"
	EffectModifyAbility_DEFEND_CRITICAL_BASE_PERCENT EffectModifyAbility = "defend-critical-base-percent"
	EffectModifyAbility_DEFEND_CRITICAL_DAMAGE_PERCENT EffectModifyAbility = "defend-critical-damage-percent"
	EffectModifyAbility_DEFEND_CRITICAL_VALUE EffectModifyAbility = "defend-critical-value"
	EffectModifyAbility_DEFEND_CRITICAL_VALUE_EQUIP EffectModifyAbility = "defend-critical-value-equip"
	EffectModifyAbility_DEFEND_BOUNCE_PERCENT EffectModifyAbility = "defend-bounce-percent"
	EffectModifyAbility_DEFEND_DODGE_BASE_PERCENT EffectModifyAbility = "defend-dodge-base-percent"
	EffectModifyAbility_DEFEND_DODGE_VALUE EffectModifyAbility = "defend-dodge-value"
	EffectModifyAbility_DEFEND_DODGE_VALUE_EQUIP EffectModifyAbility = "defend-dodge-value-equip"
	EffectModifyAbility_DEFEND_PARRY_BASE_PERCENT EffectModifyAbility = "defend-parry-base-percent"
	EffectModifyAbility_DEFEND_PARRY_VALUE EffectModifyAbility = "defend-parry-value"
	EffectModifyAbility_DEFEND_PARRY_VALUE_EQUIP EffectModifyAbility = "defend-parry-value-equip"
	EffectModifyAbility_DEFEND_PARRY_REDUCE_PERCENT EffectModifyAbility = "defend-parry-reduce-percent"
	EffectModifyAbility_DEFEND_PARRY_REDUCE_DIFF EffectModifyAbility = "defend-parry-reduce-diff"
	EffectModifyAbility_DEFEND_PERFECT_PARRY_BASE_PERCENT EffectModifyAbility = "defend-perfect-parry-base-percent"
	EffectModifyAbility_DEFEND_IMMUNE_BASE_PERCENT EffectModifyAbility = "defend-immune-base-percent"
	EffectModifyAbility_ATTACK_POWER_CREATURE_MIN EffectModifyAbility = "attack-power-creature-min"
	EffectModifyAbility_ATTACK_POWER_CREATURE_MAX EffectModifyAbility = "attack-power-creature-max"
	EffectModifyAbility_ATTACK_POWER_EQUIP_MIN EffectModifyAbility = "attack-power-equip-min"
	EffectModifyAbility_ATTACK_POWER_EQUIP_MAX EffectModifyAbility = "attack-power-equip-max"
	EffectModifyAbility_DEFEND_POWER_CREATURE_VALUE EffectModifyAbility = "defend-power-creature-value"
	EffectModifyAbility_DEFEND_POWER_EQUIP_VALUE EffectModifyAbility = "defend-power-equip-value"
	EffectModifyAbility_DEFEND_RESIST_POWER_CREATURE_VALUE EffectModifyAbility = "defend-resist-power-creature-value"
	EffectModifyAbility_DEFEND_RESIST_POWER_EQUIP_VALUE EffectModifyAbility = "defend-resist-power-equip-value"
	EffectModifyAbility_DEFEND_PHYSICAL_DAMAGE_REDUCE_PERCENT EffectModifyAbility = "defend-physical-damage-reduce-percent"
	EffectModifyAbility_DEFEND_FORCE_DAMAGE_REDUCE_PERCENT EffectModifyAbility = "defend-force-damage-reduce-percent"
	EffectModifyAbility_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attack-damage-modify-percent"
	EffectModifyAbility_ATTACK_DAMAGE_MODIFY_DIFF EffectModifyAbility = "attack-damage-modify-diff"
	EffectModifyAbility_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "defend-damage-modify-percent"
	EffectModifyAbility_DEFEND_DAMAGE_MODIFY_DIFF EffectModifyAbility = "defend-damage-modify-diff"
	EffectModifyAbility_DEFEND_MISS_BASE_PERCENT EffectModifyAbility = "defend-miss-base-percent"
	EffectModifyAbility_ATTACK_STIFF_DURATION_BASE_PERCENT EffectModifyAbility = "attack-stiff-duration-base-percent"
	EffectModifyAbility_ATTACK_STIFF_DURATION_VALUE EffectModifyAbility = "attack-stiff-duration-value"
	EffectModifyAbility_DEFEND_STIFF_DURATION_BASE_PERCENT EffectModifyAbility = "defend-stiff-duration-base-percent"
	EffectModifyAbility_DEFEND_STIFF_DURATION_VALUE EffectModifyAbility = "defend-stiff-duration-value"
	EffectModifyAbility_CAST_DURATION_BASE_PERCENT EffectModifyAbility = "cast-duration-base-percent"
	EffectModifyAbility_CAST_DURATION_VALUE EffectModifyAbility = "cast-duration-value"
	EffectModifyAbility_ATTACK_CONCENTRATE_VALUE EffectModifyAbility = "attack-concentrate-value"
	EffectModifyAbility_ATTACK_CONCENTRATE_VALUE_EQUIP EffectModifyAbility = "attack-concentrate-value-equip"
	EffectModifyAbility_DEFEND_PERFECT_PARRY_REDUCE_PERCENT EffectModifyAbility = "defend-perfect-parry-reduce-percent"
	EffectModifyAbility_DEFEND_COUNTER_REDUCE_PERCENT EffectModifyAbility = "defend-counter-reduce-percent"
	EffectModifyAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN EffectModifyAbility = "pve-boss-level-npc-attack-power-creature-min"
	EffectModifyAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MAX EffectModifyAbility = "pve-boss-level-npc-attack-power-creature-max"
	EffectModifyAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MIN EffectModifyAbility = "pve-boss-level-npc-attack-power-equip-min"
	EffectModifyAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MAX EffectModifyAbility = "pve-boss-level-npc-attack-power-equip-max"
	EffectModifyAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE EffectModifyAbility = "pve-boss-level-npc-defend-power-creature-value"
	EffectModifyAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_EQUIP_VALUE EffectModifyAbility = "pve-boss-level-npc-defend-power-equip-value"
	EffectModifyAbility_PVP_ATTACK_POWER_CREATURE_MIN EffectModifyAbility = "pvp-attack-power-creature-min"
	EffectModifyAbility_PVP_ATTACK_POWER_CREATURE_MAX EffectModifyAbility = "pvp-attack-power-creature-max"
	EffectModifyAbility_PVP_ATTACK_POWER_EQUIP_MIN EffectModifyAbility = "pvp-attack-power-equip-min"
	EffectModifyAbility_PVP_ATTACK_POWER_EQUIP_MAX EffectModifyAbility = "pvp-attack-power-equip-max"
	EffectModifyAbility_PVP_DEFEND_POWER_CREATURE_VALUE EffectModifyAbility = "pvp-defend-power-creature-value"
	EffectModifyAbility_PVP_DEFEND_POWER_EQUIP_VALUE EffectModifyAbility = "pvp-defend-power-equip-value"
	EffectModifyAbility_JOB_ABILITY_1 EffectModifyAbility = "job-ability-1"
	EffectModifyAbility_JOB_ABILITY_2 EffectModifyAbility = "job-ability-2"
	EffectModifyAbility_HEAL_POWER_BASE_PERCENT EffectModifyAbility = "heal-power-base-percent"
	EffectModifyAbility_HEAL_POWER_VALUE EffectModifyAbility = "heal-power-value"
	EffectModifyAbility_HEAL_POWER_DIFF EffectModifyAbility = "heal-power-diff"
	EffectModifyAbility_AOE_DEFEND_BASE_PERCENT EffectModifyAbility = "aoe-defend-base-percent"
	EffectModifyAbility_AOE_DEFEND_POWER_VALUE EffectModifyAbility = "aoe-defend-power-value"
	EffectModifyAbility_ABNORMAL_ATTACK_BASE_PERCENT EffectModifyAbility = "abnormal-attack-base-percent"
	EffectModifyAbility_ABNORMAL_ATTACK_POWER_VALUE EffectModifyAbility = "abnormal-attack-power-value"
	EffectModifyAbility_ABNORMAL_ATTACK_POWER_VALUE_EQUIP EffectModifyAbility = "abnormal-attack-power-value-equip"
	EffectModifyAbility_ABNORMAL_DEFEND_BASE_PERCENT EffectModifyAbility = "abnormal-defend-base-percent"
	EffectModifyAbility_ABNORMAL_DEFEND_POWER_VALUE EffectModifyAbility = "abnormal-defend-power-value"
	EffectModifyAbility_HATE_BASE_PERCENT EffectModifyAbility = "hate-base-percent"
	EffectModifyAbility_HATE_POWER_CREATURE_VALUE EffectModifyAbility = "hate-power-creature-value"
	EffectModifyAbility_HATE_POWER_EQUIP_VALUE EffectModifyAbility = "hate-power-equip-value"
	EffectModifyAbility_ADDITIONAL_EXP_DIFF_BY_KILL EffectModifyAbility = "additional-exp-diff-by-kill"
	EffectModifyAbility_ADDITIONAL_EXP_PERCENT_BY_KILL EffectModifyAbility = "additional-exp-percent-by-kill"
	EffectModifyAbility_ADDITIONAL_MASTERY_EXP_DIFF_BY_KILL EffectModifyAbility = "additional-mastery-exp-diff-by-kill"
	EffectModifyAbility_ADDITIONAL_MASTERY_EXP_PERCENT_BY_KILL EffectModifyAbility = "additional-mastery-exp-percent-by-kill"
	EffectModifyAbility_ADDITIONAL_FACTION_SCORE_MAX_PERCENT EffectModifyAbility = "additional-faction-score-max-percent"
	EffectModifyAbility_ADDITIONAL_SEALED_DUNGEON_EXP_DIFF_BY_KILL EffectModifyAbility = "additional-sealed-dungeon-exp-diff-by-kill"
	EffectModifyAbility_ADDITIONAL_SEALED_DUNGEON_EXP_PERCENT_BY_KILL EffectModifyAbility = "additional-sealed-dungeon-exp-percent-by-kill"
	EffectModifyAbility_ATTACK_ATTRIBUTE_VALUE EffectModifyAbility = "attack-attribute-value"
	EffectModifyAbility_ATTACK_ATTRIBUTE_VALUE_EQUIP EffectModifyAbility = "attack-attribute-value-equip"
	EffectModifyAbility_ATTACK_ATTRIBUTE_BASE_PERCENT EffectModifyAbility = "attack-attribute-base-percent"
	EffectModifyAbility_DEFEND_DIFFICULTY_TYPE_DAMAGE_REDUCE_PERCENT EffectModifyAbility = "defend-difficulty-type-damage-reduce-percent"
	EffectModifyAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "race-type-1-attack-damage-modify-percent"
	EffectModifyAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "race-type-2-attack-damage-modify-percent"
	EffectModifyAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "race-type-3-attack-damage-modify-percent"
	EffectModifyAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "race-type-4-attack-damage-modify-percent"
	EffectModifyAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "race-type-5-attack-damage-modify-percent"
	EffectModifyAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "race-type-6-attack-damage-modify-percent"
	EffectModifyAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "race-type-7-attack-damage-modify-percent"
	EffectModifyAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "race-type-1-defend-damage-modify-percent"
	EffectModifyAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "race-type-2-defend-damage-modify-percent"
	EffectModifyAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "race-type-3-defend-damage-modify-percent"
	EffectModifyAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "race-type-4-defend-damage-modify-percent"
	EffectModifyAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "race-type-5-defend-damage-modify-percent"
	EffectModifyAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "race-type-6-defend-damage-modify-percent"
	EffectModifyAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "race-type-7-defend-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-1-attack-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-2-attack-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-3-attack-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-4-attack-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-5-attack-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-6-attack-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-7-attack-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-8-attack-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-9-attack-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-10-attack-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-11-attack-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-12-attack-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-1-defend-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-2-defend-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-3-defend-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-4-defend-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-5-defend-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-6-defend-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-7-defend-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-8-defend-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-9-defend-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-10-defend-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-11-defend-damage-modify-percent"
	EffectModifyAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT EffectModifyAbility = "attribute-type-12-defend-damage-modify-percent"
	EffectModifyAbility_DEFEND_CRITICAL_DAMAGE_VALUE EffectModifyAbility = "defend-critical-damage-value"
	EffectModifyAbility_DEFEND_CRITICAL_DAMAGE_VALUE_EQUIP EffectModifyAbility = "defend-critical-damage-value-equip"
	EffectModifyAbility_ATTACK_ABNORMAL_HIT_BASE_PERCENT EffectModifyAbility = "attack-abnormal-hit-base-percent"
	EffectModifyAbility_ATTACK_ABNORMAL_HIT_VALUE EffectModifyAbility = "attack-abnormal-hit-value"
	EffectModifyAbility_ATTACK_ABNORMAL_HIT_EQUIP_VALUE EffectModifyAbility = "attack-abnormal-hit-equip-value"
	EffectModifyAbility_DEFEND_ABNORMAL_RESISTANCE_BASE_PERCENT EffectModifyAbility = "defend-abnormal-resistance-base-percent"
	EffectModifyAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE EffectModifyAbility = "defend-abnormal-resistance-value"
	EffectModifyAbility_DEFEND_ABNORMAL_RESISTANCE_EQUIP_VALUE EffectModifyAbility = "defend-abnormal-resistance-equip-value"
	EffectModifyAbility_INVISIBLE EffectModifyAbility = "invisible"
	EffectModifyAbility_BLOCK_MOVE EffectModifyAbility = "block-move"
	EffectModifyAbility_BLOCK_SKILL EffectModifyAbility = "block-skill"
	EffectModifyAbility_BLOCK_PHYSICAL_SKILL EffectModifyAbility = "block-physical-skill"
	EffectModifyAbility_BLOCK_FORCE_SKILL EffectModifyAbility = "block-force-skill"
	EffectModifyAbility_IMMUNE_DAMAGE EffectModifyAbility = "immune-damage"
	EffectModifyAbility_IMMUNE_DEATH EffectModifyAbility = "immune-death"
	EffectModifyAbility_IMMUNE_DEBUFF EffectModifyAbility = "immune-debuff"
	EffectModifyAbility_EXCEPTION_TARGET EffectModifyAbility = "exception-target"
	EffectModifyAbility_EXCEPTION_DETECT EffectModifyAbility = "exception-detect"
	EffectModifyAbility_EXCEPTION_HOSTILE_TARGET EffectModifyAbility = "exception-hostile-target"
	EffectModifyAbility_IMMUNE_CASTING_DELAY EffectModifyAbility = "immune-casting-delay"
	EffectModifyAbility_BLOCK_DODGE EffectModifyAbility = "block-dodge"
	EffectModifyAbility_BLOCK_BOUNCE EffectModifyAbility = "block-bounce"
	EffectModifyAbility_BLOCK_PARRY EffectModifyAbility = "block-parry"
	EffectModifyAbility_BLOCK_PERFECT_PARRY EffectModifyAbility = "block-perfect-parry"
	EffectModifyAbility_FRONT_PERFECT_PARRY EffectModifyAbility = "front-perfect-parry"
	EffectModifyAbility_BACK_PERFECT_PARRY EffectModifyAbility = "back-perfect-parry"
	EffectModifyAbility_FRONT_BOUNCE EffectModifyAbility = "front-bounce"
	EffectModifyAbility_BACK_BOUNCE EffectModifyAbility = "back-bounce"
	EffectModifyAbility_DEBUG_INVINCIBLE EffectModifyAbility = "debug-invincible"
	EffectModifyAbility_DEBUG_INVISIBLE EffectModifyAbility = "debug-invisible"
	EffectModifyAbility_ABNORMALITY_RESERVE_7 EffectModifyAbility = "abnormality-reserve-7"
	EffectModifyAbility_ABNORMALITY_RESERVE_8 EffectModifyAbility = "abnormality-reserve-8"
	EffectModifyAbility_EQUIP_HAND EffectModifyAbility = "equip-hand"
	EffectModifyAbility_EQUIP_HAND_LEVEL EffectModifyAbility = "equip-hand-level"
	EffectModifyAbility_EQUIP_HAND_APPEARANCE_ITEM EffectModifyAbility = "equip-hand-appearance-item"
	EffectModifyAbility_EQUIP_HAND_APPEARANCE_ITEM_LEVEL EffectModifyAbility = "equip-hand-appearance-item-level"
	EffectModifyAbility_EQUIP_HAND_ALT EffectModifyAbility = "equip-hand-alt"
	EffectModifyAbility_EQUIP_BODY EffectModifyAbility = "equip-body"
	EffectModifyAbility_EQUIP_BODY_GUILD_ID EffectModifyAbility = "equip-body-guild-id"
	EffectModifyAbility_EQUIP_BODY_CUSTOM1 EffectModifyAbility = "equip-body-custom1"
	EffectModifyAbility_EQUIP_BODY_CUSTOM2 EffectModifyAbility = "equip-body-custom2"
	EffectModifyAbility_EQUIP_BODY_CUSTOM3 EffectModifyAbility = "equip-body-custom3"
	EffectModifyAbility_EQUIP_BODY_CUSTOM4 EffectModifyAbility = "equip-body-custom4"
	EffectModifyAbility_EQUIP_BODY_CUSTOM5 EffectModifyAbility = "equip-body-custom5"
	EffectModifyAbility_EQUIP_BODY_CUSTOM6 EffectModifyAbility = "equip-body-custom6"
	EffectModifyAbility_EQUIP_BODY_CUSTOM7 EffectModifyAbility = "equip-body-custom7"
	EffectModifyAbility_EQUIP_BODY_CUSTOM8 EffectModifyAbility = "equip-body-custom8"
	EffectModifyAbility_EQUIP_EAR EffectModifyAbility = "equip-ear"
	EffectModifyAbility_EQUIP_EYE EffectModifyAbility = "equip-eye"
	EffectModifyAbility_EQUIP_EYE_CUSTOM1 EffectModifyAbility = "equip-eye-custom1"
	EffectModifyAbility_EQUIP_EYE_CUSTOM2 EffectModifyAbility = "equip-eye-custom2"
	EffectModifyAbility_EQUIP_EYE_CUSTOM3 EffectModifyAbility = "equip-eye-custom3"
	EffectModifyAbility_EQUIP_HEAD EffectModifyAbility = "equip-head"
	EffectModifyAbility_EQUIP_HEAD_CUSTOM1 EffectModifyAbility = "equip-head-custom1"
	EffectModifyAbility_EQUIP_HEAD_CUSTOM2 EffectModifyAbility = "equip-head-custom2"
	EffectModifyAbility_EQUIP_HEAD_CUSTOM3 EffectModifyAbility = "equip-head-custom3"
	EffectModifyAbility_EQUIP_BODY_ATTACH EffectModifyAbility = "equip-body-attach"
	EffectModifyAbility_EQUIP_BODY_ATTACH_CUSTOM1 EffectModifyAbility = "equip-body-attach-custom1"
	EffectModifyAbility_EQUIP_BODY_ATTACH_CUSTOM2 EffectModifyAbility = "equip-body-attach-custom2"
	EffectModifyAbility_EQUIP_BODY_ATTACH_CUSTOM3 EffectModifyAbility = "equip-body-attach-custom3"
	EffectModifyAbility_EQUIP_WEAPON_GEM EffectModifyAbility = "equip-weapon-gem"
	EffectModifyAbility_EQUIP_PET_1 EffectModifyAbility = "equip-pet-1"
	EffectModifyAbility_EQUIP_PET_1_APPEARANCE_ITEM EffectModifyAbility = "equip-pet-1-appearance-item"
	EffectModifyAbility_EQUIP_PET_2 EffectModifyAbility = "equip-pet-2"
	EffectModifyAbility_EQUIP_PET_2_APPEARANCE_ITEM EffectModifyAbility = "equip-pet-2-appearance-item"
	EffectModifyAbility_EQUIP_BADGE_APPEARANCE_ITEM EffectModifyAbility = "equip-badge-appearance-item"
	EffectModifyAbility_EQUIP_NORMAL_STATE_APPEARANCE EffectModifyAbility = "equip-normal-state-appearance"
	EffectModifyAbility_EQUIP_IDLE_STATE_APPEARANCE EffectModifyAbility = "equip-idle-state-appearance"
	EffectModifyAbility_EQUIP_HYPERMOVE_APPEARANCE EffectModifyAbility = "equip-hypermove-appearance"
	EffectModifyAbility_EQUIP_NAME_PLATE_APPEARANCE EffectModifyAbility = "equip-name-plate-appearance"
	EffectModifyAbility_EQUIP_SPEECH_BUBBLE_APPEARANCE EffectModifyAbility = "equip-speech-bubble-appearance"
	EffectModifyAbility_EQUIP_TALK_SOCIAL_ITEM EffectModifyAbility = "equip-talk-social-item"
	EffectModifyAbility_EQUIP_SOUL_GEM EffectModifyAbility = "equip-soul-gem"
)

func (t *EffectModifyAbility) UnmarshalText(text []byte) error {
	*t = EffectModifyAbility(string(text))
	return nil
}


// EffectPassiveMoveanimIdle 枚举类型定义
type EffectPassiveMoveanimIdle string

const (
	EffectPassiveMoveanimIdle_NORMAL EffectPassiveMoveanimIdle = "normal"
	EffectPassiveMoveanimIdle_DEAD EffectPassiveMoveanimIdle = "dead"
	EffectPassiveMoveanimIdle_DEAD_HIDE EffectPassiveMoveanimIdle = "dead-hide"
	EffectPassiveMoveanimIdle_DEAD_BACK EffectPassiveMoveanimIdle = "dead-back"
	EffectPassiveMoveanimIdle_DEAD_FRONT EffectPassiveMoveanimIdle = "dead-front"
	EffectPassiveMoveanimIdle_DEAD_SWIM_AREA EffectPassiveMoveanimIdle = "dead-swim-area"
	EffectPassiveMoveanimIdle_EXHAUSTION EffectPassiveMoveanimIdle = "exhaustion"
	EffectPassiveMoveanimIdle_MOUNT_LINKER EffectPassiveMoveanimIdle = "mount-linker"
	EffectPassiveMoveanimIdle_MOUNT_LINKEE EffectPassiveMoveanimIdle = "mount-linkee"
	EffectPassiveMoveanimIdle_INHALATION_LINKER EffectPassiveMoveanimIdle = "inhalation_linker"
	EffectPassiveMoveanimIdle_INHALATION_LINKEE EffectPassiveMoveanimIdle = "inhalation_linkee"
	EffectPassiveMoveanimIdle_STUN EffectPassiveMoveanimIdle = "stun"
	EffectPassiveMoveanimIdle_STAGGER EffectPassiveMoveanimIdle = "stagger"
	EffectPassiveMoveanimIdle_DOWN EffectPassiveMoveanimIdle = "down"
	EffectPassiveMoveanimIdle_BLOCK EffectPassiveMoveanimIdle = "block"
	EffectPassiveMoveanimIdle_AIR EffectPassiveMoveanimIdle = "air"
	EffectPassiveMoveanimIdle_AIR2 EffectPassiveMoveanimIdle = "air2"
	EffectPassiveMoveanimIdle_AIR3 EffectPassiveMoveanimIdle = "air3"
	EffectPassiveMoveanimIdle_KNEEL EffectPassiveMoveanimIdle = "kneel"
	EffectPassiveMoveanimIdle_MAGNETIC EffectPassiveMoveanimIdle = "magnetic"
	EffectPassiveMoveanimIdle_STIFF EffectPassiveMoveanimIdle = "stiff"
	EffectPassiveMoveanimIdle_FRONT_DOWN EffectPassiveMoveanimIdle = "front_down"
	EffectPassiveMoveanimIdle_BLOCK2 EffectPassiveMoveanimIdle = "block2"
	EffectPassiveMoveanimIdle_FLEE EffectPassiveMoveanimIdle = "flee"
	EffectPassiveMoveanimIdle_KNOCKBACK_STAND EffectPassiveMoveanimIdle = "knockback-stand"
	EffectPassiveMoveanimIdle_KNOCKBACK_KNEEL EffectPassiveMoveanimIdle = "knockback-kneel"
	EffectPassiveMoveanimIdle_KNOCKBACK_FRONTDOWN EffectPassiveMoveanimIdle = "knockback-frontdown"
	EffectPassiveMoveanimIdle_KNOCKBACK_DOWN EffectPassiveMoveanimIdle = "knockback-down"
	EffectPassiveMoveanimIdle_PICKING EffectPassiveMoveanimIdle = "picking"
	EffectPassiveMoveanimIdle_FAST_FREEZING EffectPassiveMoveanimIdle = "fast-freezing"
	EffectPassiveMoveanimIdle_IMPREGNABILITY EffectPassiveMoveanimIdle = "impregnability"
	EffectPassiveMoveanimIdle_HIDE EffectPassiveMoveanimIdle = "hide"
	EffectPassiveMoveanimIdle_BURROW EffectPassiveMoveanimIdle = "burrow"
	EffectPassiveMoveanimIdle_RESTORATION EffectPassiveMoveanimIdle = "restoration"
	EffectPassiveMoveanimIdle_BLOCK3 EffectPassiveMoveanimIdle = "block3"
	EffectPassiveMoveanimIdle_LANDING_SHOCK EffectPassiveMoveanimIdle = "landing-shock"
	EffectPassiveMoveanimIdle_CATCH EffectPassiveMoveanimIdle = "catch"
	EffectPassiveMoveanimIdle_CATCHED EffectPassiveMoveanimIdle = "catched"
	EffectPassiveMoveanimIdle_CATCH_NONE_HUMAN EffectPassiveMoveanimIdle = "catch-none-human"
	EffectPassiveMoveanimIdle_CATCHED_NONE_HUMAN EffectPassiveMoveanimIdle = "catched-none-human"
	EffectPassiveMoveanimIdle_CATCH_FRIEND EffectPassiveMoveanimIdle = "catch-friend"
	EffectPassiveMoveanimIdle_CATCHED_FRIEND EffectPassiveMoveanimIdle = "catched-friend"
	EffectPassiveMoveanimIdle_CATCH_INHALATION EffectPassiveMoveanimIdle = "catch-inhalation"
	EffectPassiveMoveanimIdle_CATCHED_INHALATION EffectPassiveMoveanimIdle = "catched-inhalation"
	EffectPassiveMoveanimIdle_NPC_BLOCK EffectPassiveMoveanimIdle = "npc-block"
	EffectPassiveMoveanimIdle_SIT_DOWN EffectPassiveMoveanimIdle = "sit-down"
	EffectPassiveMoveanimIdle_SILVER_WEP EffectPassiveMoveanimIdle = "silver-wep"
	EffectPassiveMoveanimIdle_IRONFOTESS EffectPassiveMoveanimIdle = "ironfotess"
	EffectPassiveMoveanimIdle_PRESENTATION_LINKE EffectPassiveMoveanimIdle = "presentation-linke"
	EffectPassiveMoveanimIdle_SPIDER_WEB EffectPassiveMoveanimIdle = "spider-web"
	EffectPassiveMoveanimIdle_STATE_SOCIAL EffectPassiveMoveanimIdle = "state-social"
	EffectPassiveMoveanimIdle_BLOCK4 EffectPassiveMoveanimIdle = "block4"
	EffectPassiveMoveanimIdle_DEAD_DUEL EffectPassiveMoveanimIdle = "dead-duel"
)

func (t *EffectPassiveMoveanimIdle) UnmarshalText(text []byte) error {
	*t = EffectPassiveMoveanimIdle(string(text))
	return nil
}


// EffectUiSlot 枚举类型定义
type EffectUiSlot string

const (
	EffectUiSlot_NONE EffectUiSlot = "none"
	EffectUiSlot_BUFF EffectUiSlot = "buff"
	EffectUiSlot_DEBUFF EffectUiSlot = "debuff"
	EffectUiSlot_SYSTEM EffectUiSlot = "system"
	EffectUiSlot_LONG_TERM EffectUiSlot = "long-term"
	EffectUiSlot_BUFF_DISABLE EffectUiSlot = "buff-disable"
)

func (t *EffectUiSlot) UnmarshalText(text []byte) error {
	*t = EffectUiSlot(string(text))
	return nil
}


// EffectUiCategory 枚举类型定义
type EffectUiCategory string

const (
	EffectUiCategory_NONE EffectUiCategory = "none"
	EffectUiCategory_ATTRACTION EffectUiCategory = "attraction"
	EffectUiCategory_ITEM_EVENT EffectUiCategory = "item-event"
	EffectUiCategory_COMBAT_COMMON EffectUiCategory = "combat-common"
	EffectUiCategory_COMBAT_CLASS EffectUiCategory = "combat-class"
	EffectUiCategory_SKILL EffectUiCategory = "skill"
)

func (t *EffectUiCategory) UnmarshalText(text []byte) error {
	*t = EffectUiCategory(string(text))
	return nil
}


// EffectItemType 枚举类型定义
type EffectItemType string

const (
	EffectItemType_NONE EffectItemType = "none"
	EffectItemType_SOUL EffectItemType = "soul"
	EffectItemType_WEAPON EffectItemType = "weapon"
	EffectItemType_BRACELET EffectItemType = "bracelet"
	EffectItemType_NOVA EffectItemType = "nova"
	EffectItemType_SOUL2 EffectItemType = "soul2"
	EffectItemType_GUARDIAN_ATTACK EffectItemType = "guardian-attack"
	EffectItemType_GUARDIAN_DEFEND EffectItemType = "guardian-defend"
	EffectItemType_RING EffectItemType = "ring"
	EffectItemType_EARRING EffectItemType = "earring"
	EffectItemType_NECKLACE EffectItemType = "necklace"
	EffectItemType_GLOVE EffectItemType = "glove"
	EffectItemType_BELT EffectItemType = "belt"
)

func (t *EffectItemType) UnmarshalText(text []byte) error {
	*t = EffectItemType(string(text))
	return nil
}


// EffectBattleRoyalFieldEffectPouchGroup 枚举类型定义
type EffectBattleRoyalFieldEffectPouchGroup string

const (
	EffectBattleRoyalFieldEffectPouchGroup_NONE EffectBattleRoyalFieldEffectPouchGroup = "none"
	EffectBattleRoyalFieldEffectPouchGroup_1 EffectBattleRoyalFieldEffectPouchGroup = "1"
	EffectBattleRoyalFieldEffectPouchGroup_2 EffectBattleRoyalFieldEffectPouchGroup = "2"
	EffectBattleRoyalFieldEffectPouchGroup_3 EffectBattleRoyalFieldEffectPouchGroup = "3"
	EffectBattleRoyalFieldEffectPouchGroup_4 EffectBattleRoyalFieldEffectPouchGroup = "4"
	EffectBattleRoyalFieldEffectPouchGroup_5 EffectBattleRoyalFieldEffectPouchGroup = "5"
)

func (t *EffectBattleRoyalFieldEffectPouchGroup) UnmarshalText(text []byte) error {
	*t = EffectBattleRoyalFieldEffectPouchGroup(string(text))
	return nil
}


// EffectGroceryEffectType 枚举类型定义
type EffectGroceryEffectType string

const (
	EffectGroceryEffectType_HEAL_POTION EffectGroceryEffectType = "heal-potion"
	EffectGroceryEffectType_SP_POTION EffectGroceryEffectType = "sp-potion"
	EffectGroceryEffectType_BUFF_ITEM_01 EffectGroceryEffectType = "buff-item-01"
	EffectGroceryEffectType_BUFF_ITEM_02 EffectGroceryEffectType = "buff-item-02"
	EffectGroceryEffectType_BUFF_ITEM_03 EffectGroceryEffectType = "buff-item-03"
	EffectGroceryEffectType_BUFF_ITEM_04 EffectGroceryEffectType = "buff-item-04"
	EffectGroceryEffectType_BUFF_ITEM_05 EffectGroceryEffectType = "buff-item-05"
	EffectGroceryEffectType_BUFF_ITEM_06 EffectGroceryEffectType = "buff-item-06"
	EffectGroceryEffectType_BUFF_ITEM_07 EffectGroceryEffectType = "buff-item-07"
	EffectGroceryEffectType_BUFF_ITEM_08 EffectGroceryEffectType = "buff-item-08"
	EffectGroceryEffectType_BUFF_ITEM_09 EffectGroceryEffectType = "buff-item-09"
	EffectGroceryEffectType_BUFF_ITEM_10 EffectGroceryEffectType = "buff-item-10"
	EffectGroceryEffectType_BUFF_ITEM_11 EffectGroceryEffectType = "buff-item-11"
	EffectGroceryEffectType_BUFF_ITEM_12 EffectGroceryEffectType = "buff-item-12"
	EffectGroceryEffectType_BUFF_ITEM_13 EffectGroceryEffectType = "buff-item-13"
	EffectGroceryEffectType_BUFF_ITEM_14 EffectGroceryEffectType = "buff-item-14"
	EffectGroceryEffectType_BUFF_ITEM_15 EffectGroceryEffectType = "buff-item-15"
	EffectGroceryEffectType_BUFF_ITEM_16 EffectGroceryEffectType = "buff-item-16"
	EffectGroceryEffectType_BUFF_ITEM_17 EffectGroceryEffectType = "buff-item-17"
	EffectGroceryEffectType_BUFF_ITEM_18 EffectGroceryEffectType = "buff-item-18"
	EffectGroceryEffectType_BUFF_ITEM_19 EffectGroceryEffectType = "buff-item-19"
	EffectGroceryEffectType_BUFF_ITEM_20 EffectGroceryEffectType = "buff-item-20"
	EffectGroceryEffectType_ETC EffectGroceryEffectType = "etc"
)

func (t *EffectGroceryEffectType) UnmarshalText(text []byte) error {
	*t = EffectGroceryEffectType(string(text))
	return nil
}


// EffectDescription2ArgType 枚举类型定义
type EffectDescription2ArgType string

const (
	EffectDescription2ArgType_NONE EffectDescription2ArgType = "none"
	EffectDescription2ArgType_R_INTEGER_PERCENT EffectDescription2ArgType = "r-integer-percent"
	EffectDescription2ArgType_R_INTEGER_DIFF EffectDescription2ArgType = "r-integer-diff"
	EffectDescription2ArgType_R_SUPPORT_PERCENT EffectDescription2ArgType = "r-support-percent"
	EffectDescription2ArgType_R_SUPPORT_DIFF EffectDescription2ArgType = "r-support-diff"
)

func (t *EffectDescription2ArgType) UnmarshalText(text []byte) error {
	*t = EffectDescription2ArgType(string(text))
	return nil
}


// EffectBattleMessageType 枚举类型定义
type EffectBattleMessageType string

const (
	EffectBattleMessageType_NO_ALL_MESSAGE EffectBattleMessageType = "no-all-message"
	EffectBattleMessageType_ATTACH EffectBattleMessageType = "attach"
	EffectBattleMessageType_INTERVAL EffectBattleMessageType = "interval"
	EffectBattleMessageType_ATTACH_INTERVAL EffectBattleMessageType = "attach-interval"
	EffectBattleMessageType_DETACH EffectBattleMessageType = "detach"
	EffectBattleMessageType_ATTACH_DETACH EffectBattleMessageType = "attach-detach"
	EffectBattleMessageType_INTERVAL_DETACH EffectBattleMessageType = "interval-detach"
	EffectBattleMessageType_ALL_MESSAGE EffectBattleMessageType = "all-message"
)

func (t *EffectBattleMessageType) UnmarshalText(text []byte) error {
	*t = EffectBattleMessageType(string(text))
	return nil
}


// EffectDuelWarp 枚举类型定义
type EffectDuelWarp string

const (
	EffectDuelWarp_NONE EffectDuelWarp = "none"
	EffectDuelWarp_WAIT_ZONE EffectDuelWarp = "wait-zone"
	EffectDuelWarp_BATTLE_ZONE EffectDuelWarp = "battle-zone"
)

func (t *EffectDuelWarp) UnmarshalText(text []byte) error {
	*t = EffectDuelWarp(string(text))
	return nil
}


// EffectNone 子结构
type EffectNone struct {
}

// EffectAccumulatedDamageToAnyone 子结构
type EffectAccumulatedDamageToAnyone struct {
	MaxAccumulateDamage  int64 `bns:"max-accumulate-damage;max:9223372036854775807;default:0" json:"max-accumulate-damage" xml:"max-accumulate-damage,attr"`
}

// EffectAccumulatedDamageFrom1 子结构
type EffectAccumulatedDamageFrom1 struct {
	MaxAccumulateDamage  int64 `bns:"max-accumulate-damage;max:9223372036854775807;default:0" json:"max-accumulate-damage" xml:"max-accumulate-damage,attr"`
}

// EffectAccumulatedDamageFrom2 子结构
type EffectAccumulatedDamageFrom2 struct {
	MaxAccumulateDamage  int64 `bns:"max-accumulate-damage;max:9223372036854775807;default:0" json:"max-accumulate-damage" xml:"max-accumulate-damage,attr"`
}

// EffectAccumulatedDamageFrom3 子结构
type EffectAccumulatedDamageFrom3 struct {
	MaxAccumulateDamage  int64 `bns:"max-accumulate-damage;max:9223372036854775807;default:0" json:"max-accumulate-damage" xml:"max-accumulate-damage,attr"`
}

// EffectMeleePhysicalAttack 子结构
type EffectMeleePhysicalAttack struct {
}

// EffectMeleePhysicalAttackHate 子结构
type EffectMeleePhysicalAttackHate struct {
	HateMultiplyValue  int8 `bns:"hate-multiply-value;max:3;default:1" json:"hate-multiply-value" xml:"hate-multiply-value,attr"`
	HateDiffValue      int32 `bns:"hate-diff-value;default:0" json:"hate-diff-value" xml:"hate-diff-value,attr"`
}

// EffectMeleePhysicalAttackDrain 子结构
type EffectMeleePhysicalAttackDrain struct {
}

// EffectForceAttackHpDrain 子结构
type EffectForceAttackHpDrain struct {
}

// EffectForceAttackSpDrain 子结构
type EffectForceAttackSpDrain struct {
}

// EffectMeleePhysicalAttackSpDrain 子结构
type EffectMeleePhysicalAttackSpDrain struct {
}

// EffectMeleePhysicalAttackHpSpDrain 子结构
type EffectMeleePhysicalAttackHpSpDrain struct {
}

// EffectForceAttackHpSpDrain 子结构
type EffectForceAttackHpSpDrain struct {
}

// EffectRangePhysicalAttack 子结构
type EffectRangePhysicalAttack struct {
}

// EffectForceAttack 子结构
type EffectForceAttack struct {
}

// EffectForceAttackHate 子结构
type EffectForceAttackHate struct {
	HateMultiplyValue  int8 `bns:"hate-multiply-value;max:3;default:1" json:"hate-multiply-value" xml:"hate-multiply-value,attr"`
	HateDiffValue      int32 `bns:"hate-diff-value;default:0" json:"hate-diff-value" xml:"hate-diff-value,attr"`
}

// EffectSpeedPhysicalAttack 子结构
type EffectSpeedPhysicalAttack struct {
}

// EffectPartAttack 子结构
type EffectPartAttack struct {
	HeadEffect  []string `bns:"head-effect;repeat:2;max:0" json:"head-effect" xml:"head-effect,attr"`
	BodyEffect  []string `bns:"body-effect;repeat:2;max:0" json:"body-effect" xml:"body-effect,attr"`
	ArmEffect   []string `bns:"arm-effect;repeat:2;max:0" json:"arm-effect" xml:"arm-effect,attr"`
	LegEffect   []string `bns:"leg-effect;repeat:2;max:0" json:"leg-effect" xml:"leg-effect,attr"`
}

// EffectStance 子结构
type EffectStance struct {
	Stance  models.StanceSeq `bns:"stance;required:true;max:0" json:"stance" xml:"stance,attr"`
}

// EffectHpHeal 子结构
type EffectHpHeal struct {
	HpDiff     int32 `bns:"hp-diff;min:-2147483647;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent  int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
}

// EffectHpHealAttackPower 子结构
type EffectHpHealAttackPower struct {
}

// EffectHpDamage 子结构
type EffectHpDamage struct {
	HpDiff                    int64 `bns:"hp-diff;min:-500000000000;max:9223372036854775807;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent                 int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
	PveBossLevelNpcHpDiff     int32 `bns:"pve-boss-level-npc-hp-diff;min:-2147483647;default:0" json:"pve-boss-level-npc-hp-diff" xml:"pve-boss-level-npc-hp-diff,attr"`
	PveBossLevelNpcHpPercent  int16 `bns:"pve-boss-level-npc-hp-percent;min:-32768;max:32767;default:0" json:"pve-boss-level-npc-hp-percent" xml:"pve-boss-level-npc-hp-percent,attr"`
	PvpHpDiff                 int32 `bns:"pvp-hp-diff;min:-2147483647;default:0" json:"pvp-hp-diff" xml:"pvp-hp-diff,attr"`
	PvpHpPercent              int16 `bns:"pvp-hp-percent;min:-32768;max:32767;default:0" json:"pvp-hp-percent" xml:"pvp-hp-percent,attr"`
}

// EffectHpSetFixedValue 子结构
type EffectHpSetFixedValue struct {
}

// EffectHpSetMaxHpFixedPercent 子结构
type EffectHpSetMaxHpFixedPercent struct {
}

// EffectGuardGaugeHeal 子结构
type EffectGuardGaugeHeal struct {
	GuardGaugeDiff     int32 `bns:"guard-gauge-diff;min:-2147483647;default:0" json:"guard-gauge-diff" xml:"guard-gauge-diff,attr"`
	GuardGaugePercent  int16 `bns:"guard-gauge-percent;min:-32768;max:32767;default:0" json:"guard-gauge-percent" xml:"guard-gauge-percent,attr"`
}

// EffectGuardGaugeDamage 子结构
type EffectGuardGaugeDamage struct {
	GuardGaugeDiff     int32 `bns:"guard-gauge-diff;min:-2147483647;default:0" json:"guard-gauge-diff" xml:"guard-gauge-diff,attr"`
	GuardGaugePercent  int16 `bns:"guard-gauge-percent;min:-32768;max:32767;default:0" json:"guard-gauge-percent" xml:"guard-gauge-percent,attr"`
}

// EffectFoodIntervalHpHeal 子结构
type EffectFoodIntervalHpHeal struct {
	HpDiff     int32 `bns:"hp-diff;min:-2147483647;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent  int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
}

// EffectSetImmuneBreaker 子结构
type EffectSetImmuneBreaker struct {
	ImmuneBreakerAttribute  EffectSetImmuneBreakerImmuneBreakerAttribute `bns:"immune-breaker-attribute;max:0;default:none" json:"immune-breaker-attribute" xml:"immune-breaker-attribute,attr"`
	ImmuneBreakerCount      int8 `bns:"immune-breaker-count;min:-128;max:127;default:0" json:"immune-breaker-count" xml:"immune-breaker-count,attr"`
	ImmuneBreakerDuration   string `bns:"immune-breaker-duration;min:-2147483647;default:0" json:"immune-breaker-duration" xml:"immune-breaker-duration,attr"`
}

// EffectSetImmuneBreakerImmuneBreakerAttribute 枚举类型定义
type EffectSetImmuneBreakerImmuneBreakerAttribute string

const (
	EffectSetImmuneBreakerImmuneBreakerAttribute_NONE EffectSetImmuneBreakerImmuneBreakerAttribute = "none"
	EffectSetImmuneBreakerImmuneBreakerAttribute_회복 EffectSetImmuneBreakerImmuneBreakerAttribute = "회복"
	EffectSetImmuneBreakerImmuneBreakerAttribute_진드기 EffectSetImmuneBreakerImmuneBreakerAttribute = "진드기"
	EffectSetImmuneBreakerImmuneBreakerAttribute_불 EffectSetImmuneBreakerImmuneBreakerAttribute = "불"
	EffectSetImmuneBreakerImmuneBreakerAttribute_은사 EffectSetImmuneBreakerImmuneBreakerAttribute = "은사"
	EffectSetImmuneBreakerImmuneBreakerAttribute_거미줄 EffectSetImmuneBreakerImmuneBreakerAttribute = "거미줄"
	EffectSetImmuneBreakerImmuneBreakerAttribute_독 EffectSetImmuneBreakerImmuneBreakerAttribute = "독"
	EffectSetImmuneBreakerImmuneBreakerAttribute_은신 EffectSetImmuneBreakerImmuneBreakerAttribute = "은신"
	EffectSetImmuneBreakerImmuneBreakerAttribute_투명 EffectSetImmuneBreakerImmuneBreakerAttribute = "투명"
	EffectSetImmuneBreakerImmuneBreakerAttribute_광기 EffectSetImmuneBreakerImmuneBreakerAttribute = "광기"
	EffectSetImmuneBreakerImmuneBreakerAttribute_얼음감옥 EffectSetImmuneBreakerImmuneBreakerAttribute = "얼음감옥"
	EffectSetImmuneBreakerImmuneBreakerAttribute_독나방 EffectSetImmuneBreakerImmuneBreakerAttribute = "독나방"
	EffectSetImmuneBreakerImmuneBreakerAttribute_가젯드랍 EffectSetImmuneBreakerImmuneBreakerAttribute = "가젯드랍"
	EffectSetImmuneBreakerImmuneBreakerAttribute_다운 EffectSetImmuneBreakerImmuneBreakerAttribute = "다운"
	EffectSetImmuneBreakerImmuneBreakerAttribute_넉백대시 EffectSetImmuneBreakerImmuneBreakerAttribute = "넉백대시"
	EffectSetImmuneBreakerImmuneBreakerAttribute_방어불가 EffectSetImmuneBreakerImmuneBreakerAttribute = "방어불가"
	EffectSetImmuneBreakerImmuneBreakerAttribute_도발 EffectSetImmuneBreakerImmuneBreakerAttribute = "도발"
	EffectSetImmuneBreakerImmuneBreakerAttribute_도망 EffectSetImmuneBreakerImmuneBreakerAttribute = "도망"
	EffectSetImmuneBreakerImmuneBreakerAttribute_이동불가 EffectSetImmuneBreakerImmuneBreakerAttribute = "이동불가"
	EffectSetImmuneBreakerImmuneBreakerAttribute_대시불가 EffectSetImmuneBreakerImmuneBreakerAttribute = "대시불가"
	EffectSetImmuneBreakerImmuneBreakerAttribute_감속 EffectSetImmuneBreakerImmuneBreakerAttribute = "감속"
	EffectSetImmuneBreakerImmuneBreakerAttribute_기절 EffectSetImmuneBreakerImmuneBreakerAttribute = "기절"
	EffectSetImmuneBreakerImmuneBreakerAttribute_얼어붙음 EffectSetImmuneBreakerImmuneBreakerAttribute = "얼어붙음"
	EffectSetImmuneBreakerImmuneBreakerAttribute_행동불가 EffectSetImmuneBreakerImmuneBreakerAttribute = "행동불가"
	EffectSetImmuneBreakerImmuneBreakerAttribute_출혈 EffectSetImmuneBreakerImmuneBreakerAttribute = "출혈"
	EffectSetImmuneBreakerImmuneBreakerAttribute_치유 EffectSetImmuneBreakerImmuneBreakerAttribute = "치유"
	EffectSetImmuneBreakerImmuneBreakerAttribute_얼음 EffectSetImmuneBreakerImmuneBreakerAttribute = "얼음"
	EffectSetImmuneBreakerImmuneBreakerAttribute_맹독 EffectSetImmuneBreakerImmuneBreakerAttribute = "맹독"
	EffectSetImmuneBreakerImmuneBreakerAttribute_막기 EffectSetImmuneBreakerImmuneBreakerAttribute = "막기"
	EffectSetImmuneBreakerImmuneBreakerAttribute_속박 EffectSetImmuneBreakerImmuneBreakerAttribute = "속박"
	EffectSetImmuneBreakerImmuneBreakerAttribute_제압 EffectSetImmuneBreakerImmuneBreakerAttribute = "제압"
	EffectSetImmuneBreakerImmuneBreakerAttribute_위치바꾸기 EffectSetImmuneBreakerImmuneBreakerAttribute = "위치바꾸기"
	EffectSetImmuneBreakerImmuneBreakerAttribute_장악연계 EffectSetImmuneBreakerImmuneBreakerAttribute = "장악연계"
	EffectSetImmuneBreakerImmuneBreakerAttribute_무적 EffectSetImmuneBreakerImmuneBreakerAttribute = "무적"
	EffectSetImmuneBreakerImmuneBreakerAttribute_멍해짐 EffectSetImmuneBreakerImmuneBreakerAttribute = "멍해짐"
	EffectSetImmuneBreakerImmuneBreakerAttribute_앞차기 EffectSetImmuneBreakerImmuneBreakerAttribute = "앞차기"
	EffectSetImmuneBreakerImmuneBreakerAttribute_혼절 EffectSetImmuneBreakerImmuneBreakerAttribute = "혼절"
	EffectSetImmuneBreakerImmuneBreakerAttribute_광폭해짐 EffectSetImmuneBreakerImmuneBreakerAttribute = "광폭해짐"
	EffectSetImmuneBreakerImmuneBreakerAttribute_공중 EffectSetImmuneBreakerImmuneBreakerAttribute = "공중"
	EffectSetImmuneBreakerImmuneBreakerAttribute_그로기 EffectSetImmuneBreakerImmuneBreakerAttribute = "그로기"
	EffectSetImmuneBreakerImmuneBreakerAttribute_난무 EffectSetImmuneBreakerImmuneBreakerAttribute = "난무"
	EffectSetImmuneBreakerImmuneBreakerAttribute_넉백 EffectSetImmuneBreakerImmuneBreakerAttribute = "넉백"
	EffectSetImmuneBreakerImmuneBreakerAttribute_흡공 EffectSetImmuneBreakerImmuneBreakerAttribute = "흡공"
	EffectSetImmuneBreakerImmuneBreakerAttribute_퀘스트_1 EffectSetImmuneBreakerImmuneBreakerAttribute = "퀘스트-1"
	EffectSetImmuneBreakerImmuneBreakerAttribute_퀘스트_2 EffectSetImmuneBreakerImmuneBreakerAttribute = "퀘스트-2"
	EffectSetImmuneBreakerImmuneBreakerAttribute_퀘스트_3 EffectSetImmuneBreakerImmuneBreakerAttribute = "퀘스트-3"
	EffectSetImmuneBreakerImmuneBreakerAttribute_퀘스트_4 EffectSetImmuneBreakerImmuneBreakerAttribute = "퀘스트-4"
	EffectSetImmuneBreakerImmuneBreakerAttribute_퀘스트_5 EffectSetImmuneBreakerImmuneBreakerAttribute = "퀘스트-5"
	EffectSetImmuneBreakerImmuneBreakerAttribute_대상공중 EffectSetImmuneBreakerImmuneBreakerAttribute = "대상공중"
	EffectSetImmuneBreakerImmuneBreakerAttribute_보스_1 EffectSetImmuneBreakerImmuneBreakerAttribute = "보스-1"
	EffectSetImmuneBreakerImmuneBreakerAttribute_보스_2 EffectSetImmuneBreakerImmuneBreakerAttribute = "보스-2"
	EffectSetImmuneBreakerImmuneBreakerAttribute_보스_3 EffectSetImmuneBreakerImmuneBreakerAttribute = "보스-3"
	EffectSetImmuneBreakerImmuneBreakerAttribute_보스대쉬 EffectSetImmuneBreakerImmuneBreakerAttribute = "보스대쉬"
	EffectSetImmuneBreakerImmuneBreakerAttribute_그림자 EffectSetImmuneBreakerImmuneBreakerAttribute = "그림자"
	EffectSetImmuneBreakerImmuneBreakerAttribute_중첩불가1 EffectSetImmuneBreakerImmuneBreakerAttribute = "중첩불가1"
	EffectSetImmuneBreakerImmuneBreakerAttribute_중첩불가2 EffectSetImmuneBreakerImmuneBreakerAttribute = "중첩불가2"
	EffectSetImmuneBreakerImmuneBreakerAttribute_조건만족 EffectSetImmuneBreakerImmuneBreakerAttribute = "조건만족"
	EffectSetImmuneBreakerImmuneBreakerAttribute_소환사독 EffectSetImmuneBreakerImmuneBreakerAttribute = "소환사독"
	EffectSetImmuneBreakerImmuneBreakerAttribute_탱킹장판 EffectSetImmuneBreakerImmuneBreakerAttribute = "탱킹장판"
	EffectSetImmuneBreakerImmuneBreakerAttribute_검막 EffectSetImmuneBreakerImmuneBreakerAttribute = "검막"
	EffectSetImmuneBreakerImmuneBreakerAttribute_비트 EffectSetImmuneBreakerImmuneBreakerAttribute = "비트"
	EffectSetImmuneBreakerImmuneBreakerAttribute_홍옥 EffectSetImmuneBreakerImmuneBreakerAttribute = "홍옥"
	EffectSetImmuneBreakerImmuneBreakerAttribute_녹주석 EffectSetImmuneBreakerImmuneBreakerAttribute = "녹주석"
	EffectSetImmuneBreakerImmuneBreakerAttribute_보스저항_1 EffectSetImmuneBreakerImmuneBreakerAttribute = "보스저항-1"
	EffectSetImmuneBreakerImmuneBreakerAttribute_보스저항_2 EffectSetImmuneBreakerImmuneBreakerAttribute = "보스저항-2"
	EffectSetImmuneBreakerImmuneBreakerAttribute_보스저항_3 EffectSetImmuneBreakerImmuneBreakerAttribute = "보스저항-3"
	EffectSetImmuneBreakerImmuneBreakerAttribute_보스저항_4 EffectSetImmuneBreakerImmuneBreakerAttribute = "보스저항-4"
	EffectSetImmuneBreakerImmuneBreakerAttribute_보스저항_5 EffectSetImmuneBreakerImmuneBreakerAttribute = "보스저항-5"
	EffectSetImmuneBreakerImmuneBreakerAttribute_낙인저항_1 EffectSetImmuneBreakerImmuneBreakerAttribute = "낙인저항-1"
	EffectSetImmuneBreakerImmuneBreakerAttribute_낙인저항_2 EffectSetImmuneBreakerImmuneBreakerAttribute = "낙인저항-2"
	EffectSetImmuneBreakerImmuneBreakerAttribute_낙인저항_3 EffectSetImmuneBreakerImmuneBreakerAttribute = "낙인저항-3"
	EffectSetImmuneBreakerImmuneBreakerAttribute_낙인저항_4 EffectSetImmuneBreakerImmuneBreakerAttribute = "낙인저항-4"
	EffectSetImmuneBreakerImmuneBreakerAttribute_마성_1 EffectSetImmuneBreakerImmuneBreakerAttribute = "마성-1"
	EffectSetImmuneBreakerImmuneBreakerAttribute_마성_2 EffectSetImmuneBreakerImmuneBreakerAttribute = "마성-2"
	EffectSetImmuneBreakerImmuneBreakerAttribute_마성_3 EffectSetImmuneBreakerImmuneBreakerAttribute = "마성-3"
	EffectSetImmuneBreakerImmuneBreakerAttribute_마성_4 EffectSetImmuneBreakerImmuneBreakerAttribute = "마성-4"
	EffectSetImmuneBreakerImmuneBreakerAttribute_주술체 EffectSetImmuneBreakerImmuneBreakerAttribute = "주술체"
	EffectSetImmuneBreakerImmuneBreakerAttribute_소울 EffectSetImmuneBreakerImmuneBreakerAttribute = "소울"
	EffectSetImmuneBreakerImmuneBreakerAttribute_부적 EffectSetImmuneBreakerImmuneBreakerAttribute = "부적"
	EffectSetImmuneBreakerImmuneBreakerAttribute_환마 EffectSetImmuneBreakerImmuneBreakerAttribute = "환마"
	EffectSetImmuneBreakerImmuneBreakerAttribute_반사 EffectSetImmuneBreakerImmuneBreakerAttribute = "반사"
	EffectSetImmuneBreakerImmuneBreakerAttribute_NPC_1 EffectSetImmuneBreakerImmuneBreakerAttribute = "NPC-1"
	EffectSetImmuneBreakerImmuneBreakerAttribute_NPC_2 EffectSetImmuneBreakerImmuneBreakerAttribute = "NPC-2"
	EffectSetImmuneBreakerImmuneBreakerAttribute_NPC_3 EffectSetImmuneBreakerImmuneBreakerAttribute = "NPC-3"
	EffectSetImmuneBreakerImmuneBreakerAttribute_NPC_4 EffectSetImmuneBreakerImmuneBreakerAttribute = "NPC-4"
	EffectSetImmuneBreakerImmuneBreakerAttribute_NPC_5 EffectSetImmuneBreakerImmuneBreakerAttribute = "NPC-5"
	EffectSetImmuneBreakerImmuneBreakerAttribute_NPC_6 EffectSetImmuneBreakerImmuneBreakerAttribute = "NPC-6"
	EffectSetImmuneBreakerImmuneBreakerAttribute_NPC_7 EffectSetImmuneBreakerImmuneBreakerAttribute = "NPC-7"
	EffectSetImmuneBreakerImmuneBreakerAttribute_NPC_8 EffectSetImmuneBreakerImmuneBreakerAttribute = "NPC-8"
	EffectSetImmuneBreakerImmuneBreakerAttribute_NPC_9 EffectSetImmuneBreakerImmuneBreakerAttribute = "NPC-9"
	EffectSetImmuneBreakerImmuneBreakerAttribute_NPC_10 EffectSetImmuneBreakerImmuneBreakerAttribute = "NPC-10"
	EffectSetImmuneBreakerImmuneBreakerAttribute_낙인저항_5 EffectSetImmuneBreakerImmuneBreakerAttribute = "낙인저항-5"
	EffectSetImmuneBreakerImmuneBreakerAttribute_낙인저항_6 EffectSetImmuneBreakerImmuneBreakerAttribute = "낙인저항-6"
	EffectSetImmuneBreakerImmuneBreakerAttribute_낙인저항_7 EffectSetImmuneBreakerImmuneBreakerAttribute = "낙인저항-7"
	EffectSetImmuneBreakerImmuneBreakerAttribute_낙인저항_8 EffectSetImmuneBreakerImmuneBreakerAttribute = "낙인저항-8"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_1 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-1"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_2 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-2"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_3 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-3"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_4 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-4"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_5 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-5"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_6 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-6"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_7 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-7"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_8 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-8"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_9 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-9"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_10 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-10"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_11 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-11"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_12 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-12"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_13 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-13"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_14 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-14"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_15 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-15"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_16 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-16"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_17 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-17"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_18 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-18"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_19 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-19"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_20 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-20"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_21 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-21"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_22 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-22"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_23 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-23"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_24 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-24"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_25 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-25"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_26 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-26"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_27 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-27"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_28 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-28"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_29 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-29"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_30 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-30"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_31 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-31"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_32 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-32"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_33 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-33"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_34 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-34"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_35 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-35"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_36 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-36"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_37 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-37"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_38 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-38"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_39 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-39"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_40 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-40"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_41 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-41"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_42 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-42"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_43 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-43"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_44 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-44"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_45 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-45"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_46 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-46"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_47 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-47"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_48 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-48"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_49 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-49"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_50 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-50"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_51 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-51"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_52 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-52"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_53 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-53"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_54 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-54"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_55 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-55"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_56 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-56"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_57 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-57"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_58 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-58"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_59 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-59"
	EffectSetImmuneBreakerImmuneBreakerAttribute_클래스_60 EffectSetImmuneBreakerImmuneBreakerAttribute = "클래스-60"
	EffectSetImmuneBreakerImmuneBreakerAttribute_아이템조건_1 EffectSetImmuneBreakerImmuneBreakerAttribute = "아이템조건-1"
	EffectSetImmuneBreakerImmuneBreakerAttribute_어택글라이드 EffectSetImmuneBreakerImmuneBreakerAttribute = "어택글라이드"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_1 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-1"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_2 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-2"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_3 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-3"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_4 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-4"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_5 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-5"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_6 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-6"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_7 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-7"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_8 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-8"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_9 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-9"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_10 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-10"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_11 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-11"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_12 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-12"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_13 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-13"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_14 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-14"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_15 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-15"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_16 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-16"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_17 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-17"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_18 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-18"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_19 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-19"
	EffectSetImmuneBreakerImmuneBreakerAttribute_문양_20 EffectSetImmuneBreakerImmuneBreakerAttribute = "문양-20"
	EffectSetImmuneBreakerImmuneBreakerAttribute_기믹_1 EffectSetImmuneBreakerImmuneBreakerAttribute = "기믹-1"
	EffectSetImmuneBreakerImmuneBreakerAttribute_기믹_2 EffectSetImmuneBreakerImmuneBreakerAttribute = "기믹-2"
	EffectSetImmuneBreakerImmuneBreakerAttribute_기믹_3 EffectSetImmuneBreakerImmuneBreakerAttribute = "기믹-3"
	EffectSetImmuneBreakerImmuneBreakerAttribute_기믹_4 EffectSetImmuneBreakerImmuneBreakerAttribute = "기믹-4"
	EffectSetImmuneBreakerImmuneBreakerAttribute_기믹_5 EffectSetImmuneBreakerImmuneBreakerAttribute = "기믹-5"
	EffectSetImmuneBreakerImmuneBreakerAttribute_던전보스_1 EffectSetImmuneBreakerImmuneBreakerAttribute = "던전보스-1"
	EffectSetImmuneBreakerImmuneBreakerAttribute_기믹_6 EffectSetImmuneBreakerImmuneBreakerAttribute = "기믹-6"
	EffectSetImmuneBreakerImmuneBreakerAttribute_기믹_7 EffectSetImmuneBreakerImmuneBreakerAttribute = "기믹-7"
	EffectSetImmuneBreakerImmuneBreakerAttribute_기믹_8 EffectSetImmuneBreakerImmuneBreakerAttribute = "기믹-8"
	EffectSetImmuneBreakerImmuneBreakerAttribute_기믹_9 EffectSetImmuneBreakerImmuneBreakerAttribute = "기믹-9"
	EffectSetImmuneBreakerImmuneBreakerAttribute_기믹_10 EffectSetImmuneBreakerImmuneBreakerAttribute = "기믹-10"
	EffectSetImmuneBreakerImmuneBreakerAttribute_중첩불가3 EffectSetImmuneBreakerImmuneBreakerAttribute = "중첩불가3"
)

func (t *EffectSetImmuneBreakerImmuneBreakerAttribute) UnmarshalText(text []byte) error {
	*t = EffectSetImmuneBreakerImmuneBreakerAttribute(string(text))
	return nil
}


// EffectSpHeal 子结构
type EffectSpHeal struct {
}

// EffectSpDamage 子结构
type EffectSpDamage struct {
}

// EffectDesireIncrease 子结构
type EffectDesireIncrease struct {
	HateDiff                int16 `bns:"hate-diff;min:-32768;max:32767;default:0" json:"hate-diff" xml:"hate-diff,attr"`
	DesireAttackNormalDiff  int16 `bns:"desire-attack-normal-diff;min:-32768;max:32767;default:0" json:"desire-attack-normal-diff" xml:"desire-attack-normal-diff,attr"`
}

// EffectSetMinHate 子结构
type EffectSetMinHate struct {
}

// EffectSetMaxHate 子结构
type EffectSetMaxHate struct {
}

// EffectRuinPhantom 子结构
type EffectRuinPhantom struct {
}

// EffectShoutPhysicalAttack 子结构
type EffectShoutPhysicalAttack struct {
	ShoutPowerPercent  int16 `bns:"shout-power-percent;max:5000;default:0" json:"shout-power-percent" xml:"shout-power-percent,attr"`
}

// EffectResurrection 子结构
type EffectResurrection struct {
	HpDiff     int32 `bns:"hp-diff;min:-2147483647;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent  int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
}

// EffectHpDrain 子结构
type EffectHpDrain struct {
	HpDiff                    int32 `bns:"hp-diff;min:-2147483647;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent                 int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
	PveBossLevelNpcHpDiff     int32 `bns:"pve-boss-level-npc-hp-diff;min:-2147483647;default:0" json:"pve-boss-level-npc-hp-diff" xml:"pve-boss-level-npc-hp-diff,attr"`
	PveBossLevelNpcHpPercent  int16 `bns:"pve-boss-level-npc-hp-percent;min:-32768;max:32767;default:0" json:"pve-boss-level-npc-hp-percent" xml:"pve-boss-level-npc-hp-percent,attr"`
	PvpHpDiff                 int32 `bns:"pvp-hp-diff;min:-2147483647;default:0" json:"pvp-hp-diff" xml:"pvp-hp-diff,attr"`
	PvpHpPercent              int16 `bns:"pvp-hp-percent;min:-32768;max:32767;default:0" json:"pvp-hp-percent" xml:"pvp-hp-percent,attr"`
}

// EffectHpTransfer 子结构
type EffectHpTransfer struct {
	HpDiff      int32 `bns:"hp-diff;min:-2147483647;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent   int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
	LimitHpMin  int16 `bns:"limit-hp-min;min:-32768;max:32767;default:0" json:"limit-hp-min" xml:"limit-hp-min,attr"`
}

// EffectCastCancel 子结构
type EffectCastCancel struct {
}

// EffectUnlink 子结构
type EffectUnlink struct {
}

// EffectExtendLink 子结构
type EffectExtendLink struct {
	ExtendDuration  string `bns:"extend-duration;required:true;max:60000" json:"extend-duration" xml:"extend-duration,attr"`
}

// EffectExtendEffect 子结构
type EffectExtendEffect struct {
	EffectType      string `bns:"effect-type;required:true;max:0" json:"effect-type" xml:"effect-type,attr"`
	ExtendDuration  string `bns:"extend-duration;required:true;max:60000" json:"extend-duration" xml:"extend-duration,attr"`
}

// EffectFluctuationTimeEffect 子结构
type EffectFluctuationTimeEffect struct {
	EffectType                     string `bns:"effect-type;required:true;max:0" json:"effect-type" xml:"effect-type,attr"`
	FluctuationTimeEffectDuration  string `bns:"fluctuation-time-effect-duration;required:true;min:-2147483647;max:36000000" json:"fluctuation-time-effect-duration" xml:"fluctuation-time-effect-duration,attr"`
	EffectDurationFluctuationMax   string `bns:"effect-duration-fluctuation-max;required:true;min:-2147483647;max:36000000" json:"effect-duration-fluctuation-max" xml:"effect-duration-fluctuation-max,attr"`
}

// EffectDispelType 子结构
type EffectDispelType struct {
}

// EffectDispelAttribute 子结构
type EffectDispelAttribute struct {
}

// EffectDispelBuff 子结构
type EffectDispelBuff struct {
}

// EffectDispelDebuff 子结构
type EffectDispelDebuff struct {
}

// EffectTransit 子结构
type EffectTransit struct {
	ZoneId   int32 `bns:"zone-id;required:true;max:65535" json:"zone-id" xml:"zone-id,attr"`
	PcSpawn  int8 `bns:"pc-spawn;max:127;default:0" json:"pc-spawn" xml:"pc-spawn,attr"`
}

// EffectReturn 子结构
type EffectReturn struct {
}

// EffectReturnToBasecamp 子结构
type EffectReturnToBasecamp struct {
	Basecamp  string `bns:"basecamp;required:true;max:0" json:"basecamp" xml:"basecamp,attr"`
}

// EffectReturnSimSkill 子结构
type EffectReturnSimSkill struct {
	Skill   string `bns:"skill;required:true;max:0" json:"skill" xml:"skill,attr"`
	Skill3  string `bns:"skill3;required:true;max:0" json:"skill3" xml:"skill3,attr"`
	Finish  bool `bns:"finish;max:0;default:n" json:"finish" xml:"finish,attr"`
}

// EffectInstantaneousDeath 子结构
type EffectInstantaneousDeath struct {
	DeathProbability  int8 `bns:"death-probability;max:100;default:0" json:"death-probability" xml:"death-probability,attr"`
	Exhaustion        bool `bns:"exhaustion;max:0;default:n" json:"exhaustion" xml:"exhaustion,attr"`
}

// EffectInternalForceAttack 子结构
type EffectInternalForceAttack struct {
	AdditionalPowerProbability  int8 `bns:"additional-power-probability;max:100;default:100" json:"additional-power-probability" xml:"additional-power-probability,attr"`
	AdditionalPowerPercent      int16 `bns:"additional-power-percent;min:-32768;max:32767;default:0" json:"additional-power-percent" xml:"additional-power-percent,attr"`
	AdditionalPowerDiff         int16 `bns:"additional-power-diff;min:-32768;max:32767;default:0" json:"additional-power-diff" xml:"additional-power-diff,attr"`
}

// EffectRefillVitality 子结构
type EffectRefillVitality struct {
}

// EffectRecoveryContentQuota 子结构
type EffectRecoveryContentQuota struct {
	ContentQuotaId   int32 `bns:"content-quota-id;default:0" json:"content-quota-id" xml:"content-quota-id,attr"`
	Value            int16 `bns:"value;max:32767;default:0" json:"value" xml:"value,attr"`
	RestrictQuotaId  int32 `bns:"restrict-quota-id;default:0" json:"restrict-quota-id" xml:"restrict-quota-id,attr"`
}

// EffectIncreaseSpecialSkillGauge 子结构
type EffectIncreaseSpecialSkillGauge struct {
	IncreaseAmount  int16 `bns:"increase-amount;min:-32768;max:32767;default:0" json:"increase-amount" xml:"increase-amount,attr"`
}

// EffectIncreaseCasterSpecialSkillGauge 子结构
type EffectIncreaseCasterSpecialSkillGauge struct {
	IncreaseAmount  int16 `bns:"increase-amount;min:-32768;max:32767;default:0" json:"increase-amount" xml:"increase-amount,attr"`
}

// EffectModifyBreakGauge 子结构
type EffectModifyBreakGauge struct {
}

// EffectAdditionalHpHeal 子结构
type EffectAdditionalHpHeal struct {
}

// EffectBound 子结构
type EffectBound struct {
}

// EffectLink 子结构
type EffectLink struct {
	LinkType                EffectLinkLinkType `bns:"link-type;required:true;max:0" json:"link-type" xml:"link-type,attr"`
	LinkStage               EffectLinkLinkStage `bns:"link-stage;required:true;max:0" json:"link-stage" xml:"link-stage,attr"`
	CatchCasterEffect       string `bns:"catch-caster-effect;max:0" json:"catch-caster-effect" xml:"catch-caster-effect,attr"`
	CatchTargetEffect       string `bns:"catch-target-effect;max:0" json:"catch-target-effect" xml:"catch-target-effect,attr"`
	DetachEffect            string `bns:"detach-effect;max:0" json:"detach-effect" xml:"detach-effect,attr"`
	DetachAngleByDispeled   EffectLinkDetachAngleByDispeled `bns:"detach-angle-by-dispeled;max:0;default:0" json:"detach-angle-by-dispeled" xml:"detach-angle-by-dispeled,attr"`
	DetachMarginByDispeled  models.Distance `bns:"detach-margin-by-dispeled;min:-32768;max:32767;default:0" json:"detach-margin-by-dispeled" xml:"detach-margin-by-dispeled,attr"`
	DetachAngleByTimeout    EffectLinkDetachAngleByTimeout `bns:"detach-angle-by-timeout;max:0;default:0" json:"detach-angle-by-timeout" xml:"detach-angle-by-timeout,attr"`
	DetachMarginByTimeout   models.Distance `bns:"detach-margin-by-timeout;min:-32768;max:32767;default:0" json:"detach-margin-by-timeout" xml:"detach-margin-by-timeout,attr"`
}

// EffectLinkLinkType 枚举类型定义
type EffectLinkLinkType string

const (
	EffectLinkLinkType_NONE EffectLinkLinkType = "none"
	EffectLinkLinkType_MOUNT EffectLinkLinkType = "mount"
	EffectLinkLinkType_INHALATION EffectLinkLinkType = "inhalation"
	EffectLinkLinkType_SLUGFEST EffectLinkLinkType = "slugfest"
	EffectLinkLinkType_CATCH EffectLinkLinkType = "catch"
	EffectLinkLinkType_CATCH_NONE_HUMAN EffectLinkLinkType = "catch-none-human"
	EffectLinkLinkType_CATCH_FRIEND EffectLinkLinkType = "catch-friend"
	EffectLinkLinkType_INHALATION_CATCH EffectLinkLinkType = "inhalation-catch"
	EffectLinkLinkType_RANGE_CATCH EffectLinkLinkType = "range-catch"
)

func (t *EffectLinkLinkType) UnmarshalText(text []byte) error {
	*t = EffectLinkLinkType(string(text))
	return nil
}


// EffectLinkLinkStage 枚举类型定义
type EffectLinkLinkStage string

const (
	EffectLinkLinkStage_NONE EffectLinkLinkStage = "none"
	EffectLinkLinkStage_STAGE_1 EffectLinkLinkStage = "stage-1"
	EffectLinkLinkStage_STAGE_2 EffectLinkLinkStage = "stage-2"
)

func (t *EffectLinkLinkStage) UnmarshalText(text []byte) error {
	*t = EffectLinkLinkStage(string(text))
	return nil
}


// EffectLinkDetachAngleByDispeled 枚举类型定义
type EffectLinkDetachAngleByDispeled string

const (
	EffectLinkDetachAngleByDispeled_0 EffectLinkDetachAngleByDispeled = "0"
	EffectLinkDetachAngleByDispeled_45 EffectLinkDetachAngleByDispeled = "45"
	EffectLinkDetachAngleByDispeled_90 EffectLinkDetachAngleByDispeled = "90"
	EffectLinkDetachAngleByDispeled_135 EffectLinkDetachAngleByDispeled = "135"
	EffectLinkDetachAngleByDispeled_180 EffectLinkDetachAngleByDispeled = "180"
	EffectLinkDetachAngleByDispeled_225 EffectLinkDetachAngleByDispeled = "225"
	EffectLinkDetachAngleByDispeled_270 EffectLinkDetachAngleByDispeled = "270"
	EffectLinkDetachAngleByDispeled_315 EffectLinkDetachAngleByDispeled = "315"
)

func (t *EffectLinkDetachAngleByDispeled) UnmarshalText(text []byte) error {
	*t = EffectLinkDetachAngleByDispeled(string(text))
	return nil
}


// EffectLinkDetachAngleByTimeout 枚举类型定义
type EffectLinkDetachAngleByTimeout string

const (
	EffectLinkDetachAngleByTimeout_0 EffectLinkDetachAngleByTimeout = "0"
	EffectLinkDetachAngleByTimeout_45 EffectLinkDetachAngleByTimeout = "45"
	EffectLinkDetachAngleByTimeout_90 EffectLinkDetachAngleByTimeout = "90"
	EffectLinkDetachAngleByTimeout_135 EffectLinkDetachAngleByTimeout = "135"
	EffectLinkDetachAngleByTimeout_180 EffectLinkDetachAngleByTimeout = "180"
	EffectLinkDetachAngleByTimeout_225 EffectLinkDetachAngleByTimeout = "225"
	EffectLinkDetachAngleByTimeout_270 EffectLinkDetachAngleByTimeout = "270"
	EffectLinkDetachAngleByTimeout_315 EffectLinkDetachAngleByTimeout = "315"
)

func (t *EffectLinkDetachAngleByTimeout) UnmarshalText(text []byte) error {
	*t = EffectLinkDetachAngleByTimeout(string(text))
	return nil
}


// EffectKnockback 子结构
type EffectKnockback struct {
	KnockbackSpeed       models.Velocity `bns:"knockback-speed;required:true;max:80000" json:"knockback-speed" xml:"knockback-speed,attr"`
	CasterDash           bool `bns:"caster-dash;max:0;default:n" json:"caster-dash" xml:"caster-dash,attr"`
	KnockbackDirection   EffectKnockbackKnockbackDirection `bns:"knockback-direction;max:0;default:push" json:"knockback-direction" xml:"knockback-direction,attr"`
	KnockbackType        EffectKnockbackKnockbackType `bns:"knockback-type;max:0;default:throw" json:"knockback-type" xml:"knockback-type,attr"`
	TargetYawToCaster    bool `bns:"target-yaw-to-caster;max:0;default:n" json:"target-yaw-to-caster" xml:"target-yaw-to-caster,attr"`
	DoNotApplyBlockMove  bool `bns:"do-not-apply-block-move;max:0;default:n" json:"do-not-apply-block-move" xml:"do-not-apply-block-move,attr"`
}

// EffectKnockbackKnockbackDirection 枚举类型定义
type EffectKnockbackKnockbackDirection string

const (
	EffectKnockbackKnockbackDirection_PUSH EffectKnockbackKnockbackDirection = "push"
	EffectKnockbackKnockbackDirection_PULL EffectKnockbackKnockbackDirection = "pull"
	EffectKnockbackKnockbackDirection_LEFT EffectKnockbackKnockbackDirection = "left"
	EffectKnockbackKnockbackDirection_RIGHT EffectKnockbackKnockbackDirection = "right"
)

func (t *EffectKnockbackKnockbackDirection) UnmarshalText(text []byte) error {
	*t = EffectKnockbackKnockbackDirection(string(text))
	return nil
}


// EffectKnockbackKnockbackType 枚举类型定义
type EffectKnockbackKnockbackType string

const (
	EffectKnockbackKnockbackType_THROW EffectKnockbackKnockbackType = "throw"
	EffectKnockbackKnockbackType_ROLL EffectKnockbackKnockbackType = "roll"
)

func (t *EffectKnockbackKnockbackType) UnmarshalText(text []byte) error {
	*t = EffectKnockbackKnockbackType(string(text))
	return nil
}


// EffectTumbling 子结构
type EffectTumbling struct {
	TumblingSpeed      models.Velocity `bns:"tumbling-speed;required:true;max:80000" json:"tumbling-speed" xml:"tumbling-speed,attr"`
	TumblingDirection  EffectTumblingTumblingDirection `bns:"tumbling-direction;required:true;max:0" json:"tumbling-direction" xml:"tumbling-direction,attr"`
	TargetYawToBack    bool `bns:"target-yaw-to-back;max:0;default:n" json:"target-yaw-to-back" xml:"target-yaw-to-back,attr"`
}

// EffectTumblingTumblingDirection 枚举类型定义
type EffectTumblingTumblingDirection string

const (
	EffectTumblingTumblingDirection_FRONT EffectTumblingTumblingDirection = "front"
	EffectTumblingTumblingDirection_BACK EffectTumblingTumblingDirection = "back"
	EffectTumblingTumblingDirection_LEFT EffectTumblingTumblingDirection = "left"
	EffectTumblingTumblingDirection_RIGHT EffectTumblingTumblingDirection = "right"
	EffectTumblingTumblingDirection_FRONT_RIGHT EffectTumblingTumblingDirection = "front-right"
	EffectTumblingTumblingDirection_FRONT_LEFT EffectTumblingTumblingDirection = "front-left"
	EffectTumblingTumblingDirection_BACK_RIGHT EffectTumblingTumblingDirection = "back-right"
	EffectTumblingTumblingDirection_BACK_LEFT EffectTumblingTumblingDirection = "back-left"
)

func (t *EffectTumblingTumblingDirection) UnmarshalText(text []byte) error {
	*t = EffectTumblingTumblingDirection(string(text))
	return nil
}


// EffectDetection 子结构
type EffectDetection struct {
}

// EffectPutInSword 子结构
type EffectPutInSword struct {
	SpeedPercent  int16 `bns:"speed-percent;min:-32768;max:32767;default:0" json:"speed-percent" xml:"speed-percent,attr"`
}

// EffectBindPhantom 子结构
type EffectBindPhantom struct {
}

// EffectBleeding 子结构
type EffectBleeding struct {
	HpDiff                int64 `bns:"hp-diff;min:-500000000000;max:9223372036854775807;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	BleedingMaxHpPercent  int32 `bns:"bleeding-max-hp-percent;min:-2147483647;max:100000;default:0" json:"bleeding-max-hp-percent" xml:"bleeding-max-hp-percent,attr"`
}

// EffectBuffMaxHp 子结构
type EffectBuffMaxHp struct {
	MaxHpDiff         int32 `bns:"max-hp-diff;default:0" json:"max-hp-diff" xml:"max-hp-diff,attr"`
	BuffMaxHpPercent  int16 `bns:"buff-max-hp-percent;max:1000;default:0" json:"buff-max-hp-percent" xml:"buff-max-hp-percent,attr"`
}

// EffectBuffMaxSp 子结构
type EffectBuffMaxSp struct {
}

// EffectAdditionalHp 子结构
type EffectAdditionalHp struct {
	HpDiff                        int32 `bns:"hp-diff;min:-2147483647;max:1000000;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	AdditionalMaxHpPercent        int16 `bns:"additional-max-hp-percent;min:-32768;max:32767;default:0" json:"additional-max-hp-percent" xml:"additional-max-hp-percent,attr"`
	AbsorbLastDamage              bool `bns:"absorb-last-damage;max:0;default:n" json:"absorb-last-damage" xml:"absorb-last-damage,attr"`
	RefTargetMaxHp                bool `bns:"ref-target-max-hp;max:0;default:y" json:"ref-target-max-hp" xml:"ref-target-max-hp,attr"`
	UseAdditionalMaxHpPercentMax  bool `bns:"use-additional-max-hp-percent-max;max:0;default:n" json:"use-additional-max-hp-percent-max" xml:"use-additional-max-hp-percent-max,attr"`
	AdditionalMaxHpPercentMax     int32 `bns:"additional-max-hp-percent-max;max:100;default:0" json:"additional-max-hp-percent-max" xml:"additional-max-hp-percent-max,attr"`
}

// EffectAdditionalHp2 子结构
type EffectAdditionalHp2 struct {
	HpDiff                        int32 `bns:"hp-diff;min:-2147483647;max:1000000;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	AdditionalMaxHpPercent        int16 `bns:"additional-max-hp-percent;min:-32768;max:32767;default:0" json:"additional-max-hp-percent" xml:"additional-max-hp-percent,attr"`
	AbsorbLastDamage              bool `bns:"absorb-last-damage;max:0;default:n" json:"absorb-last-damage" xml:"absorb-last-damage,attr"`
	RefTargetMaxHp                bool `bns:"ref-target-max-hp;max:0;default:y" json:"ref-target-max-hp" xml:"ref-target-max-hp,attr"`
	UseAdditionalMaxHpPercentMax  bool `bns:"use-additional-max-hp-percent-max;max:0;default:n" json:"use-additional-max-hp-percent-max" xml:"use-additional-max-hp-percent-max,attr"`
	AdditionalMaxHpPercentMax     int32 `bns:"additional-max-hp-percent-max;max:100;default:0" json:"additional-max-hp-percent-max" xml:"additional-max-hp-percent-max,attr"`
}

// EffectAdditionalHp3 子结构
type EffectAdditionalHp3 struct {
	HpDiff                        int32 `bns:"hp-diff;min:-2147483647;max:1000000;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	AdditionalMaxHpPercent        int16 `bns:"additional-max-hp-percent;min:-32768;max:32767;default:0" json:"additional-max-hp-percent" xml:"additional-max-hp-percent,attr"`
	AbsorbLastDamage              bool `bns:"absorb-last-damage;max:0;default:n" json:"absorb-last-damage" xml:"absorb-last-damage,attr"`
	RefTargetMaxHp                bool `bns:"ref-target-max-hp;max:0;default:y" json:"ref-target-max-hp" xml:"ref-target-max-hp,attr"`
	UseAdditionalMaxHpPercentMax  bool `bns:"use-additional-max-hp-percent-max;max:0;default:n" json:"use-additional-max-hp-percent-max" xml:"use-additional-max-hp-percent-max,attr"`
	AdditionalMaxHpPercentMax     int32 `bns:"additional-max-hp-percent-max;max:100;default:0" json:"additional-max-hp-percent-max" xml:"additional-max-hp-percent-max,attr"`
}

// EffectStun 子结构
type EffectStun struct {
}

// EffectImmuneDebuff 子结构
type EffectImmuneDebuff struct {
}

// EffectInvincible 子结构
type EffectInvincible struct {
}

// EffectSilent 子结构
type EffectSilent struct {
}

// EffectSealMilitaryArts 子结构
type EffectSealMilitaryArts struct {
}

// EffectProvocation 子结构
type EffectProvocation struct {
}

// EffectIncreaseDefencePower 子结构
type EffectIncreaseDefencePower struct {
}

// EffectIntervalHpHeal 子结构
type EffectIntervalHpHeal struct {
	HpDiff     int32 `bns:"hp-diff;min:-2147483647;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent  int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
}

// EffectIntervalHpHeal2 子结构
type EffectIntervalHpHeal2 struct {
	HpDiff     int32 `bns:"hp-diff;min:-2147483647;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent  int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
}

// EffectIntervalHpHeal3 子结构
type EffectIntervalHpHeal3 struct {
	HpDiff     int32 `bns:"hp-diff;min:-2147483647;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent  int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
}

// EffectItemIntervalHpHeal 子结构
type EffectItemIntervalHpHeal struct {
	HpDiff     int32 `bns:"hp-diff;min:-2147483647;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent  int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
}

// EffectItemIntervalHpHeal2 子结构
type EffectItemIntervalHpHeal2 struct {
	HpDiff     int32 `bns:"hp-diff;min:-2147483647;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent  int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
}

// EffectItemIntervalHpHeal3 子结构
type EffectItemIntervalHpHeal3 struct {
	HpDiff     int32 `bns:"hp-diff;min:-2147483647;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent  int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
}

// EffectIntervalHpDamage 子结构
type EffectIntervalHpDamage struct {
	HpDiff     int64 `bns:"hp-diff;min:-500000000000;max:9223372036854775807;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent  int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
}

// EffectIntervalHpDamage2 子结构
type EffectIntervalHpDamage2 struct {
	HpDiff     int64 `bns:"hp-diff;min:-500000000000;max:9223372036854775807;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent  int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
}

// EffectIntervalHpDamage3 子结构
type EffectIntervalHpDamage3 struct {
	HpDiff     int64 `bns:"hp-diff;min:-500000000000;max:9223372036854775807;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent  int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
}

// EffectIntervalSpHeal 子结构
type EffectIntervalSpHeal struct {
}

// EffectIntervalSpHeal2 子结构
type EffectIntervalSpHeal2 struct {
}

// EffectIntervalSpHeal3 子结构
type EffectIntervalSpHeal3 struct {
}

// EffectIntervalSpHeal4 子结构
type EffectIntervalSpHeal4 struct {
}

// EffectIntervalSpHeal5 子结构
type EffectIntervalSpHeal5 struct {
}

// EffectIntervalSpHeal6 子结构
type EffectIntervalSpHeal6 struct {
}

// EffectIntervalSpHeal7 子结构
type EffectIntervalSpHeal7 struct {
}

// EffectItemIntervalSpHeal1 子结构
type EffectItemIntervalSpHeal1 struct {
}

// EffectItemIntervalSpHeal2 子结构
type EffectItemIntervalSpHeal2 struct {
}

// EffectItemIntervalSpHeal3 子结构
type EffectItemIntervalSpHeal3 struct {
}

// EffectItemIntervalSpHeal4 子结构
type EffectItemIntervalSpHeal4 struct {
}

// EffectIntervalSpDamage 子结构
type EffectIntervalSpDamage struct {
}

// EffectIntervalGuardGaugeHeal 子结构
type EffectIntervalGuardGaugeHeal struct {
	GuardGaugeDiff     int32 `bns:"guard-gauge-diff;min:-2147483647;default:0" json:"guard-gauge-diff" xml:"guard-gauge-diff,attr"`
	GuardGaugePercent  int16 `bns:"guard-gauge-percent;min:-32768;max:32767;default:0" json:"guard-gauge-percent" xml:"guard-gauge-percent,attr"`
}

// EffectStagger 子结构
type EffectStagger struct {
	SpeedPercent  int16 `bns:"speed-percent;min:-32768;max:32767;default:0" json:"speed-percent" xml:"speed-percent,attr"`
}

// EffectFlash 子结构
type EffectFlash struct {
}

// EffectInternalInjury 子结构
type EffectInternalInjury struct {
	AbilityPercent  int16 `bns:"ability-percent;min:-32768;max:32767;default:0" json:"ability-percent" xml:"ability-percent,attr"`
}

// EffectMidair1 子结构
type EffectMidair1 struct {
}

// EffectMidair2 子结构
type EffectMidair2 struct {
}

// EffectMidair3 子结构
type EffectMidair3 struct {
}

// EffectDown 子结构
type EffectDown struct {
}

// EffectSwoon 子结构
type EffectSwoon struct {
	HealHpDiff     int32 `bns:"heal-hp-diff;min:-2147483647;default:0" json:"heal-hp-diff" xml:"heal-hp-diff,attr"`
	HealHpPercent  int16 `bns:"heal-hp-percent;min:-32768;max:32767;default:0" json:"heal-hp-percent" xml:"heal-hp-percent,attr"`
}

// EffectKneel 子结构
type EffectKneel struct {
}

// EffectKnobAttack 子结构
type EffectKnobAttack struct {
}

// EffectBuffParry 子结构
type EffectBuffParry struct {
}

// EffectBuffBounce 子结构
type EffectBuffBounce struct {
}

// EffectOpeningEyes 子结构
type EffectOpeningEyes struct {
}

// EffectImmediatelyExec 子结构
type EffectImmediatelyExec struct {
}

// EffectIncreaseForceDamage 子结构
type EffectIncreaseForceDamage struct {
}

// EffectIncreaseHeal 子结构
type EffectIncreaseHeal struct {
	AdditionalHealPercent  int16 `bns:"additional-heal-percent;min:-32768;max:32767;default:0" json:"additional-heal-percent" xml:"additional-heal-percent,attr"`
	AdditionalHealDiff     int16 `bns:"additional-heal-diff;min:-32768;max:32767;default:0" json:"additional-heal-diff" xml:"additional-heal-diff,attr"`
}

// EffectForceAmplification 子结构
type EffectForceAmplification struct {
	AbilityPercent  int16 `bns:"ability-percent;min:-32768;max:32767;default:0" json:"ability-percent" xml:"ability-percent,attr"`
}

// EffectConcentration 子结构
type EffectConcentration struct {
}

// EffectSpecialDeification 子结构
type EffectSpecialDeification struct {
}

// EffectMarking 子结构
type EffectMarking struct {
	SpeedPercent  int16 `bns:"speed-percent;min:-32768;max:32767;default:0" json:"speed-percent" xml:"speed-percent,attr"`
}

// EffectVitalAttacked 子结构
type EffectVitalAttacked struct {
	AbilityPercent  int16 `bns:"ability-percent;min:-32768;max:32767;default:0" json:"ability-percent" xml:"ability-percent,attr"`
}

// EffectInfinityShot 子结构
type EffectInfinityShot struct {
}

// EffectExternalInjury 子结构
type EffectExternalInjury struct {
}

// EffectExternalInjuryDamage 子结构
type EffectExternalInjuryDamage struct {
}

// EffectEmbers 子结构
type EffectEmbers struct {
	AdditionalPowerPercent  int16 `bns:"additional-power-percent;min:-32768;max:32767;default:0" json:"additional-power-percent" xml:"additional-power-percent,attr"`
}

// EffectEmbersExplosion 子结构
type EffectEmbersExplosion struct {
}

// EffectForceSeed 子结构
type EffectForceSeed struct {
}

// EffectFrostbite 子结构
type EffectFrostbite struct {
}

// EffectFrostbiteDrain 子结构
type EffectFrostbiteDrain struct {
}

// EffectMagneticSeal 子结构
type EffectMagneticSeal struct {
}

// EffectFastFreezing 子结构
type EffectFastFreezing struct {
}

// EffectRupture 子结构
type EffectRupture struct {
}

// EffectImpregnability 子结构
type EffectImpregnability struct {
}

// EffectPrickblood 子结构
type EffectPrickblood struct {
}

// EffectDefence 子结构
type EffectDefence struct {
}

// EffectWildfire1 子结构
type EffectWildfire1 struct {
}

// EffectWildfire2 子结构
type EffectWildfire2 struct {
}

// EffectWildfire3 子结构
type EffectWildfire3 struct {
}

// EffectWildfire1Explosion 子结构
type EffectWildfire1Explosion struct {
}

// EffectWildfire2Explosion 子结构
type EffectWildfire2Explosion struct {
}

// EffectWildfire3Explosion 子结构
type EffectWildfire3Explosion struct {
}

// EffectHide 子结构
type EffectHide struct {
}

// EffectBurrow 子结构
type EffectBurrow struct {
}

// EffectBurrowScan 子结构
type EffectBurrowScan struct {
}

// EffectSmokescreen 子结构
type EffectSmokescreen struct {
}

// EffectDetectHiding 子结构
type EffectDetectHiding struct {
}

// EffectPoisonFog 子结构
type EffectPoisonFog struct {
	HpDiff     int32 `bns:"hp-diff;min:-2147483647;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent  int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
}

// EffectStruggle 子结构
type EffectStruggle struct {
}

// EffectModifyAbility1 子结构
type EffectModifyAbility1 struct {
}

// EffectModifyAbility2 子结构
type EffectModifyAbility2 struct {
}

// EffectModifyAbility3 子结构
type EffectModifyAbility3 struct {
}

// EffectModifyAbility4 子结构
type EffectModifyAbility4 struct {
}

// EffectModifyAbility5 子结构
type EffectModifyAbility5 struct {
}

// EffectModifyAbility6 子结构
type EffectModifyAbility6 struct {
}

// EffectModifyAbility7 子结构
type EffectModifyAbility7 struct {
}

// EffectModifyAbility8 子结构
type EffectModifyAbility8 struct {
}

// EffectModifyAbility9 子结构
type EffectModifyAbility9 struct {
}

// EffectModifyAbility10 子结构
type EffectModifyAbility10 struct {
}

// EffectModifyAbility11 子结构
type EffectModifyAbility11 struct {
}

// EffectModifyAbility12 子结构
type EffectModifyAbility12 struct {
}

// EffectModifyAbility13 子结构
type EffectModifyAbility13 struct {
}

// EffectModifyAbility14 子结构
type EffectModifyAbility14 struct {
}

// EffectModifyAbility15 子结构
type EffectModifyAbility15 struct {
}

// EffectModifyAbility16 子结构
type EffectModifyAbility16 struct {
}

// EffectModifyAbility17 子结构
type EffectModifyAbility17 struct {
}

// EffectModifyAbility18 子结构
type EffectModifyAbility18 struct {
}

// EffectModifyAbility19 子结构
type EffectModifyAbility19 struct {
}

// EffectModifyAbility20 子结构
type EffectModifyAbility20 struct {
}

// EffectModifyAbility21 子结构
type EffectModifyAbility21 struct {
}

// EffectModifyAbility22 子结构
type EffectModifyAbility22 struct {
}

// EffectModifyAbility23 子结构
type EffectModifyAbility23 struct {
}

// EffectModifyAbility24 子结构
type EffectModifyAbility24 struct {
}

// EffectModifyAbility25 子结构
type EffectModifyAbility25 struct {
}

// EffectModifyAbility26 子结构
type EffectModifyAbility26 struct {
}

// EffectModifyAbility27 子结构
type EffectModifyAbility27 struct {
}

// EffectModifyAbility28 子结构
type EffectModifyAbility28 struct {
}

// EffectModifyAbility29 子结构
type EffectModifyAbility29 struct {
}

// EffectModifyAbility30 子结构
type EffectModifyAbility30 struct {
}

// EffectModifyAbility31 子结构
type EffectModifyAbility31 struct {
}

// EffectModifyAbility32 子结构
type EffectModifyAbility32 struct {
}

// EffectModifyAbility33 子结构
type EffectModifyAbility33 struct {
}

// EffectModifyAbility34 子结构
type EffectModifyAbility34 struct {
}

// EffectModifyAbility35 子结构
type EffectModifyAbility35 struct {
}

// EffectModifyAbility36 子结构
type EffectModifyAbility36 struct {
}

// EffectModifyAbility37 子结构
type EffectModifyAbility37 struct {
}

// EffectModifyAbility38 子结构
type EffectModifyAbility38 struct {
}

// EffectModifyAbility39 子结构
type EffectModifyAbility39 struct {
}

// EffectModifyAbility40 子结构
type EffectModifyAbility40 struct {
}

// EffectModifyAbility41 子结构
type EffectModifyAbility41 struct {
}

// EffectModifyAbility42 子结构
type EffectModifyAbility42 struct {
}

// EffectModifyAbility43 子结构
type EffectModifyAbility43 struct {
}

// EffectModifyAbility44 子结构
type EffectModifyAbility44 struct {
}

// EffectModifyAbility45 子结构
type EffectModifyAbility45 struct {
}

// EffectModifyAbility46 子结构
type EffectModifyAbility46 struct {
}

// EffectModifyAbility47 子结构
type EffectModifyAbility47 struct {
}

// EffectModifyAbility48 子结构
type EffectModifyAbility48 struct {
}

// EffectModifyAbility49 子结构
type EffectModifyAbility49 struct {
}

// EffectModifyAbility50 子结构
type EffectModifyAbility50 struct {
}

// EffectModifyAbility51 子结构
type EffectModifyAbility51 struct {
}

// EffectModifyAbility52 子结构
type EffectModifyAbility52 struct {
}

// EffectModifyAbility53 子结构
type EffectModifyAbility53 struct {
}

// EffectModifyAbility54 子结构
type EffectModifyAbility54 struct {
}

// EffectModifyAbility55 子结构
type EffectModifyAbility55 struct {
}

// EffectModifyAbility56 子结构
type EffectModifyAbility56 struct {
}

// EffectModifyAbility57 子结构
type EffectModifyAbility57 struct {
}

// EffectModifyAbility58 子结构
type EffectModifyAbility58 struct {
}

// EffectModifyAbility59 子结构
type EffectModifyAbility59 struct {
}

// EffectModifyAbility60 子结构
type EffectModifyAbility60 struct {
}

// EffectModifyAbility61 子结构
type EffectModifyAbility61 struct {
}

// EffectModifyAbility62 子结构
type EffectModifyAbility62 struct {
}

// EffectModifyAbility63 子结构
type EffectModifyAbility63 struct {
}

// EffectModifyAbility64 子结构
type EffectModifyAbility64 struct {
}

// EffectModifyAbility65 子结构
type EffectModifyAbility65 struct {
}

// EffectModifyAbility66 子结构
type EffectModifyAbility66 struct {
}

// EffectModifyAbility67 子结构
type EffectModifyAbility67 struct {
}

// EffectModifyAbility68 子结构
type EffectModifyAbility68 struct {
}

// EffectModifyAbility69 子结构
type EffectModifyAbility69 struct {
}

// EffectModifyAbility70 子结构
type EffectModifyAbility70 struct {
}

// EffectModifyAbility71 子结构
type EffectModifyAbility71 struct {
}

// EffectModifyAbility72 子结构
type EffectModifyAbility72 struct {
}

// EffectModifyAbility73 子结构
type EffectModifyAbility73 struct {
}

// EffectModifyAbility74 子结构
type EffectModifyAbility74 struct {
}

// EffectModifyAbility75 子结构
type EffectModifyAbility75 struct {
}

// EffectModifyAbility76 子结构
type EffectModifyAbility76 struct {
}

// EffectModifyAbility77 子结构
type EffectModifyAbility77 struct {
}

// EffectModifyAbility78 子结构
type EffectModifyAbility78 struct {
}

// EffectModifyAbility79 子结构
type EffectModifyAbility79 struct {
}

// EffectModifyAbility80 子结构
type EffectModifyAbility80 struct {
}

// EffectModifyAbility81 子结构
type EffectModifyAbility81 struct {
}

// EffectModifyAbility82 子结构
type EffectModifyAbility82 struct {
}

// EffectModifyAbility83 子结构
type EffectModifyAbility83 struct {
}

// EffectModifyAbility84 子结构
type EffectModifyAbility84 struct {
}

// EffectModifyAbility85 子结构
type EffectModifyAbility85 struct {
}

// EffectModifyAbility86 子结构
type EffectModifyAbility86 struct {
}

// EffectModifyAbility87 子结构
type EffectModifyAbility87 struct {
}

// EffectModifyAbility88 子结构
type EffectModifyAbility88 struct {
}

// EffectModifyAbility89 子结构
type EffectModifyAbility89 struct {
}

// EffectModifyAbility90 子结构
type EffectModifyAbility90 struct {
}

// EffectModifyAbility91 子结构
type EffectModifyAbility91 struct {
}

// EffectModifyAbility92 子结构
type EffectModifyAbility92 struct {
}

// EffectModifyAbility93 子结构
type EffectModifyAbility93 struct {
}

// EffectModifyAbility94 子结构
type EffectModifyAbility94 struct {
}

// EffectModifyAbility95 子结构
type EffectModifyAbility95 struct {
}

// EffectModifyAbility96 子结构
type EffectModifyAbility96 struct {
}

// EffectModifyAbility97 子结构
type EffectModifyAbility97 struct {
}

// EffectModifyAbility98 子结构
type EffectModifyAbility98 struct {
}

// EffectModifyAbility99 子结构
type EffectModifyAbility99 struct {
}

// EffectModifyAbility100 子结构
type EffectModifyAbility100 struct {
}

// EffectModifyAbility101 子结构
type EffectModifyAbility101 struct {
}

// EffectModifyAbility102 子结构
type EffectModifyAbility102 struct {
}

// EffectModifyAbility103 子结构
type EffectModifyAbility103 struct {
}

// EffectModifyAbility104 子结构
type EffectModifyAbility104 struct {
}

// EffectModifyAbility105 子结构
type EffectModifyAbility105 struct {
}

// EffectModifyAbility106 子结构
type EffectModifyAbility106 struct {
}

// EffectModifyAbility107 子结构
type EffectModifyAbility107 struct {
}

// EffectModifyAbility108 子结构
type EffectModifyAbility108 struct {
}

// EffectModifyAbility109 子结构
type EffectModifyAbility109 struct {
}

// EffectModifyAbility110 子结构
type EffectModifyAbility110 struct {
}

// EffectModifyAbility111 子结构
type EffectModifyAbility111 struct {
}

// EffectModifyAbility112 子结构
type EffectModifyAbility112 struct {
}

// EffectModifyAbility113 子结构
type EffectModifyAbility113 struct {
}

// EffectModifyAbility114 子结构
type EffectModifyAbility114 struct {
}

// EffectModifyAbility115 子结构
type EffectModifyAbility115 struct {
}

// EffectModifyAbility116 子结构
type EffectModifyAbility116 struct {
}

// EffectModifyAbility117 子结构
type EffectModifyAbility117 struct {
}

// EffectModifyAbility118 子结构
type EffectModifyAbility118 struct {
}

// EffectModifyAbility119 子结构
type EffectModifyAbility119 struct {
}

// EffectModifyAbility120 子结构
type EffectModifyAbility120 struct {
}

// EffectModifyAbility121 子结构
type EffectModifyAbility121 struct {
}

// EffectModifyAbility122 子结构
type EffectModifyAbility122 struct {
}

// EffectModifyAbility123 子结构
type EffectModifyAbility123 struct {
}

// EffectModifyAbility124 子结构
type EffectModifyAbility124 struct {
}

// EffectModifyAbility125 子结构
type EffectModifyAbility125 struct {
}

// EffectModifyAbility126 子结构
type EffectModifyAbility126 struct {
}

// EffectModifyAbility127 子结构
type EffectModifyAbility127 struct {
}

// EffectModifyAbility128 子结构
type EffectModifyAbility128 struct {
}

// EffectModifyAbility129 子结构
type EffectModifyAbility129 struct {
}

// EffectModifyAbility130 子结构
type EffectModifyAbility130 struct {
}

// EffectModifyAbility131 子结构
type EffectModifyAbility131 struct {
}

// EffectModifyAbility132 子结构
type EffectModifyAbility132 struct {
}

// EffectModifyAbility133 子结构
type EffectModifyAbility133 struct {
}

// EffectModifyAbility134 子结构
type EffectModifyAbility134 struct {
}

// EffectModifyAbility135 子结构
type EffectModifyAbility135 struct {
}

// EffectModifyAbility136 子结构
type EffectModifyAbility136 struct {
}

// EffectModifyAbility137 子结构
type EffectModifyAbility137 struct {
}

// EffectModifyAbility138 子结构
type EffectModifyAbility138 struct {
}

// EffectModifyAbility139 子结构
type EffectModifyAbility139 struct {
}

// EffectModifyAbility140 子结构
type EffectModifyAbility140 struct {
}

// EffectModifyAbility141 子结构
type EffectModifyAbility141 struct {
}

// EffectModifyAbility142 子结构
type EffectModifyAbility142 struct {
}

// EffectModifyAbility143 子结构
type EffectModifyAbility143 struct {
}

// EffectModifyAbility144 子结构
type EffectModifyAbility144 struct {
}

// EffectModifyAbility145 子结构
type EffectModifyAbility145 struct {
}

// EffectModifyAbility146 子结构
type EffectModifyAbility146 struct {
}

// EffectModifyAbility147 子结构
type EffectModifyAbility147 struct {
}

// EffectModifyAbility148 子结构
type EffectModifyAbility148 struct {
}

// EffectModifyAbility149 子结构
type EffectModifyAbility149 struct {
}

// EffectModifyAbility150 子结构
type EffectModifyAbility150 struct {
}

// EffectModifyAbility151 子结构
type EffectModifyAbility151 struct {
}

// EffectModifyAbility152 子结构
type EffectModifyAbility152 struct {
}

// EffectModifyAbility153 子结构
type EffectModifyAbility153 struct {
}

// EffectModifyAbility154 子结构
type EffectModifyAbility154 struct {
}

// EffectModifyAbility155 子结构
type EffectModifyAbility155 struct {
}

// EffectModifyAbility156 子结构
type EffectModifyAbility156 struct {
}

// EffectModifyAbility157 子结构
type EffectModifyAbility157 struct {
}

// EffectModifyAbility158 子结构
type EffectModifyAbility158 struct {
}

// EffectModifyAbility159 子结构
type EffectModifyAbility159 struct {
}

// EffectModifyAbility160 子结构
type EffectModifyAbility160 struct {
}

// EffectModifyAbility161 子结构
type EffectModifyAbility161 struct {
}

// EffectModifyAbility162 子结构
type EffectModifyAbility162 struct {
}

// EffectModifyAbility163 子结构
type EffectModifyAbility163 struct {
}

// EffectModifyAbility164 子结构
type EffectModifyAbility164 struct {
}

// EffectModifyAbility165 子结构
type EffectModifyAbility165 struct {
}

// EffectModifyAbility166 子结构
type EffectModifyAbility166 struct {
}

// EffectModifyAbility167 子结构
type EffectModifyAbility167 struct {
}

// EffectModifyAbility168 子结构
type EffectModifyAbility168 struct {
}

// EffectModifyAbility169 子结构
type EffectModifyAbility169 struct {
}

// EffectModifyAbility170 子结构
type EffectModifyAbility170 struct {
}

// EffectModifyAbility171 子结构
type EffectModifyAbility171 struct {
}

// EffectModifyAbility172 子结构
type EffectModifyAbility172 struct {
}

// EffectModifyAbility173 子结构
type EffectModifyAbility173 struct {
}

// EffectModifyAbility174 子结构
type EffectModifyAbility174 struct {
}

// EffectModifyAbility175 子结构
type EffectModifyAbility175 struct {
}

// EffectModifyAbility176 子结构
type EffectModifyAbility176 struct {
}

// EffectModifyAbility177 子结构
type EffectModifyAbility177 struct {
}

// EffectModifyAbility178 子结构
type EffectModifyAbility178 struct {
}

// EffectModifyAbility179 子结构
type EffectModifyAbility179 struct {
}

// EffectModifyAbility180 子结构
type EffectModifyAbility180 struct {
}

// EffectModifyAbility181 子结构
type EffectModifyAbility181 struct {
}

// EffectModifyAbility182 子结构
type EffectModifyAbility182 struct {
}

// EffectModifyAbility183 子结构
type EffectModifyAbility183 struct {
}

// EffectModifyAbility184 子结构
type EffectModifyAbility184 struct {
}

// EffectModifyAbility185 子结构
type EffectModifyAbility185 struct {
}

// EffectModifyAbility186 子结构
type EffectModifyAbility186 struct {
}

// EffectModifyAbility187 子结构
type EffectModifyAbility187 struct {
}

// EffectModifyAbility188 子结构
type EffectModifyAbility188 struct {
}

// EffectModifyAbility189 子结构
type EffectModifyAbility189 struct {
}

// EffectModifyAbility190 子结构
type EffectModifyAbility190 struct {
}

// EffectModifyAbility191 子结构
type EffectModifyAbility191 struct {
}

// EffectModifyAbility192 子结构
type EffectModifyAbility192 struct {
}

// EffectModifyAbility193 子结构
type EffectModifyAbility193 struct {
}

// EffectModifyAbility194 子结构
type EffectModifyAbility194 struct {
}

// EffectModifyAbility195 子结构
type EffectModifyAbility195 struct {
}

// EffectModifyAbility196 子结构
type EffectModifyAbility196 struct {
}

// EffectModifyAbility197 子结构
type EffectModifyAbility197 struct {
}

// EffectModifyAbility198 子结构
type EffectModifyAbility198 struct {
}

// EffectModifyAbility199 子结构
type EffectModifyAbility199 struct {
}

// EffectModifyAbility200 子结构
type EffectModifyAbility200 struct {
}

// EffectModifyAbility201 子结构
type EffectModifyAbility201 struct {
}

// EffectModifyAbility202 子结构
type EffectModifyAbility202 struct {
}

// EffectModifyAbility203 子结构
type EffectModifyAbility203 struct {
}

// EffectModifyAbility204 子结构
type EffectModifyAbility204 struct {
}

// EffectModifyAbility205 子结构
type EffectModifyAbility205 struct {
}

// EffectModifyAbility206 子结构
type EffectModifyAbility206 struct {
}

// EffectModifyAbility207 子结构
type EffectModifyAbility207 struct {
}

// EffectModifyAbility208 子结构
type EffectModifyAbility208 struct {
}

// EffectModifyAbility209 子结构
type EffectModifyAbility209 struct {
}

// EffectModifyAbility210 子结构
type EffectModifyAbility210 struct {
}

// EffectModifyAbility211 子结构
type EffectModifyAbility211 struct {
}

// EffectModifyAbility212 子结构
type EffectModifyAbility212 struct {
}

// EffectModifyAbility213 子结构
type EffectModifyAbility213 struct {
}

// EffectModifyAbility214 子结构
type EffectModifyAbility214 struct {
}

// EffectModifyAbility215 子结构
type EffectModifyAbility215 struct {
}

// EffectModifyAbility216 子结构
type EffectModifyAbility216 struct {
}

// EffectModifyAbility217 子结构
type EffectModifyAbility217 struct {
}

// EffectModifyAbility218 子结构
type EffectModifyAbility218 struct {
}

// EffectModifyAbility219 子结构
type EffectModifyAbility219 struct {
}

// EffectModifyAbility220 子结构
type EffectModifyAbility220 struct {
}

// EffectModifyAbility221 子结构
type EffectModifyAbility221 struct {
}

// EffectModifyAbility222 子结构
type EffectModifyAbility222 struct {
}

// EffectModifyAbility223 子结构
type EffectModifyAbility223 struct {
}

// EffectModifyAbility224 子结构
type EffectModifyAbility224 struct {
}

// EffectModifyAbility225 子结构
type EffectModifyAbility225 struct {
}

// EffectModifyAbility226 子结构
type EffectModifyAbility226 struct {
}

// EffectModifyAbility227 子结构
type EffectModifyAbility227 struct {
}

// EffectModifyAbility228 子结构
type EffectModifyAbility228 struct {
}

// EffectModifyAbility229 子结构
type EffectModifyAbility229 struct {
}

// EffectModifyAbility230 子结构
type EffectModifyAbility230 struct {
}

// EffectModifyAbility231 子结构
type EffectModifyAbility231 struct {
}

// EffectModifyAbility232 子结构
type EffectModifyAbility232 struct {
}

// EffectModifyAbility233 子结构
type EffectModifyAbility233 struct {
}

// EffectModifyAbility234 子结构
type EffectModifyAbility234 struct {
}

// EffectModifyAbility235 子结构
type EffectModifyAbility235 struct {
}

// EffectModifyAbility236 子结构
type EffectModifyAbility236 struct {
}

// EffectModifyAbility237 子结构
type EffectModifyAbility237 struct {
}

// EffectModifyAbility238 子结构
type EffectModifyAbility238 struct {
}

// EffectModifyAbility239 子结构
type EffectModifyAbility239 struct {
}

// EffectModifyAbility240 子结构
type EffectModifyAbility240 struct {
}

// EffectModifyAbility241 子结构
type EffectModifyAbility241 struct {
}

// EffectModifyAbility242 子结构
type EffectModifyAbility242 struct {
}

// EffectModifyAbility243 子结构
type EffectModifyAbility243 struct {
}

// EffectModifyAbility244 子结构
type EffectModifyAbility244 struct {
}

// EffectModifyAbility245 子结构
type EffectModifyAbility245 struct {
}

// EffectModifyAbility246 子结构
type EffectModifyAbility246 struct {
}

// EffectModifyAbility247 子结构
type EffectModifyAbility247 struct {
}

// EffectModifyAbility248 子结构
type EffectModifyAbility248 struct {
}

// EffectModifyAbility249 子结构
type EffectModifyAbility249 struct {
}

// EffectModifyAbility250 子结构
type EffectModifyAbility250 struct {
}

// EffectModifyAbility251 子结构
type EffectModifyAbility251 struct {
}

// EffectModifyAbility252 子结构
type EffectModifyAbility252 struct {
}

// EffectModifyAbility253 子结构
type EffectModifyAbility253 struct {
}

// EffectModifyAbility254 子结构
type EffectModifyAbility254 struct {
}

// EffectModifyAbility255 子结构
type EffectModifyAbility255 struct {
}

// EffectModifyAbility256 子结构
type EffectModifyAbility256 struct {
}

// EffectModifyAbility257 子结构
type EffectModifyAbility257 struct {
}

// EffectModifyAbility258 子结构
type EffectModifyAbility258 struct {
}

// EffectModifyAbility259 子结构
type EffectModifyAbility259 struct {
}

// EffectModifyAbility260 子结构
type EffectModifyAbility260 struct {
}

// EffectModifyAbility261 子结构
type EffectModifyAbility261 struct {
}

// EffectModifyAbility262 子结构
type EffectModifyAbility262 struct {
}

// EffectModifyAbility263 子结构
type EffectModifyAbility263 struct {
}

// EffectModifyAbility264 子结构
type EffectModifyAbility264 struct {
}

// EffectModifyAbility265 子结构
type EffectModifyAbility265 struct {
}

// EffectModifyAbility266 子结构
type EffectModifyAbility266 struct {
}

// EffectModifyAbility267 子结构
type EffectModifyAbility267 struct {
}

// EffectModifyAbility268 子结构
type EffectModifyAbility268 struct {
}

// EffectModifyAbility269 子结构
type EffectModifyAbility269 struct {
}

// EffectModifyAbility270 子结构
type EffectModifyAbility270 struct {
}

// EffectModifyAbility271 子结构
type EffectModifyAbility271 struct {
}

// EffectModifyAbility272 子结构
type EffectModifyAbility272 struct {
}

// EffectModifyAbility273 子结构
type EffectModifyAbility273 struct {
}

// EffectModifyAbility274 子结构
type EffectModifyAbility274 struct {
}

// EffectModifyAbility275 子结构
type EffectModifyAbility275 struct {
}

// EffectModifyAbility276 子结构
type EffectModifyAbility276 struct {
}

// EffectModifyAbility277 子结构
type EffectModifyAbility277 struct {
}

// EffectModifyAbility278 子结构
type EffectModifyAbility278 struct {
}

// EffectModifyAbility279 子结构
type EffectModifyAbility279 struct {
}

// EffectModifyAbility280 子结构
type EffectModifyAbility280 struct {
}

// EffectModifyAbility281 子结构
type EffectModifyAbility281 struct {
}

// EffectModifyAbility282 子结构
type EffectModifyAbility282 struct {
}

// EffectModifyAbility283 子结构
type EffectModifyAbility283 struct {
}

// EffectModifyAbility284 子结构
type EffectModifyAbility284 struct {
}

// EffectModifyAbility285 子结构
type EffectModifyAbility285 struct {
}

// EffectModifyAbility286 子结构
type EffectModifyAbility286 struct {
}

// EffectModifyAbility287 子结构
type EffectModifyAbility287 struct {
}

// EffectModifyAbility288 子结构
type EffectModifyAbility288 struct {
}

// EffectModifyAbility289 子结构
type EffectModifyAbility289 struct {
}

// EffectModifyAbility290 子结构
type EffectModifyAbility290 struct {
}

// EffectModifyAbility291 子结构
type EffectModifyAbility291 struct {
}

// EffectModifyAbility292 子结构
type EffectModifyAbility292 struct {
}

// EffectModifyAbility293 子结构
type EffectModifyAbility293 struct {
}

// EffectModifyAbility294 子结构
type EffectModifyAbility294 struct {
}

// EffectModifyAbility295 子结构
type EffectModifyAbility295 struct {
}

// EffectModifyAbility296 子结构
type EffectModifyAbility296 struct {
}

// EffectModifyAbility297 子结构
type EffectModifyAbility297 struct {
}

// EffectModifyAbility298 子结构
type EffectModifyAbility298 struct {
}

// EffectModifyAbility299 子结构
type EffectModifyAbility299 struct {
}

// EffectModifyAbility300 子结构
type EffectModifyAbility300 struct {
}

// EffectModifyAbility301 子结构
type EffectModifyAbility301 struct {
}

// EffectModifyAbility302 子结构
type EffectModifyAbility302 struct {
}

// EffectModifyAbility303 子结构
type EffectModifyAbility303 struct {
}

// EffectModifyAbility304 子结构
type EffectModifyAbility304 struct {
}

// EffectModifyAbility305 子结构
type EffectModifyAbility305 struct {
}

// EffectModifyAbility306 子结构
type EffectModifyAbility306 struct {
}

// EffectModifyAbility307 子结构
type EffectModifyAbility307 struct {
}

// EffectModifyAbility308 子结构
type EffectModifyAbility308 struct {
}

// EffectModifyAbility309 子结构
type EffectModifyAbility309 struct {
}

// EffectModifyAbility310 子结构
type EffectModifyAbility310 struct {
}

// EffectModifyAbility311 子结构
type EffectModifyAbility311 struct {
}

// EffectModifyAbility312 子结构
type EffectModifyAbility312 struct {
}

// EffectModifyAbility313 子结构
type EffectModifyAbility313 struct {
}

// EffectModifyAbility314 子结构
type EffectModifyAbility314 struct {
}

// EffectModifyAbility315 子结构
type EffectModifyAbility315 struct {
}

// EffectModifyAbility316 子结构
type EffectModifyAbility316 struct {
}

// EffectModifyAbility317 子结构
type EffectModifyAbility317 struct {
}

// EffectModifyAbility318 子结构
type EffectModifyAbility318 struct {
}

// EffectModifyAbility319 子结构
type EffectModifyAbility319 struct {
}

// EffectModifyAbility320 子结构
type EffectModifyAbility320 struct {
}

// EffectModifyAbility321 子结构
type EffectModifyAbility321 struct {
}

// EffectModifyAbility322 子结构
type EffectModifyAbility322 struct {
}

// EffectModifyAbility323 子结构
type EffectModifyAbility323 struct {
}

// EffectModifyAbility324 子结构
type EffectModifyAbility324 struct {
}

// EffectModifyAbility325 子结构
type EffectModifyAbility325 struct {
}

// EffectModifyAbility326 子结构
type EffectModifyAbility326 struct {
}

// EffectModifyAbility327 子结构
type EffectModifyAbility327 struct {
}

// EffectModifyAbility328 子结构
type EffectModifyAbility328 struct {
}

// EffectModifyAbility329 子结构
type EffectModifyAbility329 struct {
}

// EffectModifyAbility330 子结构
type EffectModifyAbility330 struct {
}

// EffectModifyAbility331 子结构
type EffectModifyAbility331 struct {
}

// EffectModifyAbility332 子结构
type EffectModifyAbility332 struct {
}

// EffectModifyAbility333 子结构
type EffectModifyAbility333 struct {
}

// EffectModifyAbility334 子结构
type EffectModifyAbility334 struct {
}

// EffectModifyAbility335 子结构
type EffectModifyAbility335 struct {
}

// EffectModifyAbility336 子结构
type EffectModifyAbility336 struct {
}

// EffectModifyAbility337 子结构
type EffectModifyAbility337 struct {
}

// EffectModifyAbility338 子结构
type EffectModifyAbility338 struct {
}

// EffectModifyAbility339 子结构
type EffectModifyAbility339 struct {
}

// EffectModifyAbility340 子结构
type EffectModifyAbility340 struct {
}

// EffectModifyAbility341 子结构
type EffectModifyAbility341 struct {
}

// EffectModifyAbility342 子结构
type EffectModifyAbility342 struct {
}

// EffectModifyAbility343 子结构
type EffectModifyAbility343 struct {
}

// EffectModifyAbility344 子结构
type EffectModifyAbility344 struct {
}

// EffectModifyAbility345 子结构
type EffectModifyAbility345 struct {
}

// EffectModifyAbility346 子结构
type EffectModifyAbility346 struct {
}

// EffectModifyAbility347 子结构
type EffectModifyAbility347 struct {
}

// EffectModifyAbility348 子结构
type EffectModifyAbility348 struct {
}

// EffectModifyAbility349 子结构
type EffectModifyAbility349 struct {
}

// EffectModifyAbility350 子结构
type EffectModifyAbility350 struct {
}

// EffectModifyAbility351 子结构
type EffectModifyAbility351 struct {
}

// EffectModifyAbility352 子结构
type EffectModifyAbility352 struct {
}

// EffectModifyAbility353 子结构
type EffectModifyAbility353 struct {
}

// EffectModifyAbility354 子结构
type EffectModifyAbility354 struct {
}

// EffectModifyAbility355 子结构
type EffectModifyAbility355 struct {
}

// EffectModifyAbility356 子结构
type EffectModifyAbility356 struct {
}

// EffectModifyAbility357 子结构
type EffectModifyAbility357 struct {
}

// EffectModifyAbility358 子结构
type EffectModifyAbility358 struct {
}

// EffectModifyAbility359 子结构
type EffectModifyAbility359 struct {
}

// EffectModifyAbility360 子结构
type EffectModifyAbility360 struct {
}

// EffectModifyAbility361 子结构
type EffectModifyAbility361 struct {
}

// EffectModifyAbility362 子结构
type EffectModifyAbility362 struct {
}

// EffectModifyAbility363 子结构
type EffectModifyAbility363 struct {
}

// EffectModifyAbility364 子结构
type EffectModifyAbility364 struct {
}

// EffectModifyAbility365 子结构
type EffectModifyAbility365 struct {
}

// EffectModifyAbility366 子结构
type EffectModifyAbility366 struct {
}

// EffectModifyAbility367 子结构
type EffectModifyAbility367 struct {
}

// EffectModifyAbility368 子结构
type EffectModifyAbility368 struct {
}

// EffectModifyAbility369 子结构
type EffectModifyAbility369 struct {
}

// EffectModifyAbility370 子结构
type EffectModifyAbility370 struct {
}

// EffectModifyAbility371 子结构
type EffectModifyAbility371 struct {
}

// EffectModifyAbility372 子结构
type EffectModifyAbility372 struct {
}

// EffectModifyAbility373 子结构
type EffectModifyAbility373 struct {
}

// EffectModifyAbility374 子结构
type EffectModifyAbility374 struct {
}

// EffectModifyAbility375 子结构
type EffectModifyAbility375 struct {
}

// EffectModifyAbility376 子结构
type EffectModifyAbility376 struct {
}

// EffectModifyAbility377 子结构
type EffectModifyAbility377 struct {
}

// EffectModifyAbility378 子结构
type EffectModifyAbility378 struct {
}

// EffectModifyAbility379 子结构
type EffectModifyAbility379 struct {
}

// EffectModifyAbility380 子结构
type EffectModifyAbility380 struct {
}

// EffectModifyAbility381 子结构
type EffectModifyAbility381 struct {
}

// EffectModifyAbility382 子结构
type EffectModifyAbility382 struct {
}

// EffectModifyAbility383 子结构
type EffectModifyAbility383 struct {
}

// EffectModifyAbility384 子结构
type EffectModifyAbility384 struct {
}

// EffectModifyAbility385 子结构
type EffectModifyAbility385 struct {
}

// EffectModifyAbility386 子结构
type EffectModifyAbility386 struct {
}

// EffectModifyAbility387 子结构
type EffectModifyAbility387 struct {
}

// EffectModifyAbility388 子结构
type EffectModifyAbility388 struct {
}

// EffectModifyAbility389 子结构
type EffectModifyAbility389 struct {
}

// EffectModifyAbility390 子结构
type EffectModifyAbility390 struct {
}

// EffectModifyAbility391 子结构
type EffectModifyAbility391 struct {
}

// EffectModifyAbility392 子结构
type EffectModifyAbility392 struct {
}

// EffectModifyAbility393 子结构
type EffectModifyAbility393 struct {
}

// EffectModifyAbility394 子结构
type EffectModifyAbility394 struct {
}

// EffectModifyAbility395 子结构
type EffectModifyAbility395 struct {
}

// EffectModifyAbility396 子结构
type EffectModifyAbility396 struct {
}

// EffectModifyAbility397 子结构
type EffectModifyAbility397 struct {
}

// EffectModifyAbility398 子结构
type EffectModifyAbility398 struct {
}

// EffectModifyAbility399 子结构
type EffectModifyAbility399 struct {
}

// EffectModifyAbility400 子结构
type EffectModifyAbility400 struct {
}

// EffectModifyAbility401 子结构
type EffectModifyAbility401 struct {
}

// EffectModifyAbility402 子结构
type EffectModifyAbility402 struct {
}

// EffectModifyAbility403 子结构
type EffectModifyAbility403 struct {
}

// EffectModifyAbility404 子结构
type EffectModifyAbility404 struct {
}

// EffectModifyAbility405 子结构
type EffectModifyAbility405 struct {
}

// EffectModifyAbility406 子结构
type EffectModifyAbility406 struct {
}

// EffectModifyAbility407 子结构
type EffectModifyAbility407 struct {
}

// EffectModifyAbility408 子结构
type EffectModifyAbility408 struct {
}

// EffectModifyAbility409 子结构
type EffectModifyAbility409 struct {
}

// EffectModifyAbility410 子结构
type EffectModifyAbility410 struct {
}

// EffectModifyAbility411 子结构
type EffectModifyAbility411 struct {
}

// EffectModifyAbility412 子结构
type EffectModifyAbility412 struct {
}

// EffectModifyAbility413 子结构
type EffectModifyAbility413 struct {
}

// EffectModifyAbility414 子结构
type EffectModifyAbility414 struct {
}

// EffectModifyAbility415 子结构
type EffectModifyAbility415 struct {
}

// EffectModifyAbility416 子结构
type EffectModifyAbility416 struct {
}

// EffectModifyAbility417 子结构
type EffectModifyAbility417 struct {
}

// EffectModifyAbility418 子结构
type EffectModifyAbility418 struct {
}

// EffectModifyAbility419 子结构
type EffectModifyAbility419 struct {
}

// EffectModifyAbility420 子结构
type EffectModifyAbility420 struct {
}

// EffectModifyAbility421 子结构
type EffectModifyAbility421 struct {
}

// EffectModifyAbility422 子结构
type EffectModifyAbility422 struct {
}

// EffectModifyAbility423 子结构
type EffectModifyAbility423 struct {
}

// EffectModifyAbility424 子结构
type EffectModifyAbility424 struct {
}

// EffectModifyAbility425 子结构
type EffectModifyAbility425 struct {
}

// EffectModifyAbility426 子结构
type EffectModifyAbility426 struct {
}

// EffectModifyAbility427 子结构
type EffectModifyAbility427 struct {
}

// EffectModifyAbility428 子结构
type EffectModifyAbility428 struct {
}

// EffectModifyAbility429 子结构
type EffectModifyAbility429 struct {
}

// EffectModifyAbility430 子结构
type EffectModifyAbility430 struct {
}

// EffectModifyAbility431 子结构
type EffectModifyAbility431 struct {
}

// EffectModifyAbility432 子结构
type EffectModifyAbility432 struct {
}

// EffectModifyAbility433 子结构
type EffectModifyAbility433 struct {
}

// EffectModifyAbility434 子结构
type EffectModifyAbility434 struct {
}

// EffectModifyAbility435 子结构
type EffectModifyAbility435 struct {
}

// EffectModifyAbility436 子结构
type EffectModifyAbility436 struct {
}

// EffectModifyAbility437 子结构
type EffectModifyAbility437 struct {
}

// EffectModifyAbility438 子结构
type EffectModifyAbility438 struct {
}

// EffectModifyAbility439 子结构
type EffectModifyAbility439 struct {
}

// EffectModifyAbility440 子结构
type EffectModifyAbility440 struct {
}

// EffectModifyAbility441 子结构
type EffectModifyAbility441 struct {
}

// EffectModifyAbility442 子结构
type EffectModifyAbility442 struct {
}

// EffectModifyAbility443 子结构
type EffectModifyAbility443 struct {
}

// EffectModifyAbility444 子结构
type EffectModifyAbility444 struct {
}

// EffectModifyAbility445 子结构
type EffectModifyAbility445 struct {
}

// EffectModifyAbility446 子结构
type EffectModifyAbility446 struct {
}

// EffectModifyAbility447 子结构
type EffectModifyAbility447 struct {
}

// EffectModifyAbility448 子结构
type EffectModifyAbility448 struct {
}

// EffectModifyAbility449 子结构
type EffectModifyAbility449 struct {
}

// EffectModifyAbility450 子结构
type EffectModifyAbility450 struct {
}

// EffectModifyAbility451 子结构
type EffectModifyAbility451 struct {
}

// EffectModifyAbility452 子结构
type EffectModifyAbility452 struct {
}

// EffectModifyAbility453 子结构
type EffectModifyAbility453 struct {
}

// EffectModifyAbility454 子结构
type EffectModifyAbility454 struct {
}

// EffectModifyAbility455 子结构
type EffectModifyAbility455 struct {
}

// EffectModifyAbility456 子结构
type EffectModifyAbility456 struct {
}

// EffectModifyAbility457 子结构
type EffectModifyAbility457 struct {
}

// EffectModifyAbility458 子结构
type EffectModifyAbility458 struct {
}

// EffectModifyAbility459 子结构
type EffectModifyAbility459 struct {
}

// EffectModifyAbility460 子结构
type EffectModifyAbility460 struct {
}

// EffectModifyAbility461 子结构
type EffectModifyAbility461 struct {
}

// EffectModifyAbility462 子结构
type EffectModifyAbility462 struct {
}

// EffectModifyAbility463 子结构
type EffectModifyAbility463 struct {
}

// EffectModifyAbility464 子结构
type EffectModifyAbility464 struct {
}

// EffectModifyAbility465 子结构
type EffectModifyAbility465 struct {
}

// EffectModifyAbility466 子结构
type EffectModifyAbility466 struct {
}

// EffectModifyAbility467 子结构
type EffectModifyAbility467 struct {
}

// EffectModifyAbility468 子结构
type EffectModifyAbility468 struct {
}

// EffectModifyAbility469 子结构
type EffectModifyAbility469 struct {
}

// EffectModifyAbility470 子结构
type EffectModifyAbility470 struct {
}

// EffectModifyAbility471 子结构
type EffectModifyAbility471 struct {
}

// EffectModifyAbility472 子结构
type EffectModifyAbility472 struct {
}

// EffectModifyAbility473 子结构
type EffectModifyAbility473 struct {
}

// EffectModifyAbility474 子结构
type EffectModifyAbility474 struct {
}

// EffectModifyAbility475 子结构
type EffectModifyAbility475 struct {
}

// EffectModifyAbility476 子结构
type EffectModifyAbility476 struct {
}

// EffectModifyAbility477 子结构
type EffectModifyAbility477 struct {
}

// EffectModifyAbility478 子结构
type EffectModifyAbility478 struct {
}

// EffectModifyAbility479 子结构
type EffectModifyAbility479 struct {
}

// EffectModifyAbility480 子结构
type EffectModifyAbility480 struct {
}

// EffectModifyAbility481 子结构
type EffectModifyAbility481 struct {
}

// EffectModifyAbility482 子结构
type EffectModifyAbility482 struct {
}

// EffectModifyAbility483 子结构
type EffectModifyAbility483 struct {
}

// EffectModifyAbility484 子结构
type EffectModifyAbility484 struct {
}

// EffectModifyAbility485 子结构
type EffectModifyAbility485 struct {
}

// EffectModifyAbility486 子结构
type EffectModifyAbility486 struct {
}

// EffectModifyAbility487 子结构
type EffectModifyAbility487 struct {
}

// EffectModifyAbility488 子结构
type EffectModifyAbility488 struct {
}

// EffectModifyAbility489 子结构
type EffectModifyAbility489 struct {
}

// EffectModifyAbility490 子结构
type EffectModifyAbility490 struct {
}

// EffectModifyAbility491 子结构
type EffectModifyAbility491 struct {
}

// EffectModifyAbility492 子结构
type EffectModifyAbility492 struct {
}

// EffectModifyAbility493 子结构
type EffectModifyAbility493 struct {
}

// EffectModifyAbility494 子结构
type EffectModifyAbility494 struct {
}

// EffectModifyAbility495 子结构
type EffectModifyAbility495 struct {
}

// EffectModifyAbility496 子结构
type EffectModifyAbility496 struct {
}

// EffectModifyAbility497 子结构
type EffectModifyAbility497 struct {
}

// EffectModifyAbility498 子结构
type EffectModifyAbility498 struct {
}

// EffectModifyAbility499 子结构
type EffectModifyAbility499 struct {
}

// EffectModifyAbility500 子结构
type EffectModifyAbility500 struct {
}

// EffectModifyAbility501 子结构
type EffectModifyAbility501 struct {
}

// EffectModifyAbility502 子结构
type EffectModifyAbility502 struct {
}

// EffectModifyAbility503 子结构
type EffectModifyAbility503 struct {
}

// EffectModifyAbility504 子结构
type EffectModifyAbility504 struct {
}

// EffectModifyAbility505 子结构
type EffectModifyAbility505 struct {
}

// EffectModifyAbility506 子结构
type EffectModifyAbility506 struct {
}

// EffectModifyAbility507 子结构
type EffectModifyAbility507 struct {
}

// EffectModifyAbility508 子结构
type EffectModifyAbility508 struct {
}

// EffectModifyAbility509 子结构
type EffectModifyAbility509 struct {
}

// EffectModifyAbility510 子结构
type EffectModifyAbility510 struct {
}

// EffectModifyAbility511 子结构
type EffectModifyAbility511 struct {
}

// EffectModifyAbility512 子结构
type EffectModifyAbility512 struct {
}

// EffectModifyAbility513 子结构
type EffectModifyAbility513 struct {
}

// EffectModifyAbility514 子结构
type EffectModifyAbility514 struct {
}

// EffectModifyAbility515 子结构
type EffectModifyAbility515 struct {
}

// EffectModifyAbility516 子结构
type EffectModifyAbility516 struct {
}

// EffectModifyAbility517 子结构
type EffectModifyAbility517 struct {
}

// EffectModifyAbility518 子结构
type EffectModifyAbility518 struct {
}

// EffectModifyAbility519 子结构
type EffectModifyAbility519 struct {
}

// EffectModifyAbility520 子结构
type EffectModifyAbility520 struct {
}

// EffectModifyAbility521 子结构
type EffectModifyAbility521 struct {
}

// EffectModifyAbility522 子结构
type EffectModifyAbility522 struct {
}

// EffectModifyAbility523 子结构
type EffectModifyAbility523 struct {
}

// EffectModifyAbility524 子结构
type EffectModifyAbility524 struct {
}

// EffectModifyAbility525 子结构
type EffectModifyAbility525 struct {
}

// EffectModifyAbility526 子结构
type EffectModifyAbility526 struct {
}

// EffectModifyAbility527 子结构
type EffectModifyAbility527 struct {
}

// EffectModifyAbility528 子结构
type EffectModifyAbility528 struct {
}

// EffectModifyAbility529 子结构
type EffectModifyAbility529 struct {
}

// EffectModifyAbility530 子结构
type EffectModifyAbility530 struct {
}

// EffectModifyAbility531 子结构
type EffectModifyAbility531 struct {
}

// EffectModifyAbility532 子结构
type EffectModifyAbility532 struct {
}

// EffectModifyAbility533 子结构
type EffectModifyAbility533 struct {
}

// EffectModifyAbility534 子结构
type EffectModifyAbility534 struct {
}

// EffectModifyAbility535 子结构
type EffectModifyAbility535 struct {
}

// EffectModifyAbility536 子结构
type EffectModifyAbility536 struct {
}

// EffectModifyAbility537 子结构
type EffectModifyAbility537 struct {
}

// EffectModifyAbility538 子结构
type EffectModifyAbility538 struct {
}

// EffectModifyAbility539 子结构
type EffectModifyAbility539 struct {
}

// EffectModifyAbility540 子结构
type EffectModifyAbility540 struct {
}

// EffectModifyAbility541 子结构
type EffectModifyAbility541 struct {
}

// EffectModifyAbility542 子结构
type EffectModifyAbility542 struct {
}

// EffectModifyAbility543 子结构
type EffectModifyAbility543 struct {
}

// EffectModifyAbility544 子结构
type EffectModifyAbility544 struct {
}

// EffectModifyAbility545 子结构
type EffectModifyAbility545 struct {
}

// EffectModifyAbility546 子结构
type EffectModifyAbility546 struct {
}

// EffectModifyAbility547 子结构
type EffectModifyAbility547 struct {
}

// EffectModifyAbility548 子结构
type EffectModifyAbility548 struct {
}

// EffectModifyAbility549 子结构
type EffectModifyAbility549 struct {
}

// EffectModifyAbility550 子结构
type EffectModifyAbility550 struct {
}

// EffectModifyAbility551 子结构
type EffectModifyAbility551 struct {
}

// EffectModifyAbility552 子结构
type EffectModifyAbility552 struct {
}

// EffectModifyAbility553 子结构
type EffectModifyAbility553 struct {
}

// EffectModifyAbility554 子结构
type EffectModifyAbility554 struct {
}

// EffectModifyAbility555 子结构
type EffectModifyAbility555 struct {
}

// EffectModifyAbility556 子结构
type EffectModifyAbility556 struct {
}

// EffectModifyAbility557 子结构
type EffectModifyAbility557 struct {
}

// EffectModifyAbility558 子结构
type EffectModifyAbility558 struct {
}

// EffectModifyAbility559 子结构
type EffectModifyAbility559 struct {
}

// EffectModifyAbility560 子结构
type EffectModifyAbility560 struct {
}

// EffectModifyAbility561 子结构
type EffectModifyAbility561 struct {
}

// EffectModifyAbility562 子结构
type EffectModifyAbility562 struct {
}

// EffectModifyAbility563 子结构
type EffectModifyAbility563 struct {
}

// EffectModifyAbility564 子结构
type EffectModifyAbility564 struct {
}

// EffectModifyAbility565 子结构
type EffectModifyAbility565 struct {
}

// EffectModifyAbility566 子结构
type EffectModifyAbility566 struct {
}

// EffectModifyAbility567 子结构
type EffectModifyAbility567 struct {
}

// EffectModifyAbility568 子结构
type EffectModifyAbility568 struct {
}

// EffectModifyAbility569 子结构
type EffectModifyAbility569 struct {
}

// EffectModifyAbility570 子结构
type EffectModifyAbility570 struct {
}

// EffectModifyAbility571 子结构
type EffectModifyAbility571 struct {
}

// EffectModifyAbility572 子结构
type EffectModifyAbility572 struct {
}

// EffectModifyAbility573 子结构
type EffectModifyAbility573 struct {
}

// EffectModifyAbility574 子结构
type EffectModifyAbility574 struct {
}

// EffectModifyAbility575 子结构
type EffectModifyAbility575 struct {
}

// EffectModifyAbility576 子结构
type EffectModifyAbility576 struct {
}

// EffectModifyAbility577 子结构
type EffectModifyAbility577 struct {
}

// EffectModifyAbility578 子结构
type EffectModifyAbility578 struct {
}

// EffectModifyAbility579 子结构
type EffectModifyAbility579 struct {
}

// EffectModifyAbility580 子结构
type EffectModifyAbility580 struct {
}

// EffectModifyAbility581 子结构
type EffectModifyAbility581 struct {
}

// EffectModifyAbility582 子结构
type EffectModifyAbility582 struct {
}

// EffectModifyAbility583 子结构
type EffectModifyAbility583 struct {
}

// EffectModifyAbility584 子结构
type EffectModifyAbility584 struct {
}

// EffectModifyAbility585 子结构
type EffectModifyAbility585 struct {
}

// EffectModifyAbility586 子结构
type EffectModifyAbility586 struct {
}

// EffectModifyAbility587 子结构
type EffectModifyAbility587 struct {
}

// EffectModifyAbility588 子结构
type EffectModifyAbility588 struct {
}

// EffectModifyAbility589 子结构
type EffectModifyAbility589 struct {
}

// EffectModifyAbility590 子结构
type EffectModifyAbility590 struct {
}

// EffectModifyAbility591 子结构
type EffectModifyAbility591 struct {
}

// EffectModifyAbility592 子结构
type EffectModifyAbility592 struct {
}

// EffectModifyAbility593 子结构
type EffectModifyAbility593 struct {
}

// EffectModifyAbility594 子结构
type EffectModifyAbility594 struct {
}

// EffectModifyAbility595 子结构
type EffectModifyAbility595 struct {
}

// EffectModifyAbility596 子结构
type EffectModifyAbility596 struct {
}

// EffectModifyAbility597 子结构
type EffectModifyAbility597 struct {
}

// EffectModifyAbility598 子结构
type EffectModifyAbility598 struct {
}

// EffectModifyAbility599 子结构
type EffectModifyAbility599 struct {
}

// EffectModifyAbility600 子结构
type EffectModifyAbility600 struct {
}

// EffectModifyAbility601 子结构
type EffectModifyAbility601 struct {
}

// EffectModifyAbility602 子结构
type EffectModifyAbility602 struct {
}

// EffectModifyAbility603 子结构
type EffectModifyAbility603 struct {
}

// EffectModifyAbility604 子结构
type EffectModifyAbility604 struct {
}

// EffectModifyAbility605 子结构
type EffectModifyAbility605 struct {
}

// EffectModifyAbility606 子结构
type EffectModifyAbility606 struct {
}

// EffectModifyAbility607 子结构
type EffectModifyAbility607 struct {
}

// EffectModifyAbility608 子结构
type EffectModifyAbility608 struct {
}

// EffectModifyAbility609 子结构
type EffectModifyAbility609 struct {
}

// EffectModifyAbility610 子结构
type EffectModifyAbility610 struct {
}

// EffectModifyAbility611 子结构
type EffectModifyAbility611 struct {
}

// EffectModifyAbility612 子结构
type EffectModifyAbility612 struct {
}

// EffectModifyAbility613 子结构
type EffectModifyAbility613 struct {
}

// EffectModifyAbility614 子结构
type EffectModifyAbility614 struct {
}

// EffectModifyAbility615 子结构
type EffectModifyAbility615 struct {
}

// EffectModifyAbility616 子结构
type EffectModifyAbility616 struct {
}

// EffectModifyAbility617 子结构
type EffectModifyAbility617 struct {
}

// EffectModifyAbility618 子结构
type EffectModifyAbility618 struct {
}

// EffectModifyAbility619 子结构
type EffectModifyAbility619 struct {
}

// EffectModifyAbility620 子结构
type EffectModifyAbility620 struct {
}

// EffectModifyAbility621 子结构
type EffectModifyAbility621 struct {
}

// EffectModifyAbility622 子结构
type EffectModifyAbility622 struct {
}

// EffectModifyAbility623 子结构
type EffectModifyAbility623 struct {
}

// EffectModifyAbility624 子结构
type EffectModifyAbility624 struct {
}

// EffectModifyAbility625 子结构
type EffectModifyAbility625 struct {
}

// EffectModifyAbility626 子结构
type EffectModifyAbility626 struct {
}

// EffectModifyAbility627 子结构
type EffectModifyAbility627 struct {
}

// EffectModifyAbility628 子结构
type EffectModifyAbility628 struct {
}

// EffectModifyAbility629 子结构
type EffectModifyAbility629 struct {
}

// EffectModifyAbility630 子结构
type EffectModifyAbility630 struct {
}

// EffectModifyAbility631 子结构
type EffectModifyAbility631 struct {
}

// EffectModifyAbility632 子结构
type EffectModifyAbility632 struct {
}

// EffectModifyAbility633 子结构
type EffectModifyAbility633 struct {
}

// EffectModifyAbility634 子结构
type EffectModifyAbility634 struct {
}

// EffectModifyAbility635 子结构
type EffectModifyAbility635 struct {
}

// EffectModifyAbility636 子结构
type EffectModifyAbility636 struct {
}

// EffectModifyAbility637 子结构
type EffectModifyAbility637 struct {
}

// EffectModifyAbility638 子结构
type EffectModifyAbility638 struct {
}

// EffectModifyAbility639 子结构
type EffectModifyAbility639 struct {
}

// EffectModifyAbility640 子结构
type EffectModifyAbility640 struct {
}

// EffectModifyAbility641 子结构
type EffectModifyAbility641 struct {
}

// EffectModifyAbility642 子结构
type EffectModifyAbility642 struct {
}

// EffectModifyAbility643 子结构
type EffectModifyAbility643 struct {
}

// EffectModifyAbility644 子结构
type EffectModifyAbility644 struct {
}

// EffectModifyAbility645 子结构
type EffectModifyAbility645 struct {
}

// EffectModifyAbility646 子结构
type EffectModifyAbility646 struct {
}

// EffectModifyAbility647 子结构
type EffectModifyAbility647 struct {
}

// EffectModifyAbility648 子结构
type EffectModifyAbility648 struct {
}

// EffectModifyAbility649 子结构
type EffectModifyAbility649 struct {
}

// EffectModifyAbility650 子结构
type EffectModifyAbility650 struct {
}

// EffectGlyphConditionEvent1 子结构
type EffectGlyphConditionEvent1 struct {
}

// EffectGlyphConditionEvent2 子结构
type EffectGlyphConditionEvent2 struct {
}

// EffectGlyphConditionEvent3 子结构
type EffectGlyphConditionEvent3 struct {
}

// EffectGlyphConditionEvent4 子结构
type EffectGlyphConditionEvent4 struct {
}

// EffectGlyphConditionEvent5 子结构
type EffectGlyphConditionEvent5 struct {
}

// EffectGlyphConditionEvent6 子结构
type EffectGlyphConditionEvent6 struct {
}

// EffectGlyphConditionEvent7 子结构
type EffectGlyphConditionEvent7 struct {
}

// EffectGlyphConditionEvent8 子结构
type EffectGlyphConditionEvent8 struct {
}

// EffectGlyphConditionEvent9 子结构
type EffectGlyphConditionEvent9 struct {
}

// EffectGlyphConditionEvent10 子结构
type EffectGlyphConditionEvent10 struct {
}

// EffectGlyphConditionEvent11 子结构
type EffectGlyphConditionEvent11 struct {
}

// EffectGlyphConditionEvent12 子结构
type EffectGlyphConditionEvent12 struct {
}

// EffectGlyphConditionEvent13 子结构
type EffectGlyphConditionEvent13 struct {
}

// EffectGlyphConditionEvent14 子结构
type EffectGlyphConditionEvent14 struct {
}

// EffectGlyphConditionEvent15 子结构
type EffectGlyphConditionEvent15 struct {
}

// EffectGlyphConditionEvent16 子结构
type EffectGlyphConditionEvent16 struct {
}

// EffectGlyphConditionEvent17 子结构
type EffectGlyphConditionEvent17 struct {
}

// EffectGlyphConditionEvent18 子结构
type EffectGlyphConditionEvent18 struct {
}

// EffectGlyphConditionEvent19 子结构
type EffectGlyphConditionEvent19 struct {
}

// EffectGlyphConditionEvent20 子结构
type EffectGlyphConditionEvent20 struct {
}

// EffectGlyphConditionEvent21 子结构
type EffectGlyphConditionEvent21 struct {
}

// EffectGlyphConditionEvent22 子结构
type EffectGlyphConditionEvent22 struct {
}

// EffectGlyphConditionEvent23 子结构
type EffectGlyphConditionEvent23 struct {
}

// EffectGlyphConditionEvent24 子结构
type EffectGlyphConditionEvent24 struct {
}

// EffectGlyphConditionEvent25 子结构
type EffectGlyphConditionEvent25 struct {
}

// EffectGlyphConditionEvent26 子结构
type EffectGlyphConditionEvent26 struct {
}

// EffectGlyphConditionEvent27 子结构
type EffectGlyphConditionEvent27 struct {
}

// EffectGlyphConditionEvent28 子结构
type EffectGlyphConditionEvent28 struct {
}

// EffectGlyphConditionEvent29 子结构
type EffectGlyphConditionEvent29 struct {
}

// EffectGlyphConditionEvent30 子结构
type EffectGlyphConditionEvent30 struct {
}

// EffectGlyphConditionEvent31 子结构
type EffectGlyphConditionEvent31 struct {
}

// EffectGlyphConditionEvent32 子结构
type EffectGlyphConditionEvent32 struct {
}

// EffectGlyphConditionEvent33 子结构
type EffectGlyphConditionEvent33 struct {
}

// EffectGlyphConditionEvent34 子结构
type EffectGlyphConditionEvent34 struct {
}

// EffectGlyphConditionEvent35 子结构
type EffectGlyphConditionEvent35 struct {
}

// EffectGlyphConditionEvent36 子结构
type EffectGlyphConditionEvent36 struct {
}

// EffectGlyphConditionEvent37 子结构
type EffectGlyphConditionEvent37 struct {
}

// EffectGlyphConditionEvent38 子结构
type EffectGlyphConditionEvent38 struct {
}

// EffectGlyphConditionEvent39 子结构
type EffectGlyphConditionEvent39 struct {
}

// EffectGlyphConditionEvent40 子结构
type EffectGlyphConditionEvent40 struct {
}

// EffectGlyphConditionEvent41 子结构
type EffectGlyphConditionEvent41 struct {
}

// EffectGlyphConditionEvent42 子结构
type EffectGlyphConditionEvent42 struct {
}

// EffectGlyphConditionEvent43 子结构
type EffectGlyphConditionEvent43 struct {
}

// EffectGlyphConditionEvent44 子结构
type EffectGlyphConditionEvent44 struct {
}

// EffectGlyphConditionEvent45 子结构
type EffectGlyphConditionEvent45 struct {
}

// EffectGlyphConditionEvent46 子结构
type EffectGlyphConditionEvent46 struct {
}

// EffectGlyphConditionEvent47 子结构
type EffectGlyphConditionEvent47 struct {
}

// EffectGlyphConditionEvent48 子结构
type EffectGlyphConditionEvent48 struct {
}

// EffectGlyphConditionEvent49 子结构
type EffectGlyphConditionEvent49 struct {
}

// EffectGlyphConditionEvent50 子结构
type EffectGlyphConditionEvent50 struct {
}

// EffectGlyphConditionEvent51 子结构
type EffectGlyphConditionEvent51 struct {
}

// EffectGlyphConditionEvent52 子结构
type EffectGlyphConditionEvent52 struct {
}

// EffectGlyphConditionEvent53 子结构
type EffectGlyphConditionEvent53 struct {
}

// EffectGlyphConditionEvent54 子结构
type EffectGlyphConditionEvent54 struct {
}

// EffectGlyphConditionEvent55 子结构
type EffectGlyphConditionEvent55 struct {
}

// EffectGlyphConditionEvent56 子结构
type EffectGlyphConditionEvent56 struct {
}

// EffectGlyphConditionEvent57 子结构
type EffectGlyphConditionEvent57 struct {
}

// EffectGlyphConditionEvent58 子结构
type EffectGlyphConditionEvent58 struct {
}

// EffectGlyphConditionEvent59 子结构
type EffectGlyphConditionEvent59 struct {
}

// EffectGlyphConditionEvent60 子结构
type EffectGlyphConditionEvent60 struct {
}

// EffectGlyphConditionEvent61 子结构
type EffectGlyphConditionEvent61 struct {
}

// EffectGlyphConditionEvent62 子结构
type EffectGlyphConditionEvent62 struct {
}

// EffectGlyphConditionEvent63 子结构
type EffectGlyphConditionEvent63 struct {
}

// EffectGlyphConditionEvent64 子结构
type EffectGlyphConditionEvent64 struct {
}

// EffectGlyphConditionEvent65 子结构
type EffectGlyphConditionEvent65 struct {
}

// EffectGlyphConditionEvent66 子结构
type EffectGlyphConditionEvent66 struct {
}

// EffectGlyphConditionEvent67 子结构
type EffectGlyphConditionEvent67 struct {
}

// EffectGlyphConditionEvent68 子结构
type EffectGlyphConditionEvent68 struct {
}

// EffectGlyphConditionEvent69 子结构
type EffectGlyphConditionEvent69 struct {
}

// EffectGlyphConditionEvent70 子结构
type EffectGlyphConditionEvent70 struct {
}

// EffectGlyphConditionEvent71 子结构
type EffectGlyphConditionEvent71 struct {
}

// EffectGlyphConditionEvent72 子结构
type EffectGlyphConditionEvent72 struct {
}

// EffectGlyphConditionEvent73 子结构
type EffectGlyphConditionEvent73 struct {
}

// EffectGlyphConditionEvent74 子结构
type EffectGlyphConditionEvent74 struct {
}

// EffectGlyphConditionEvent75 子结构
type EffectGlyphConditionEvent75 struct {
}

// EffectGlyphConditionEvent76 子结构
type EffectGlyphConditionEvent76 struct {
}

// EffectGlyphConditionEvent77 子结构
type EffectGlyphConditionEvent77 struct {
}

// EffectGlyphConditionEvent78 子结构
type EffectGlyphConditionEvent78 struct {
}

// EffectGlyphConditionEvent79 子结构
type EffectGlyphConditionEvent79 struct {
}

// EffectGlyphConditionEvent80 子结构
type EffectGlyphConditionEvent80 struct {
}

// EffectGlyphConditionEvent81 子结构
type EffectGlyphConditionEvent81 struct {
}

// EffectGlyphConditionEvent82 子结构
type EffectGlyphConditionEvent82 struct {
}

// EffectGlyphConditionEvent83 子结构
type EffectGlyphConditionEvent83 struct {
}

// EffectGlyphConditionEvent84 子结构
type EffectGlyphConditionEvent84 struct {
}

// EffectGlyphConditionEvent85 子结构
type EffectGlyphConditionEvent85 struct {
}

// EffectGlyphConditionEvent86 子结构
type EffectGlyphConditionEvent86 struct {
}

// EffectGlyphConditionEvent87 子结构
type EffectGlyphConditionEvent87 struct {
}

// EffectGlyphConditionEvent88 子结构
type EffectGlyphConditionEvent88 struct {
}

// EffectGlyphConditionEvent89 子结构
type EffectGlyphConditionEvent89 struct {
}

// EffectGlyphConditionEvent90 子结构
type EffectGlyphConditionEvent90 struct {
}

// EffectGlyphConditionEvent91 子结构
type EffectGlyphConditionEvent91 struct {
}

// EffectGlyphConditionEvent92 子结构
type EffectGlyphConditionEvent92 struct {
}

// EffectGlyphConditionEvent93 子结构
type EffectGlyphConditionEvent93 struct {
}

// EffectGlyphConditionEvent94 子结构
type EffectGlyphConditionEvent94 struct {
}

// EffectGlyphConditionEvent95 子结构
type EffectGlyphConditionEvent95 struct {
}

// EffectGlyphConditionEvent96 子结构
type EffectGlyphConditionEvent96 struct {
}

// EffectGlyphConditionEvent97 子结构
type EffectGlyphConditionEvent97 struct {
}

// EffectGlyphConditionEvent98 子结构
type EffectGlyphConditionEvent98 struct {
}

// EffectGlyphConditionEvent99 子结构
type EffectGlyphConditionEvent99 struct {
}

// EffectGlyphConditionEvent100 子结构
type EffectGlyphConditionEvent100 struct {
}

// EffectCommonConditionEvent1 子结构
type EffectCommonConditionEvent1 struct {
}

// EffectCommonConditionEvent2 子结构
type EffectCommonConditionEvent2 struct {
}

// EffectCommonConditionEvent3 子结构
type EffectCommonConditionEvent3 struct {
}

// EffectCommonConditionEvent4 子结构
type EffectCommonConditionEvent4 struct {
}

// EffectCommonConditionEvent5 子结构
type EffectCommonConditionEvent5 struct {
}

// EffectCommonConditionEvent6 子结构
type EffectCommonConditionEvent6 struct {
}

// EffectCommonConditionEvent7 子结构
type EffectCommonConditionEvent7 struct {
}

// EffectCommonConditionEvent8 子结构
type EffectCommonConditionEvent8 struct {
}

// EffectCommonConditionEvent9 子结构
type EffectCommonConditionEvent9 struct {
}

// EffectCommonConditionEvent10 子结构
type EffectCommonConditionEvent10 struct {
}

// EffectCommonConditionEvent11 子结构
type EffectCommonConditionEvent11 struct {
}

// EffectCommonConditionEvent12 子结构
type EffectCommonConditionEvent12 struct {
}

// EffectCommonConditionEvent13 子结构
type EffectCommonConditionEvent13 struct {
}

// EffectCommonConditionEvent14 子结构
type EffectCommonConditionEvent14 struct {
}

// EffectCommonConditionEvent15 子结构
type EffectCommonConditionEvent15 struct {
}

// EffectCommonConditionEvent16 子结构
type EffectCommonConditionEvent16 struct {
}

// EffectCommonConditionEvent17 子结构
type EffectCommonConditionEvent17 struct {
}

// EffectCommonConditionEvent18 子结构
type EffectCommonConditionEvent18 struct {
}

// EffectCommonConditionEvent19 子结构
type EffectCommonConditionEvent19 struct {
}

// EffectCommonConditionEvent20 子结构
type EffectCommonConditionEvent20 struct {
}

// EffectEquip 子结构
type EffectEquip struct {
}

// EffectModifyMoveSpeed 子结构
type EffectModifyMoveSpeed struct {
	SpeedPercent  int16 `bns:"speed-percent;min:-32768;max:32767;default:0" json:"speed-percent" xml:"speed-percent,attr"`
}

// EffectModifyCastSpeed 子结构
type EffectModifyCastSpeed struct {
	CastSpeedPercent  int16 `bns:"cast-speed-percent;min:-32768;max:32767;default:0" json:"cast-speed-percent" xml:"cast-speed-percent,attr"`
}

// EffectDull 子结构
type EffectDull struct {
	MoveSpeedPercent  int16 `bns:"move-speed-percent;min:-32768;max:32767;default:0" json:"move-speed-percent" xml:"move-speed-percent,attr"`
	CastSpeedPercent  int16 `bns:"cast-speed-percent;min:-32768;max:32767;default:0" json:"cast-speed-percent" xml:"cast-speed-percent,attr"`
}

// EffectInitializeRecycleGroup 子结构
type EffectInitializeRecycleGroup struct {
	InitializeRecycleGroup    EffectInitializeRecycleGroupInitializeRecycleGroup `bns:"initialize-recycle-group;repeat:2;max:0;default:none" json:"initialize-recycle-group" xml:"initialize-recycle-group,attr"`
	InitializeRecycleGroupId  []int8 `bns:"initialize-recycle-group-id;repeat:2;max:65;default:0" json:"initialize-recycle-group-id" xml:"initialize-recycle-group-id,attr"`
}

// EffectInitializeRecycleGroupInitializeRecycleGroup 枚举类型定义
type EffectInitializeRecycleGroupInitializeRecycleGroup string

const (
	EffectInitializeRecycleGroupInitializeRecycleGroup_NONE EffectInitializeRecycleGroupInitializeRecycleGroup = "none"
	EffectInitializeRecycleGroupInitializeRecycleGroup_CLASS EffectInitializeRecycleGroupInitializeRecycleGroup = "class"
	EffectInitializeRecycleGroupInitializeRecycleGroup_ITEM_1 EffectInitializeRecycleGroupInitializeRecycleGroup = "item-1"
	EffectInitializeRecycleGroupInitializeRecycleGroup_ITEM_2 EffectInitializeRecycleGroupInitializeRecycleGroup = "item-2"
	EffectInitializeRecycleGroupInitializeRecycleGroup_CLASS_2 EffectInitializeRecycleGroupInitializeRecycleGroup = "class-2"
	EffectInitializeRecycleGroupInitializeRecycleGroup_DB EffectInitializeRecycleGroupInitializeRecycleGroup = "db"
	EffectInitializeRecycleGroupInitializeRecycleGroup_GADGET EffectInitializeRecycleGroupInitializeRecycleGroup = "gadget"
)

func (t *EffectInitializeRecycleGroupInitializeRecycleGroup) UnmarshalText(text []byte) error {
	*t = EffectInitializeRecycleGroupInitializeRecycleGroup(string(text))
	return nil
}


// EffectModifyRecycleTime 子结构
type EffectModifyRecycleTime struct {
	RecycleGroup            EffectModifyRecycleTimeRecycleGroup `bns:"recycle-group;repeat:2;max:0;default:none" json:"recycle-group" xml:"recycle-group,attr"`
	RecycleGroupId          []int8 `bns:"recycle-group-id;repeat:2;max:65;default:0" json:"recycle-group-id" xml:"recycle-group-id,attr"`
	RecycleGroupModifyTime  []string `bns:"recycle-group-modify-time;repeat:2;min:-2147483647;default:0" json:"recycle-group-modify-time" xml:"recycle-group-modify-time,attr"`
}

// EffectModifyRecycleTimeRecycleGroup 枚举类型定义
type EffectModifyRecycleTimeRecycleGroup string

const (
	EffectModifyRecycleTimeRecycleGroup_NONE EffectModifyRecycleTimeRecycleGroup = "none"
	EffectModifyRecycleTimeRecycleGroup_CLASS EffectModifyRecycleTimeRecycleGroup = "class"
	EffectModifyRecycleTimeRecycleGroup_ITEM_1 EffectModifyRecycleTimeRecycleGroup = "item-1"
	EffectModifyRecycleTimeRecycleGroup_ITEM_2 EffectModifyRecycleTimeRecycleGroup = "item-2"
	EffectModifyRecycleTimeRecycleGroup_CLASS_2 EffectModifyRecycleTimeRecycleGroup = "class-2"
	EffectModifyRecycleTimeRecycleGroup_DB EffectModifyRecycleTimeRecycleGroup = "db"
	EffectModifyRecycleTimeRecycleGroup_GADGET EffectModifyRecycleTimeRecycleGroup = "gadget"
)

func (t *EffectModifyRecycleTimeRecycleGroup) UnmarshalText(text []byte) error {
	*t = EffectModifyRecycleTimeRecycleGroup(string(text))
	return nil
}


// EffectSetRecycleTime 子结构
type EffectSetRecycleTime struct {
	RecycleGroup         EffectSetRecycleTimeRecycleGroup `bns:"recycle-group;repeat:2;max:0;default:none" json:"recycle-group" xml:"recycle-group,attr"`
	RecycleGroupId       []int8 `bns:"recycle-group-id;repeat:2;max:65;default:0" json:"recycle-group-id" xml:"recycle-group-id,attr"`
	RecycleGroupSetTime  []string `bns:"recycle-group-set-time;repeat:2;default:0" json:"recycle-group-set-time" xml:"recycle-group-set-time,attr"`
}

// EffectSetRecycleTimeRecycleGroup 枚举类型定义
type EffectSetRecycleTimeRecycleGroup string

const (
	EffectSetRecycleTimeRecycleGroup_NONE EffectSetRecycleTimeRecycleGroup = "none"
	EffectSetRecycleTimeRecycleGroup_CLASS EffectSetRecycleTimeRecycleGroup = "class"
	EffectSetRecycleTimeRecycleGroup_ITEM_1 EffectSetRecycleTimeRecycleGroup = "item-1"
	EffectSetRecycleTimeRecycleGroup_ITEM_2 EffectSetRecycleTimeRecycleGroup = "item-2"
	EffectSetRecycleTimeRecycleGroup_CLASS_2 EffectSetRecycleTimeRecycleGroup = "class-2"
	EffectSetRecycleTimeRecycleGroup_DB EffectSetRecycleTimeRecycleGroup = "db"
	EffectSetRecycleTimeRecycleGroup_GADGET EffectSetRecycleTimeRecycleGroup = "gadget"
)

func (t *EffectSetRecycleTimeRecycleGroup) UnmarshalText(text []byte) error {
	*t = EffectSetRecycleTimeRecycleGroup(string(text))
	return nil
}


// EffectInitializeConditionEventRecycleGroup 子结构
type EffectInitializeConditionEventRecycleGroup struct {
}

// EffectIntervalMeleePhysicalDamage 子结构
type EffectIntervalMeleePhysicalDamage struct {
}

// EffectIntervalRangePhysicalDamage 子结构
type EffectIntervalRangePhysicalDamage struct {
}

// EffectIntervalForceDamage 子结构
type EffectIntervalForceDamage struct {
}

// EffectBurn 子结构
type EffectBurn struct {
}

// EffectBindingSkillStep 子结构
type EffectBindingSkillStep struct {
}

// EffectRecallToCaster 子结构
type EffectRecallToCaster struct {
}

// EffectRecallToPosition 子结构
type EffectRecallToPosition struct {
}

// EffectEmbersExplosionTimer 子结构
type EffectEmbersExplosionTimer struct {
}

// EffectReplacePosition 子结构
type EffectReplacePosition struct {
}

// EffectPoison 子结构
type EffectPoison struct {
}

// EffectPoison2 子结构
type EffectPoison2 struct {
}

// EffectPoisonExplosion 子结构
type EffectPoisonExplosion struct {
}

// EffectPoison2Explosion 子结构
type EffectPoison2Explosion struct {
}

// EffectAppliedPoison 子结构
type EffectAppliedPoison struct {
}

// EffectSpiderWeb 子结构
type EffectSpiderWeb struct {
}

// EffectTimeBomb 子结构
type EffectTimeBomb struct {
	DispelAttribute        EffectTimeBombDispelAttribute `bns:"dispel-attribute;repeat:4;max:0;default:none" json:"dispel-attribute" xml:"dispel-attribute,attr"`
	DispelAttributeValue   int64 `bns:"dispel-attribute-value;min:-9223372036854775807;max:9223372036854775807;default:0" json:"dispel-attribute-value" xml:"dispel-attribute-value,attr"`
	DispelAttributeValue2  int64 `bns:"dispel-attribute-value-2;min:-9223372036854775807;max:9223372036854775807;default:0" json:"dispel-attribute-value-2" xml:"dispel-attribute-value-2,attr"`
	DispelAttributeValue3  int64 `bns:"dispel-attribute-value-3;min:-9223372036854775807;max:9223372036854775807;default:0" json:"dispel-attribute-value-3" xml:"dispel-attribute-value-3,attr"`
}

// EffectTimeBombDispelAttribute 枚举类型定义
type EffectTimeBombDispelAttribute string

const (
	EffectTimeBombDispelAttribute_NONE EffectTimeBombDispelAttribute = "none"
	EffectTimeBombDispelAttribute_회복 EffectTimeBombDispelAttribute = "회복"
	EffectTimeBombDispelAttribute_진드기 EffectTimeBombDispelAttribute = "진드기"
	EffectTimeBombDispelAttribute_불 EffectTimeBombDispelAttribute = "불"
	EffectTimeBombDispelAttribute_은사 EffectTimeBombDispelAttribute = "은사"
	EffectTimeBombDispelAttribute_거미줄 EffectTimeBombDispelAttribute = "거미줄"
	EffectTimeBombDispelAttribute_독 EffectTimeBombDispelAttribute = "독"
	EffectTimeBombDispelAttribute_은신 EffectTimeBombDispelAttribute = "은신"
	EffectTimeBombDispelAttribute_투명 EffectTimeBombDispelAttribute = "투명"
	EffectTimeBombDispelAttribute_광기 EffectTimeBombDispelAttribute = "광기"
	EffectTimeBombDispelAttribute_얼음감옥 EffectTimeBombDispelAttribute = "얼음감옥"
	EffectTimeBombDispelAttribute_독나방 EffectTimeBombDispelAttribute = "독나방"
	EffectTimeBombDispelAttribute_가젯드랍 EffectTimeBombDispelAttribute = "가젯드랍"
	EffectTimeBombDispelAttribute_다운 EffectTimeBombDispelAttribute = "다운"
	EffectTimeBombDispelAttribute_넉백대시 EffectTimeBombDispelAttribute = "넉백대시"
	EffectTimeBombDispelAttribute_방어불가 EffectTimeBombDispelAttribute = "방어불가"
	EffectTimeBombDispelAttribute_도발 EffectTimeBombDispelAttribute = "도발"
	EffectTimeBombDispelAttribute_도망 EffectTimeBombDispelAttribute = "도망"
	EffectTimeBombDispelAttribute_이동불가 EffectTimeBombDispelAttribute = "이동불가"
	EffectTimeBombDispelAttribute_대시불가 EffectTimeBombDispelAttribute = "대시불가"
	EffectTimeBombDispelAttribute_감속 EffectTimeBombDispelAttribute = "감속"
	EffectTimeBombDispelAttribute_기절 EffectTimeBombDispelAttribute = "기절"
	EffectTimeBombDispelAttribute_얼어붙음 EffectTimeBombDispelAttribute = "얼어붙음"
	EffectTimeBombDispelAttribute_행동불가 EffectTimeBombDispelAttribute = "행동불가"
	EffectTimeBombDispelAttribute_출혈 EffectTimeBombDispelAttribute = "출혈"
	EffectTimeBombDispelAttribute_치유 EffectTimeBombDispelAttribute = "치유"
	EffectTimeBombDispelAttribute_얼음 EffectTimeBombDispelAttribute = "얼음"
	EffectTimeBombDispelAttribute_맹독 EffectTimeBombDispelAttribute = "맹독"
	EffectTimeBombDispelAttribute_막기 EffectTimeBombDispelAttribute = "막기"
	EffectTimeBombDispelAttribute_속박 EffectTimeBombDispelAttribute = "속박"
	EffectTimeBombDispelAttribute_제압 EffectTimeBombDispelAttribute = "제압"
	EffectTimeBombDispelAttribute_위치바꾸기 EffectTimeBombDispelAttribute = "위치바꾸기"
	EffectTimeBombDispelAttribute_장악연계 EffectTimeBombDispelAttribute = "장악연계"
	EffectTimeBombDispelAttribute_무적 EffectTimeBombDispelAttribute = "무적"
	EffectTimeBombDispelAttribute_멍해짐 EffectTimeBombDispelAttribute = "멍해짐"
	EffectTimeBombDispelAttribute_앞차기 EffectTimeBombDispelAttribute = "앞차기"
	EffectTimeBombDispelAttribute_혼절 EffectTimeBombDispelAttribute = "혼절"
	EffectTimeBombDispelAttribute_광폭해짐 EffectTimeBombDispelAttribute = "광폭해짐"
	EffectTimeBombDispelAttribute_공중 EffectTimeBombDispelAttribute = "공중"
	EffectTimeBombDispelAttribute_그로기 EffectTimeBombDispelAttribute = "그로기"
	EffectTimeBombDispelAttribute_난무 EffectTimeBombDispelAttribute = "난무"
	EffectTimeBombDispelAttribute_넉백 EffectTimeBombDispelAttribute = "넉백"
	EffectTimeBombDispelAttribute_흡공 EffectTimeBombDispelAttribute = "흡공"
	EffectTimeBombDispelAttribute_퀘스트_1 EffectTimeBombDispelAttribute = "퀘스트-1"
	EffectTimeBombDispelAttribute_퀘스트_2 EffectTimeBombDispelAttribute = "퀘스트-2"
	EffectTimeBombDispelAttribute_퀘스트_3 EffectTimeBombDispelAttribute = "퀘스트-3"
	EffectTimeBombDispelAttribute_퀘스트_4 EffectTimeBombDispelAttribute = "퀘스트-4"
	EffectTimeBombDispelAttribute_퀘스트_5 EffectTimeBombDispelAttribute = "퀘스트-5"
	EffectTimeBombDispelAttribute_대상공중 EffectTimeBombDispelAttribute = "대상공중"
	EffectTimeBombDispelAttribute_보스_1 EffectTimeBombDispelAttribute = "보스-1"
	EffectTimeBombDispelAttribute_보스_2 EffectTimeBombDispelAttribute = "보스-2"
	EffectTimeBombDispelAttribute_보스_3 EffectTimeBombDispelAttribute = "보스-3"
	EffectTimeBombDispelAttribute_보스대쉬 EffectTimeBombDispelAttribute = "보스대쉬"
	EffectTimeBombDispelAttribute_그림자 EffectTimeBombDispelAttribute = "그림자"
	EffectTimeBombDispelAttribute_중첩불가1 EffectTimeBombDispelAttribute = "중첩불가1"
	EffectTimeBombDispelAttribute_중첩불가2 EffectTimeBombDispelAttribute = "중첩불가2"
	EffectTimeBombDispelAttribute_조건만족 EffectTimeBombDispelAttribute = "조건만족"
	EffectTimeBombDispelAttribute_소환사독 EffectTimeBombDispelAttribute = "소환사독"
	EffectTimeBombDispelAttribute_탱킹장판 EffectTimeBombDispelAttribute = "탱킹장판"
	EffectTimeBombDispelAttribute_검막 EffectTimeBombDispelAttribute = "검막"
	EffectTimeBombDispelAttribute_비트 EffectTimeBombDispelAttribute = "비트"
	EffectTimeBombDispelAttribute_홍옥 EffectTimeBombDispelAttribute = "홍옥"
	EffectTimeBombDispelAttribute_녹주석 EffectTimeBombDispelAttribute = "녹주석"
	EffectTimeBombDispelAttribute_보스저항_1 EffectTimeBombDispelAttribute = "보스저항-1"
	EffectTimeBombDispelAttribute_보스저항_2 EffectTimeBombDispelAttribute = "보스저항-2"
	EffectTimeBombDispelAttribute_보스저항_3 EffectTimeBombDispelAttribute = "보스저항-3"
	EffectTimeBombDispelAttribute_보스저항_4 EffectTimeBombDispelAttribute = "보스저항-4"
	EffectTimeBombDispelAttribute_보스저항_5 EffectTimeBombDispelAttribute = "보스저항-5"
	EffectTimeBombDispelAttribute_낙인저항_1 EffectTimeBombDispelAttribute = "낙인저항-1"
	EffectTimeBombDispelAttribute_낙인저항_2 EffectTimeBombDispelAttribute = "낙인저항-2"
	EffectTimeBombDispelAttribute_낙인저항_3 EffectTimeBombDispelAttribute = "낙인저항-3"
	EffectTimeBombDispelAttribute_낙인저항_4 EffectTimeBombDispelAttribute = "낙인저항-4"
	EffectTimeBombDispelAttribute_마성_1 EffectTimeBombDispelAttribute = "마성-1"
	EffectTimeBombDispelAttribute_마성_2 EffectTimeBombDispelAttribute = "마성-2"
	EffectTimeBombDispelAttribute_마성_3 EffectTimeBombDispelAttribute = "마성-3"
	EffectTimeBombDispelAttribute_마성_4 EffectTimeBombDispelAttribute = "마성-4"
	EffectTimeBombDispelAttribute_주술체 EffectTimeBombDispelAttribute = "주술체"
	EffectTimeBombDispelAttribute_소울 EffectTimeBombDispelAttribute = "소울"
	EffectTimeBombDispelAttribute_부적 EffectTimeBombDispelAttribute = "부적"
	EffectTimeBombDispelAttribute_환마 EffectTimeBombDispelAttribute = "환마"
	EffectTimeBombDispelAttribute_반사 EffectTimeBombDispelAttribute = "반사"
	EffectTimeBombDispelAttribute_NPC_1 EffectTimeBombDispelAttribute = "NPC-1"
	EffectTimeBombDispelAttribute_NPC_2 EffectTimeBombDispelAttribute = "NPC-2"
	EffectTimeBombDispelAttribute_NPC_3 EffectTimeBombDispelAttribute = "NPC-3"
	EffectTimeBombDispelAttribute_NPC_4 EffectTimeBombDispelAttribute = "NPC-4"
	EffectTimeBombDispelAttribute_NPC_5 EffectTimeBombDispelAttribute = "NPC-5"
	EffectTimeBombDispelAttribute_NPC_6 EffectTimeBombDispelAttribute = "NPC-6"
	EffectTimeBombDispelAttribute_NPC_7 EffectTimeBombDispelAttribute = "NPC-7"
	EffectTimeBombDispelAttribute_NPC_8 EffectTimeBombDispelAttribute = "NPC-8"
	EffectTimeBombDispelAttribute_NPC_9 EffectTimeBombDispelAttribute = "NPC-9"
	EffectTimeBombDispelAttribute_NPC_10 EffectTimeBombDispelAttribute = "NPC-10"
	EffectTimeBombDispelAttribute_낙인저항_5 EffectTimeBombDispelAttribute = "낙인저항-5"
	EffectTimeBombDispelAttribute_낙인저항_6 EffectTimeBombDispelAttribute = "낙인저항-6"
	EffectTimeBombDispelAttribute_낙인저항_7 EffectTimeBombDispelAttribute = "낙인저항-7"
	EffectTimeBombDispelAttribute_낙인저항_8 EffectTimeBombDispelAttribute = "낙인저항-8"
	EffectTimeBombDispelAttribute_클래스_1 EffectTimeBombDispelAttribute = "클래스-1"
	EffectTimeBombDispelAttribute_클래스_2 EffectTimeBombDispelAttribute = "클래스-2"
	EffectTimeBombDispelAttribute_클래스_3 EffectTimeBombDispelAttribute = "클래스-3"
	EffectTimeBombDispelAttribute_클래스_4 EffectTimeBombDispelAttribute = "클래스-4"
	EffectTimeBombDispelAttribute_클래스_5 EffectTimeBombDispelAttribute = "클래스-5"
	EffectTimeBombDispelAttribute_클래스_6 EffectTimeBombDispelAttribute = "클래스-6"
	EffectTimeBombDispelAttribute_클래스_7 EffectTimeBombDispelAttribute = "클래스-7"
	EffectTimeBombDispelAttribute_클래스_8 EffectTimeBombDispelAttribute = "클래스-8"
	EffectTimeBombDispelAttribute_클래스_9 EffectTimeBombDispelAttribute = "클래스-9"
	EffectTimeBombDispelAttribute_클래스_10 EffectTimeBombDispelAttribute = "클래스-10"
	EffectTimeBombDispelAttribute_클래스_11 EffectTimeBombDispelAttribute = "클래스-11"
	EffectTimeBombDispelAttribute_클래스_12 EffectTimeBombDispelAttribute = "클래스-12"
	EffectTimeBombDispelAttribute_클래스_13 EffectTimeBombDispelAttribute = "클래스-13"
	EffectTimeBombDispelAttribute_클래스_14 EffectTimeBombDispelAttribute = "클래스-14"
	EffectTimeBombDispelAttribute_클래스_15 EffectTimeBombDispelAttribute = "클래스-15"
	EffectTimeBombDispelAttribute_클래스_16 EffectTimeBombDispelAttribute = "클래스-16"
	EffectTimeBombDispelAttribute_클래스_17 EffectTimeBombDispelAttribute = "클래스-17"
	EffectTimeBombDispelAttribute_클래스_18 EffectTimeBombDispelAttribute = "클래스-18"
	EffectTimeBombDispelAttribute_클래스_19 EffectTimeBombDispelAttribute = "클래스-19"
	EffectTimeBombDispelAttribute_클래스_20 EffectTimeBombDispelAttribute = "클래스-20"
	EffectTimeBombDispelAttribute_클래스_21 EffectTimeBombDispelAttribute = "클래스-21"
	EffectTimeBombDispelAttribute_클래스_22 EffectTimeBombDispelAttribute = "클래스-22"
	EffectTimeBombDispelAttribute_클래스_23 EffectTimeBombDispelAttribute = "클래스-23"
	EffectTimeBombDispelAttribute_클래스_24 EffectTimeBombDispelAttribute = "클래스-24"
	EffectTimeBombDispelAttribute_클래스_25 EffectTimeBombDispelAttribute = "클래스-25"
	EffectTimeBombDispelAttribute_클래스_26 EffectTimeBombDispelAttribute = "클래스-26"
	EffectTimeBombDispelAttribute_클래스_27 EffectTimeBombDispelAttribute = "클래스-27"
	EffectTimeBombDispelAttribute_클래스_28 EffectTimeBombDispelAttribute = "클래스-28"
	EffectTimeBombDispelAttribute_클래스_29 EffectTimeBombDispelAttribute = "클래스-29"
	EffectTimeBombDispelAttribute_클래스_30 EffectTimeBombDispelAttribute = "클래스-30"
	EffectTimeBombDispelAttribute_클래스_31 EffectTimeBombDispelAttribute = "클래스-31"
	EffectTimeBombDispelAttribute_클래스_32 EffectTimeBombDispelAttribute = "클래스-32"
	EffectTimeBombDispelAttribute_클래스_33 EffectTimeBombDispelAttribute = "클래스-33"
	EffectTimeBombDispelAttribute_클래스_34 EffectTimeBombDispelAttribute = "클래스-34"
	EffectTimeBombDispelAttribute_클래스_35 EffectTimeBombDispelAttribute = "클래스-35"
	EffectTimeBombDispelAttribute_클래스_36 EffectTimeBombDispelAttribute = "클래스-36"
	EffectTimeBombDispelAttribute_클래스_37 EffectTimeBombDispelAttribute = "클래스-37"
	EffectTimeBombDispelAttribute_클래스_38 EffectTimeBombDispelAttribute = "클래스-38"
	EffectTimeBombDispelAttribute_클래스_39 EffectTimeBombDispelAttribute = "클래스-39"
	EffectTimeBombDispelAttribute_클래스_40 EffectTimeBombDispelAttribute = "클래스-40"
	EffectTimeBombDispelAttribute_클래스_41 EffectTimeBombDispelAttribute = "클래스-41"
	EffectTimeBombDispelAttribute_클래스_42 EffectTimeBombDispelAttribute = "클래스-42"
	EffectTimeBombDispelAttribute_클래스_43 EffectTimeBombDispelAttribute = "클래스-43"
	EffectTimeBombDispelAttribute_클래스_44 EffectTimeBombDispelAttribute = "클래스-44"
	EffectTimeBombDispelAttribute_클래스_45 EffectTimeBombDispelAttribute = "클래스-45"
	EffectTimeBombDispelAttribute_클래스_46 EffectTimeBombDispelAttribute = "클래스-46"
	EffectTimeBombDispelAttribute_클래스_47 EffectTimeBombDispelAttribute = "클래스-47"
	EffectTimeBombDispelAttribute_클래스_48 EffectTimeBombDispelAttribute = "클래스-48"
	EffectTimeBombDispelAttribute_클래스_49 EffectTimeBombDispelAttribute = "클래스-49"
	EffectTimeBombDispelAttribute_클래스_50 EffectTimeBombDispelAttribute = "클래스-50"
	EffectTimeBombDispelAttribute_클래스_51 EffectTimeBombDispelAttribute = "클래스-51"
	EffectTimeBombDispelAttribute_클래스_52 EffectTimeBombDispelAttribute = "클래스-52"
	EffectTimeBombDispelAttribute_클래스_53 EffectTimeBombDispelAttribute = "클래스-53"
	EffectTimeBombDispelAttribute_클래스_54 EffectTimeBombDispelAttribute = "클래스-54"
	EffectTimeBombDispelAttribute_클래스_55 EffectTimeBombDispelAttribute = "클래스-55"
	EffectTimeBombDispelAttribute_클래스_56 EffectTimeBombDispelAttribute = "클래스-56"
	EffectTimeBombDispelAttribute_클래스_57 EffectTimeBombDispelAttribute = "클래스-57"
	EffectTimeBombDispelAttribute_클래스_58 EffectTimeBombDispelAttribute = "클래스-58"
	EffectTimeBombDispelAttribute_클래스_59 EffectTimeBombDispelAttribute = "클래스-59"
	EffectTimeBombDispelAttribute_클래스_60 EffectTimeBombDispelAttribute = "클래스-60"
	EffectTimeBombDispelAttribute_아이템조건_1 EffectTimeBombDispelAttribute = "아이템조건-1"
	EffectTimeBombDispelAttribute_어택글라이드 EffectTimeBombDispelAttribute = "어택글라이드"
	EffectTimeBombDispelAttribute_문양_1 EffectTimeBombDispelAttribute = "문양-1"
	EffectTimeBombDispelAttribute_문양_2 EffectTimeBombDispelAttribute = "문양-2"
	EffectTimeBombDispelAttribute_문양_3 EffectTimeBombDispelAttribute = "문양-3"
	EffectTimeBombDispelAttribute_문양_4 EffectTimeBombDispelAttribute = "문양-4"
	EffectTimeBombDispelAttribute_문양_5 EffectTimeBombDispelAttribute = "문양-5"
	EffectTimeBombDispelAttribute_문양_6 EffectTimeBombDispelAttribute = "문양-6"
	EffectTimeBombDispelAttribute_문양_7 EffectTimeBombDispelAttribute = "문양-7"
	EffectTimeBombDispelAttribute_문양_8 EffectTimeBombDispelAttribute = "문양-8"
	EffectTimeBombDispelAttribute_문양_9 EffectTimeBombDispelAttribute = "문양-9"
	EffectTimeBombDispelAttribute_문양_10 EffectTimeBombDispelAttribute = "문양-10"
	EffectTimeBombDispelAttribute_문양_11 EffectTimeBombDispelAttribute = "문양-11"
	EffectTimeBombDispelAttribute_문양_12 EffectTimeBombDispelAttribute = "문양-12"
	EffectTimeBombDispelAttribute_문양_13 EffectTimeBombDispelAttribute = "문양-13"
	EffectTimeBombDispelAttribute_문양_14 EffectTimeBombDispelAttribute = "문양-14"
	EffectTimeBombDispelAttribute_문양_15 EffectTimeBombDispelAttribute = "문양-15"
	EffectTimeBombDispelAttribute_문양_16 EffectTimeBombDispelAttribute = "문양-16"
	EffectTimeBombDispelAttribute_문양_17 EffectTimeBombDispelAttribute = "문양-17"
	EffectTimeBombDispelAttribute_문양_18 EffectTimeBombDispelAttribute = "문양-18"
	EffectTimeBombDispelAttribute_문양_19 EffectTimeBombDispelAttribute = "문양-19"
	EffectTimeBombDispelAttribute_문양_20 EffectTimeBombDispelAttribute = "문양-20"
	EffectTimeBombDispelAttribute_기믹_1 EffectTimeBombDispelAttribute = "기믹-1"
	EffectTimeBombDispelAttribute_기믹_2 EffectTimeBombDispelAttribute = "기믹-2"
	EffectTimeBombDispelAttribute_기믹_3 EffectTimeBombDispelAttribute = "기믹-3"
	EffectTimeBombDispelAttribute_기믹_4 EffectTimeBombDispelAttribute = "기믹-4"
	EffectTimeBombDispelAttribute_기믹_5 EffectTimeBombDispelAttribute = "기믹-5"
	EffectTimeBombDispelAttribute_던전보스_1 EffectTimeBombDispelAttribute = "던전보스-1"
	EffectTimeBombDispelAttribute_기믹_6 EffectTimeBombDispelAttribute = "기믹-6"
	EffectTimeBombDispelAttribute_기믹_7 EffectTimeBombDispelAttribute = "기믹-7"
	EffectTimeBombDispelAttribute_기믹_8 EffectTimeBombDispelAttribute = "기믹-8"
	EffectTimeBombDispelAttribute_기믹_9 EffectTimeBombDispelAttribute = "기믹-9"
	EffectTimeBombDispelAttribute_기믹_10 EffectTimeBombDispelAttribute = "기믹-10"
	EffectTimeBombDispelAttribute_중첩불가3 EffectTimeBombDispelAttribute = "중첩불가3"
)

func (t *EffectTimeBombDispelAttribute) UnmarshalText(text []byte) error {
	*t = EffectTimeBombDispelAttribute(string(text))
	return nil
}


// EffectDefenceBlock 子结构
type EffectDefenceBlock struct {
}

// EffectDashBlock 子结构
type EffectDashBlock struct {
}

// EffectDexterity 子结构
type EffectDexterity struct {
}

// EffectHelpRestoration 子结构
type EffectHelpRestoration struct {
}

// EffectGrade 子结构
type EffectGrade struct {
}

// EffectRechargeHeartCount 子结构
type EffectRechargeHeartCount struct {
	InstantHeartCount  int8 `bns:"instant-heart-count;min:-128;max:127;default:0" json:"instant-heart-count" xml:"instant-heart-count,attr"`
	HeartCount         int8 `bns:"heart-count;min:-128;max:127;default:0" json:"heart-count" xml:"heart-count,attr"`
}

// EffectSafetyArea 子结构
type EffectSafetyArea struct {
}

// EffectRechargeGuildBattleField 子结构
type EffectRechargeGuildBattleField struct {
	EnableDuration  string `bns:"enable-duration;min:-2147483647;default:0" json:"enable-duration" xml:"enable-duration,attr"`
}

// EffectEnableGuildBattleField 子结构
type EffectEnableGuildBattleField struct {
}

// EffectDebuffGuildBattleField 子结构
type EffectDebuffGuildBattleField struct {
	HpDiff     int32 `bns:"hp-diff;min:-2147483647;default:0" json:"hp-diff" xml:"hp-diff,attr"`
	HpPercent  int16 `bns:"hp-percent;min:-32768;max:32767;default:0" json:"hp-percent" xml:"hp-percent,attr"`
}

// EffectDuelInterference 子结构
type EffectDuelInterference struct {
}

// EffectBreakState 子结构
type EffectBreakState struct {
}

// EffectBreakGaugeBlock 子结构
type EffectBreakGaugeBlock struct {
}

// EffectModifyDamageSystematization 子结构
type EffectModifyDamageSystematization struct {
	Systematization  string `bns:"systematization;max:0" json:"systematization" xml:"systematization,attr"`
	DamageRate       int16 `bns:"damage-rate;min:-900;max:1000;default:0" json:"damage-rate" xml:"damage-rate,attr"`
}

// EffectDash 子结构
type EffectDash struct {
}

// EffectFallDamage 子结构
type EffectFallDamage struct {
}

// EffectAirdash 子结构
type EffectAirdash struct {
}

// EffectExhaustion 子结构
type EffectExhaustion struct {
}

// EffectReviveExceptRule 子结构
type EffectReviveExceptRule struct {
}

// EffectUseHeartCount 子结构
type EffectUseHeartCount struct {
}

// EffectItemAbility 子结构
type EffectItemAbility struct {
	AttackPowerEquipMin                       int32 `bns:"attack-power-equip-min;max:1000000;default:0" json:"attack-power-equip-min" xml:"attack-power-equip-min,attr"`
	AttackPowerEquipMax                       int32 `bns:"attack-power-equip-max;max:1000000;default:0" json:"attack-power-equip-max" xml:"attack-power-equip-max,attr"`
	DefendPowerEquipValue                     int16 `bns:"defend-power-equip-value;max:30000;default:0" json:"defend-power-equip-value" xml:"defend-power-equip-value,attr"`
	DefendResistPowerEquipValue               int16 `bns:"defend-resist-power-equip-value;max:30000;default:0" json:"defend-resist-power-equip-value" xml:"defend-resist-power-equip-value,attr"`
	AttackHitBasePercent                      int16 `bns:"attack-hit-base-percent;min:-1000;max:1000;default:0" json:"attack-hit-base-percent" xml:"attack-hit-base-percent,attr"`
	AttackHitValue                            int16 `bns:"attack-hit-value;min:-30000;max:30000;default:0" json:"attack-hit-value" xml:"attack-hit-value,attr"`
	AttackHitValueEquip                       int16 `bns:"attack-hit-value-equip;min:-30000;max:30000;default:0" json:"attack-hit-value-equip" xml:"attack-hit-value-equip,attr"`
	AttackPierceBasePercent                   int16 `bns:"attack-pierce-base-percent;max:1000;default:0" json:"attack-pierce-base-percent" xml:"attack-pierce-base-percent,attr"`
	AttackParryPiercePercent                  int16 `bns:"attack-parry-pierce-percent;max:1000;default:0" json:"attack-parry-pierce-percent" xml:"attack-parry-pierce-percent,attr"`
	AttackPierceValue                         int16 `bns:"attack-pierce-value;max:10000;default:0" json:"attack-pierce-value" xml:"attack-pierce-value,attr"`
	AttackPierceValueEquip                    int16 `bns:"attack-pierce-value-equip;max:10000;default:0" json:"attack-pierce-value-equip" xml:"attack-pierce-value-equip,attr"`
	AttackCriticalBasePercent                 int16 `bns:"attack-critical-base-percent;max:1000;default:0" json:"attack-critical-base-percent" xml:"attack-critical-base-percent,attr"`
	AttackCriticalDamagePercent               int16 `bns:"attack-critical-damage-percent;max:30000;default:0" json:"attack-critical-damage-percent" xml:"attack-critical-damage-percent,attr"`
	AttackCriticalValue                       int16 `bns:"attack-critical-value;max:30000;default:0" json:"attack-critical-value" xml:"attack-critical-value,attr"`
	AttackCriticalValueEquip                  int16 `bns:"attack-critical-value-equip;max:30000;default:0" json:"attack-critical-value-equip" xml:"attack-critical-value-equip,attr"`
	AttackCriticalDamageValue                 int16 `bns:"attack-critical-damage-value;max:30000;default:0" json:"attack-critical-damage-value" xml:"attack-critical-damage-value,attr"`
	AttackCriticalDamageValueEquip            int16 `bns:"attack-critical-damage-value-equip;max:30000;default:0" json:"attack-critical-damage-value-equip" xml:"attack-critical-damage-value-equip,attr"`
	DefendCriticalBasePercent                 int16 `bns:"defend-critical-base-percent;max:1000;default:0" json:"defend-critical-base-percent" xml:"defend-critical-base-percent,attr"`
	DefendCriticalDamagePercent               int16 `bns:"defend-critical-damage-percent;max:10000;default:0" json:"defend-critical-damage-percent" xml:"defend-critical-damage-percent,attr"`
	DefendCriticalValue                       int32 `bns:"defend-critical-value;max:300000;default:0" json:"defend-critical-value" xml:"defend-critical-value,attr"`
	DefendCriticalValueEquip                  int32 `bns:"defend-critical-value-equip;max:300000;default:0" json:"defend-critical-value-equip" xml:"defend-critical-value-equip,attr"`
	DefendDodgeBasePercent                    int16 `bns:"defend-dodge-base-percent;max:1000;default:0" json:"defend-dodge-base-percent" xml:"defend-dodge-base-percent,attr"`
	DefendDodgeValue                          int16 `bns:"defend-dodge-value;max:30000;default:0" json:"defend-dodge-value" xml:"defend-dodge-value,attr"`
	DefendDodgeValueEquip                     int16 `bns:"defend-dodge-value-equip;max:30000;default:0" json:"defend-dodge-value-equip" xml:"defend-dodge-value-equip,attr"`
	DefendParryBasePercent                    int16 `bns:"defend-parry-base-percent;max:1000;default:0" json:"defend-parry-base-percent" xml:"defend-parry-base-percent,attr"`
	DefendParryValue                          int16 `bns:"defend-parry-value;max:30000;default:0" json:"defend-parry-value" xml:"defend-parry-value,attr"`
	DefendParryValueEquip                     int16 `bns:"defend-parry-value-equip;max:30000;default:0" json:"defend-parry-value-equip" xml:"defend-parry-value-equip,attr"`
	AttackStiffDurationBasePercent            int16 `bns:"attack-stiff-duration-base-percent;min:-1000;max:10000;default:0" json:"attack-stiff-duration-base-percent" xml:"attack-stiff-duration-base-percent,attr"`
	AttackStiffDurationValue                  int16 `bns:"attack-stiff-duration-value;max:30000;default:0" json:"attack-stiff-duration-value" xml:"attack-stiff-duration-value,attr"`
	DefendStiffDurationBasePercent            int16 `bns:"defend-stiff-duration-base-percent;max:1000;default:0" json:"defend-stiff-duration-base-percent" xml:"defend-stiff-duration-base-percent,attr"`
	DefendStiffDurationValue                  int16 `bns:"defend-stiff-duration-value;max:30000;default:0" json:"defend-stiff-duration-value" xml:"defend-stiff-duration-value,attr"`
	CastDurationBasePercent                   int16 `bns:"cast-duration-base-percent;min:-10000;max:1000;default:0" json:"cast-duration-base-percent" xml:"cast-duration-base-percent,attr"`
	CastDurationValue                         int16 `bns:"cast-duration-value;max:30000;default:0" json:"cast-duration-value" xml:"cast-duration-value,attr"`
	DefendPhysicalDamageReducePercent         int16 `bns:"defend-physical-damage-reduce-percent;min:-10000;max:1000;default:0" json:"defend-physical-damage-reduce-percent" xml:"defend-physical-damage-reduce-percent,attr"`
	DefendForceDamageReducePercent            int16 `bns:"defend-force-damage-reduce-percent;min:-10000;max:1000;default:0" json:"defend-force-damage-reduce-percent" xml:"defend-force-damage-reduce-percent,attr"`
	AttackDamageModifyPercent                 int16 `bns:"attack-damage-modify-percent;min:-1000;max:10000;default:0" json:"attack-damage-modify-percent" xml:"attack-damage-modify-percent,attr"`
	AttackDamageModifyDiff                    int16 `bns:"attack-damage-modify-diff;min:-30000;max:30000;default:0" json:"attack-damage-modify-diff" xml:"attack-damage-modify-diff,attr"`
	DefendDamageModifyPercent                 int16 `bns:"defend-damage-modify-percent;min:-10000;max:1000;default:0" json:"defend-damage-modify-percent" xml:"defend-damage-modify-percent,attr"`
	DefendDamageModifyDiff                    int16 `bns:"defend-damage-modify-diff;min:-30000;max:30000;default:0" json:"defend-damage-modify-diff" xml:"defend-damage-modify-diff,attr"`
	MaxHp                                     int32 `bns:"max-hp;max:2000000000;default:0" json:"max-hp" xml:"max-hp,attr"`
	MaxHpEquip                                int32 `bns:"max-hp-equip;max:2000000000;default:0" json:"max-hp-equip" xml:"max-hp-equip,attr"`
	MaxGuardGauge                             int32 `bns:"max-guard-gauge;max:2000000000;default:0" json:"max-guard-gauge" xml:"max-guard-gauge,attr"`
	MaxGuardGaugeEquip                        int32 `bns:"max-guard-gauge-equip;max:2000000000;default:0" json:"max-guard-gauge-equip" xml:"max-guard-gauge-equip,attr"`
	HpRegen                                   int32 `bns:"hp-regen;max:2000000000;default:0" json:"hp-regen" xml:"hp-regen,attr"`
	HpRegenEquip                              int32 `bns:"hp-regen-equip;max:2000000000;default:0" json:"hp-regen-equip" xml:"hp-regen-equip,attr"`
	HpRegenCombat                             int32 `bns:"hp-regen-combat;max:2000000000;default:0" json:"hp-regen-combat" xml:"hp-regen-combat,attr"`
	HpRegenCombatEquip                        int32 `bns:"hp-regen-combat-equip;max:2000000000;default:0" json:"hp-regen-combat-equip" xml:"hp-regen-combat-equip,attr"`
	JobAbility1                               int32 `bns:"job-ability-1;max:100000;default:0" json:"job-ability-1" xml:"job-ability-1,attr"`
	JobAbility2                               int16 `bns:"job-ability-2;max:30000;default:0" json:"job-ability-2" xml:"job-ability-2,attr"`
	HealPowerBasePercent                      int16 `bns:"heal-power-base-percent;max:10000" json:"heal-power-base-percent" xml:"heal-power-base-percent,attr"`
	HealPowerValue                            int16 `bns:"heal-power-value;max:30000" json:"heal-power-value" xml:"heal-power-value,attr"`
	HealPowerDiff                             int32 `bns:"heal-power-diff;max:2000000000" json:"heal-power-diff" xml:"heal-power-diff,attr"`
	AoeDefendBasePercent                      int16 `bns:"aoe-defend-base-percent;max:10000" json:"aoe-defend-base-percent" xml:"aoe-defend-base-percent,attr"`
	AoeDefendPowerValue                       int16 `bns:"aoe-defend-power-value;max:30000" json:"aoe-defend-power-value" xml:"aoe-defend-power-value,attr"`
	AbnormalAttackBasePercent                 int16 `bns:"abnormal-attack-base-percent;max:10000;default:0" json:"abnormal-attack-base-percent" xml:"abnormal-attack-base-percent,attr"`
	AbnormalAttackPowerValue                  int32 `bns:"abnormal-attack-power-value;max:300000;default:0" json:"abnormal-attack-power-value" xml:"abnormal-attack-power-value,attr"`
	AbnormalAttackPowerValueEquip             int32 `bns:"abnormal-attack-power-value-equip;max:300000;default:0" json:"abnormal-attack-power-value-equip" xml:"abnormal-attack-power-value-equip,attr"`
	AbnormalDefendBasePercent                 int16 `bns:"abnormal-defend-base-percent;max:10000;default:0" json:"abnormal-defend-base-percent" xml:"abnormal-defend-base-percent,attr"`
	AbnormalDefendPowerValue                  int16 `bns:"abnormal-defend-power-value;max:30000;default:0" json:"abnormal-defend-power-value" xml:"abnormal-defend-power-value,attr"`
	RaceType1AttackDamageModifyPercent        int16 `bns:"race-type-1-attack-damage-modify-percent;max:10000;default:0" json:"race-type-1-attack-damage-modify-percent" xml:"race-type-1-attack-damage-modify-percent,attr"`
	RaceType2AttackDamageModifyPercent        int16 `bns:"race-type-2-attack-damage-modify-percent;max:10000;default:0" json:"race-type-2-attack-damage-modify-percent" xml:"race-type-2-attack-damage-modify-percent,attr"`
	RaceType3AttackDamageModifyPercent        int16 `bns:"race-type-3-attack-damage-modify-percent;max:10000;default:0" json:"race-type-3-attack-damage-modify-percent" xml:"race-type-3-attack-damage-modify-percent,attr"`
	RaceType4AttackDamageModifyPercent        int16 `bns:"race-type-4-attack-damage-modify-percent;max:10000;default:0" json:"race-type-4-attack-damage-modify-percent" xml:"race-type-4-attack-damage-modify-percent,attr"`
	RaceType5AttackDamageModifyPercent        int16 `bns:"race-type-5-attack-damage-modify-percent;max:10000;default:0" json:"race-type-5-attack-damage-modify-percent" xml:"race-type-5-attack-damage-modify-percent,attr"`
	RaceType6AttackDamageModifyPercent        int16 `bns:"race-type-6-attack-damage-modify-percent;max:10000;default:0" json:"race-type-6-attack-damage-modify-percent" xml:"race-type-6-attack-damage-modify-percent,attr"`
	RaceType7AttackDamageModifyPercent        int16 `bns:"race-type-7-attack-damage-modify-percent;max:10000;default:0" json:"race-type-7-attack-damage-modify-percent" xml:"race-type-7-attack-damage-modify-percent,attr"`
	RaceType1DefendDamageModifyPercent        int16 `bns:"race-type-1-defend-damage-modify-percent;max:10000;default:0" json:"race-type-1-defend-damage-modify-percent" xml:"race-type-1-defend-damage-modify-percent,attr"`
	RaceType2DefendDamageModifyPercent        int16 `bns:"race-type-2-defend-damage-modify-percent;max:10000;default:0" json:"race-type-2-defend-damage-modify-percent" xml:"race-type-2-defend-damage-modify-percent,attr"`
	RaceType3DefendDamageModifyPercent        int16 `bns:"race-type-3-defend-damage-modify-percent;max:10000;default:0" json:"race-type-3-defend-damage-modify-percent" xml:"race-type-3-defend-damage-modify-percent,attr"`
	RaceType4DefendDamageModifyPercent        int16 `bns:"race-type-4-defend-damage-modify-percent;max:10000;default:0" json:"race-type-4-defend-damage-modify-percent" xml:"race-type-4-defend-damage-modify-percent,attr"`
	RaceType5DefendDamageModifyPercent        int16 `bns:"race-type-5-defend-damage-modify-percent;max:10000;default:0" json:"race-type-5-defend-damage-modify-percent" xml:"race-type-5-defend-damage-modify-percent,attr"`
	RaceType6DefendDamageModifyPercent        int16 `bns:"race-type-6-defend-damage-modify-percent;max:10000;default:0" json:"race-type-6-defend-damage-modify-percent" xml:"race-type-6-defend-damage-modify-percent,attr"`
	RaceType7DefendDamageModifyPercent        int16 `bns:"race-type-7-defend-damage-modify-percent;max:10000;default:0" json:"race-type-7-defend-damage-modify-percent" xml:"race-type-7-defend-damage-modify-percent,attr"`
	AttributeType1AttackDamageModifyPercent   int16 `bns:"attribute-type-1-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-1-attack-damage-modify-percent" xml:"attribute-type-1-attack-damage-modify-percent,attr"`
	AttributeType2AttackDamageModifyPercent   int16 `bns:"attribute-type-2-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-2-attack-damage-modify-percent" xml:"attribute-type-2-attack-damage-modify-percent,attr"`
	AttributeType3AttackDamageModifyPercent   int16 `bns:"attribute-type-3-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-3-attack-damage-modify-percent" xml:"attribute-type-3-attack-damage-modify-percent,attr"`
	AttributeType4AttackDamageModifyPercent   int16 `bns:"attribute-type-4-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-4-attack-damage-modify-percent" xml:"attribute-type-4-attack-damage-modify-percent,attr"`
	AttributeType5AttackDamageModifyPercent   int16 `bns:"attribute-type-5-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-5-attack-damage-modify-percent" xml:"attribute-type-5-attack-damage-modify-percent,attr"`
	AttributeType6AttackDamageModifyPercent   int16 `bns:"attribute-type-6-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-6-attack-damage-modify-percent" xml:"attribute-type-6-attack-damage-modify-percent,attr"`
	AttributeType7AttackDamageModifyPercent   int16 `bns:"attribute-type-7-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-7-attack-damage-modify-percent" xml:"attribute-type-7-attack-damage-modify-percent,attr"`
	AttributeType8AttackDamageModifyPercent   int16 `bns:"attribute-type-8-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-8-attack-damage-modify-percent" xml:"attribute-type-8-attack-damage-modify-percent,attr"`
	AttributeType9AttackDamageModifyPercent   int16 `bns:"attribute-type-9-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-9-attack-damage-modify-percent" xml:"attribute-type-9-attack-damage-modify-percent,attr"`
	AttributeType10AttackDamageModifyPercent  int16 `bns:"attribute-type-10-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-10-attack-damage-modify-percent" xml:"attribute-type-10-attack-damage-modify-percent,attr"`
	AttributeType11AttackDamageModifyPercent  int16 `bns:"attribute-type-11-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-11-attack-damage-modify-percent" xml:"attribute-type-11-attack-damage-modify-percent,attr"`
	AttributeType12AttackDamageModifyPercent  int16 `bns:"attribute-type-12-attack-damage-modify-percent;max:10000;default:0" json:"attribute-type-12-attack-damage-modify-percent" xml:"attribute-type-12-attack-damage-modify-percent,attr"`
	AttributeType1DefendDamageModifyPercent   int16 `bns:"attribute-type-1-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-1-defend-damage-modify-percent" xml:"attribute-type-1-defend-damage-modify-percent,attr"`
	AttributeType2DefendDamageModifyPercent   int16 `bns:"attribute-type-2-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-2-defend-damage-modify-percent" xml:"attribute-type-2-defend-damage-modify-percent,attr"`
	AttributeType3DefendDamageModifyPercent   int16 `bns:"attribute-type-3-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-3-defend-damage-modify-percent" xml:"attribute-type-3-defend-damage-modify-percent,attr"`
	AttributeType4DefendDamageModifyPercent   int16 `bns:"attribute-type-4-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-4-defend-damage-modify-percent" xml:"attribute-type-4-defend-damage-modify-percent,attr"`
	AttributeType5DefendDamageModifyPercent   int16 `bns:"attribute-type-5-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-5-defend-damage-modify-percent" xml:"attribute-type-5-defend-damage-modify-percent,attr"`
	AttributeType6DefendDamageModifyPercent   int16 `bns:"attribute-type-6-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-6-defend-damage-modify-percent" xml:"attribute-type-6-defend-damage-modify-percent,attr"`
	AttributeType7DefendDamageModifyPercent   int16 `bns:"attribute-type-7-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-7-defend-damage-modify-percent" xml:"attribute-type-7-defend-damage-modify-percent,attr"`
	AttributeType8DefendDamageModifyPercent   int16 `bns:"attribute-type-8-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-8-defend-damage-modify-percent" xml:"attribute-type-8-defend-damage-modify-percent,attr"`
	AttributeType9DefendDamageModifyPercent   int16 `bns:"attribute-type-9-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-9-defend-damage-modify-percent" xml:"attribute-type-9-defend-damage-modify-percent,attr"`
	AttributeType10DefendDamageModifyPercent  int16 `bns:"attribute-type-10-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-10-defend-damage-modify-percent" xml:"attribute-type-10-defend-damage-modify-percent,attr"`
	AttributeType11DefendDamageModifyPercent  int16 `bns:"attribute-type-11-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-11-defend-damage-modify-percent" xml:"attribute-type-11-defend-damage-modify-percent,attr"`
	AttributeType12DefendDamageModifyPercent  int16 `bns:"attribute-type-12-defend-damage-modify-percent;max:10000;default:0" json:"attribute-type-12-defend-damage-modify-percent" xml:"attribute-type-12-defend-damage-modify-percent,attr"`
	HatePowerEquipValue                       int16 `bns:"hate-power-equip-value;max:30000;default:0" json:"hate-power-equip-value" xml:"hate-power-equip-value,attr"`
	AdditionalExpDiffByKill                   int16 `bns:"additional-exp-diff-by-kill;max:30000;default:0" json:"additional-exp-diff-by-kill" xml:"additional-exp-diff-by-kill,attr"`
	AdditionalExpPercentByKill                int16 `bns:"additional-exp-percent-by-kill;max:1000;default:0" json:"additional-exp-percent-by-kill" xml:"additional-exp-percent-by-kill,attr"`
	AttackConcentrateValue                    int16 `bns:"attack-concentrate-value;max:30000;default:0" json:"attack-concentrate-value" xml:"attack-concentrate-value,attr"`
	AttackConcentrateValueEquip               int16 `bns:"attack-concentrate-value-equip;max:30000;default:0" json:"attack-concentrate-value-equip" xml:"attack-concentrate-value-equip,attr"`
	DefendPerfectParryReducePercent           int16 `bns:"defend-perfect-parry-reduce-percent;max:30000;default:0" json:"defend-perfect-parry-reduce-percent" xml:"defend-perfect-parry-reduce-percent,attr"`
	DefendCounterReducePercent                int16 `bns:"defend-counter-reduce-percent;max:30000;default:0" json:"defend-counter-reduce-percent" xml:"defend-counter-reduce-percent,attr"`
	AttackAttributeValue                      int16 `bns:"attack-attribute-value;max:30000;default:0" json:"attack-attribute-value" xml:"attack-attribute-value,attr"`
	AttackAttributeValueEquip                 int16 `bns:"attack-attribute-value-equip;max:30000;default:0" json:"attack-attribute-value-equip" xml:"attack-attribute-value-equip,attr"`
	AttackAttributeBasePercent                int16 `bns:"attack-attribute-base-percent;max:10000;default:0" json:"attack-attribute-base-percent" xml:"attack-attribute-base-percent,attr"`
	PveBossLevelNpcAttackPowerEquipMin        int32 `bns:"pve-boss-level-npc-attack-power-equip-min;max:1000000;default:0" json:"pve-boss-level-npc-attack-power-equip-min" xml:"pve-boss-level-npc-attack-power-equip-min,attr"`
	PveBossLevelNpcAttackPowerEquipMax        int32 `bns:"pve-boss-level-npc-attack-power-equip-max;max:1000000;default:0" json:"pve-boss-level-npc-attack-power-equip-max" xml:"pve-boss-level-npc-attack-power-equip-max,attr"`
	PveBossLevelNpcDefendPowerEquipValue      int16 `bns:"pve-boss-level-npc-defend-power-equip-value;max:30000;default:0" json:"pve-boss-level-npc-defend-power-equip-value" xml:"pve-boss-level-npc-defend-power-equip-value,attr"`
	PvpAttackPowerEquipMin                    int32 `bns:"pvp-attack-power-equip-min;max:1000000;default:0" json:"pvp-attack-power-equip-min" xml:"pvp-attack-power-equip-min,attr"`
	PvpAttackPowerEquipMax                    int32 `bns:"pvp-attack-power-equip-max;max:1000000;default:0" json:"pvp-attack-power-equip-max" xml:"pvp-attack-power-equip-max,attr"`
	PvpDefendPowerEquipValue                  int16 `bns:"pvp-defend-power-equip-value;max:30000;default:0" json:"pvp-defend-power-equip-value" xml:"pvp-defend-power-equip-value,attr"`
	RAttackStiffDurationEquipValue            int16 `bns:"r-attack-stiff-duration-equip-value;max:30000;default:0" json:"r-attack-stiff-duration-equip-value" xml:"r-attack-stiff-duration-equip-value,attr"`
	RDefendStiffDurationEquipValue            int16 `bns:"r-defend-stiff-duration-equip-value;max:30000;default:0" json:"r-defend-stiff-duration-equip-value" xml:"r-defend-stiff-duration-equip-value,attr"`
	RAoeDefendPowerValueEquip                 int16 `bns:"r-aoe-defend-power-value-equip;max:30000;default:0" json:"r-aoe-defend-power-value-equip" xml:"r-aoe-defend-power-value-equip,attr"`
	RHealPowerEquipValue                      int16 `bns:"r-heal-power-equip-value;max:30000;default:0" json:"r-heal-power-equip-value" xml:"r-heal-power-equip-value,attr"`
	RDefendStrengthEquipValue                 int32 `bns:"r-defend-strength-equip-value;max:300000;default:0" json:"r-defend-strength-equip-value" xml:"r-defend-strength-equip-value,attr"`
	RAttackPreciseEquipValue                  int32 `bns:"r-attack-precise-equip-value;max:300000;default:0" json:"r-attack-precise-equip-value" xml:"r-attack-precise-equip-value,attr"`
	RAttackAoePierceValueEquip                int16 `bns:"r-attack-aoe-pierce-value-equip;max:30000;default:0" json:"r-attack-aoe-pierce-value-equip" xml:"r-attack-aoe-pierce-value-equip,attr"`
	RSupportPowerEquipValue                   int16 `bns:"r-support-power-equip-value;max:30000;default:0" json:"r-support-power-equip-value" xml:"r-support-power-equip-value,attr"`
	RHypermovePowerEquipValue                 int16 `bns:"r-hypermove-power-equip-value;max:30000;default:0" json:"r-hypermove-power-equip-value" xml:"r-hypermove-power-equip-value,attr"`
	DefendDifficultyTypeDamageReducePercent   int16 `bns:"defend-difficulty-type-damage-reduce-percent;max:1000;default:0" json:"defend-difficulty-type-damage-reduce-percent" xml:"defend-difficulty-type-damage-reduce-percent,attr"`
}

// EffectAchievementAbility 子结构
type EffectAchievementAbility struct {
	AttackPowerCreatureMin    int32 `bns:"attack-power-creature-min;max:1000000;default:0" json:"attack-power-creature-min" xml:"attack-power-creature-min,attr"`
	AttackPowerCreatureMax    int32 `bns:"attack-power-creature-max;max:1000000;default:0" json:"attack-power-creature-max" xml:"attack-power-creature-max,attr"`
	AttackHitValue            int16 `bns:"attack-hit-value;min:-30000;max:30000;default:0" json:"attack-hit-value" xml:"attack-hit-value,attr"`
	AttackPierceValue         int16 `bns:"attack-pierce-value;max:30000;default:0" json:"attack-pierce-value" xml:"attack-pierce-value,attr"`
	AttackDamageModifyDiff    int16 `bns:"attack-damage-modify-diff;min:-30000;max:30000;default:0" json:"attack-damage-modify-diff" xml:"attack-damage-modify-diff,attr"`
	MaxHp                     int32 `bns:"max-hp;max:2000000000;default:0" json:"max-hp" xml:"max-hp,attr"`
	DefendPowerCreatureValue  int16 `bns:"defend-power-creature-value;max:30000;default:0" json:"defend-power-creature-value" xml:"defend-power-creature-value,attr"`
	DefendDodgeValue          int16 `bns:"defend-dodge-value;max:30000;default:0" json:"defend-dodge-value" xml:"defend-dodge-value,attr"`
	DefendParryValue          int16 `bns:"defend-parry-value;max:30000;default:0" json:"defend-parry-value" xml:"defend-parry-value,attr"`
	DefendDamageModifyDiff    int16 `bns:"defend-damage-modify-diff;min:-30000;max:30000;default:0" json:"defend-damage-modify-diff" xml:"defend-damage-modify-diff,attr"`
}

// EffectCompletedAchievement 子结构
type EffectCompletedAchievement struct {
}

// EffectChangedProperty 子结构
type EffectChangedProperty struct {
}

// EffectOceanic 子结构
type EffectOceanic struct {
}

// EffectFallDeath 子结构
type EffectFallDeath struct {
}

// EffectAirKnockback 子结构
type EffectAirKnockback struct {
}

// EffectSetGhostType 子结构
type EffectSetGhostType struct {
}

// EffectDuelFighterChange 子结构
type EffectDuelFighterChange struct {
}

// EffectDuelFighterTimeLimit 子结构
type EffectDuelFighterTimeLimit struct {
}

// EffectMasteryStatEquip 子结构
type EffectMasteryStatEquip struct {
	ModifyAbilityForMastery         EffectMasteryStatEquipModifyAbilityForMastery `bns:"modify-ability-for-mastery;repeat:16;max:0;default:creature_field_none" json:"modify-ability-for-mastery" xml:"modify-ability-for-mastery,attr"`
	ModifyAbilityDiffForMastery     []int64 `bns:"modify-ability-diff-for-mastery;repeat:16;min:-9223372036854775807;max:9223372036854775807;default:0" json:"modify-ability-diff-for-mastery" xml:"modify-ability-diff-for-mastery,attr"`
	ModifyAbilityPercentForMastery  []int16 `bns:"modify-ability-percent-for-mastery;repeat:16;min:-32768;max:32767;default:0" json:"modify-ability-percent-for-mastery" xml:"modify-ability-percent-for-mastery,attr"`
}

// EffectMasteryStatEquipModifyAbilityForMastery 枚举类型定义
type EffectMasteryStatEquipModifyAbilityForMastery string

const (
	EffectMasteryStatEquipModifyAbilityForMastery_CREATURE_FIELD_NONE EffectMasteryStatEquipModifyAbilityForMastery = "creature_field_none"
	EffectMasteryStatEquipModifyAbilityForMastery_WORLD_ID EffectMasteryStatEquipModifyAbilityForMastery = "world-id"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE EffectMasteryStatEquipModifyAbilityForMastery = "race"
	EffectMasteryStatEquipModifyAbilityForMastery_SEX EffectMasteryStatEquipModifyAbilityForMastery = "sex"
	EffectMasteryStatEquipModifyAbilityForMastery_JOB EffectMasteryStatEquipModifyAbilityForMastery = "job"
	EffectMasteryStatEquipModifyAbilityForMastery_JOB_SPECIALIZATION EffectMasteryStatEquipModifyAbilityForMastery = "job-specialization"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE1 EffectMasteryStatEquipModifyAbilityForMastery = "appearance1"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE2 EffectMasteryStatEquipModifyAbilityForMastery = "appearance2"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE3 EffectMasteryStatEquipModifyAbilityForMastery = "appearance3"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE4 EffectMasteryStatEquipModifyAbilityForMastery = "appearance4"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE5 EffectMasteryStatEquipModifyAbilityForMastery = "appearance5"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE6 EffectMasteryStatEquipModifyAbilityForMastery = "appearance6"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE7 EffectMasteryStatEquipModifyAbilityForMastery = "appearance7"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE8 EffectMasteryStatEquipModifyAbilityForMastery = "appearance8"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE9 EffectMasteryStatEquipModifyAbilityForMastery = "appearance9"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE10 EffectMasteryStatEquipModifyAbilityForMastery = "appearance10"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE11 EffectMasteryStatEquipModifyAbilityForMastery = "appearance11"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE12 EffectMasteryStatEquipModifyAbilityForMastery = "appearance12"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE13 EffectMasteryStatEquipModifyAbilityForMastery = "appearance13"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE14 EffectMasteryStatEquipModifyAbilityForMastery = "appearance14"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE15 EffectMasteryStatEquipModifyAbilityForMastery = "appearance15"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE16 EffectMasteryStatEquipModifyAbilityForMastery = "appearance16"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE17 EffectMasteryStatEquipModifyAbilityForMastery = "appearance17"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE18 EffectMasteryStatEquipModifyAbilityForMastery = "appearance18"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE19 EffectMasteryStatEquipModifyAbilityForMastery = "appearance19"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE20 EffectMasteryStatEquipModifyAbilityForMastery = "appearance20"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE21 EffectMasteryStatEquipModifyAbilityForMastery = "appearance21"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE22 EffectMasteryStatEquipModifyAbilityForMastery = "appearance22"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE23 EffectMasteryStatEquipModifyAbilityForMastery = "appearance23"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE24 EffectMasteryStatEquipModifyAbilityForMastery = "appearance24"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE25 EffectMasteryStatEquipModifyAbilityForMastery = "appearance25"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE26 EffectMasteryStatEquipModifyAbilityForMastery = "appearance26"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE27 EffectMasteryStatEquipModifyAbilityForMastery = "appearance27"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE28 EffectMasteryStatEquipModifyAbilityForMastery = "appearance28"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE29 EffectMasteryStatEquipModifyAbilityForMastery = "appearance29"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE30 EffectMasteryStatEquipModifyAbilityForMastery = "appearance30"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE31 EffectMasteryStatEquipModifyAbilityForMastery = "appearance31"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE32 EffectMasteryStatEquipModifyAbilityForMastery = "appearance32"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE33 EffectMasteryStatEquipModifyAbilityForMastery = "appearance33"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE34 EffectMasteryStatEquipModifyAbilityForMastery = "appearance34"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE35 EffectMasteryStatEquipModifyAbilityForMastery = "appearance35"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE36 EffectMasteryStatEquipModifyAbilityForMastery = "appearance36"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE37 EffectMasteryStatEquipModifyAbilityForMastery = "appearance37"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE38 EffectMasteryStatEquipModifyAbilityForMastery = "appearance38"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE39 EffectMasteryStatEquipModifyAbilityForMastery = "appearance39"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE40 EffectMasteryStatEquipModifyAbilityForMastery = "appearance40"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE41 EffectMasteryStatEquipModifyAbilityForMastery = "appearance41"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE42 EffectMasteryStatEquipModifyAbilityForMastery = "appearance42"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE43 EffectMasteryStatEquipModifyAbilityForMastery = "appearance43"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE44 EffectMasteryStatEquipModifyAbilityForMastery = "appearance44"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE45 EffectMasteryStatEquipModifyAbilityForMastery = "appearance45"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE46 EffectMasteryStatEquipModifyAbilityForMastery = "appearance46"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE47 EffectMasteryStatEquipModifyAbilityForMastery = "appearance47"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE48 EffectMasteryStatEquipModifyAbilityForMastery = "appearance48"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE49 EffectMasteryStatEquipModifyAbilityForMastery = "appearance49"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE50 EffectMasteryStatEquipModifyAbilityForMastery = "appearance50"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE51 EffectMasteryStatEquipModifyAbilityForMastery = "appearance51"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE52 EffectMasteryStatEquipModifyAbilityForMastery = "appearance52"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE53 EffectMasteryStatEquipModifyAbilityForMastery = "appearance53"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE54 EffectMasteryStatEquipModifyAbilityForMastery = "appearance54"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE55 EffectMasteryStatEquipModifyAbilityForMastery = "appearance55"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE56 EffectMasteryStatEquipModifyAbilityForMastery = "appearance56"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE57 EffectMasteryStatEquipModifyAbilityForMastery = "appearance57"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE58 EffectMasteryStatEquipModifyAbilityForMastery = "appearance58"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE59 EffectMasteryStatEquipModifyAbilityForMastery = "appearance59"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE60 EffectMasteryStatEquipModifyAbilityForMastery = "appearance60"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE61 EffectMasteryStatEquipModifyAbilityForMastery = "appearance61"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE62 EffectMasteryStatEquipModifyAbilityForMastery = "appearance62"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE63 EffectMasteryStatEquipModifyAbilityForMastery = "appearance63"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE64 EffectMasteryStatEquipModifyAbilityForMastery = "appearance64"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE65 EffectMasteryStatEquipModifyAbilityForMastery = "appearance65"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE66 EffectMasteryStatEquipModifyAbilityForMastery = "appearance66"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE67 EffectMasteryStatEquipModifyAbilityForMastery = "appearance67"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE68 EffectMasteryStatEquipModifyAbilityForMastery = "appearance68"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE69 EffectMasteryStatEquipModifyAbilityForMastery = "appearance69"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE70 EffectMasteryStatEquipModifyAbilityForMastery = "appearance70"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE71 EffectMasteryStatEquipModifyAbilityForMastery = "appearance71"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE72 EffectMasteryStatEquipModifyAbilityForMastery = "appearance72"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE73 EffectMasteryStatEquipModifyAbilityForMastery = "appearance73"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE74 EffectMasteryStatEquipModifyAbilityForMastery = "appearance74"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE75 EffectMasteryStatEquipModifyAbilityForMastery = "appearance75"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE76 EffectMasteryStatEquipModifyAbilityForMastery = "appearance76"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE77 EffectMasteryStatEquipModifyAbilityForMastery = "appearance77"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE78 EffectMasteryStatEquipModifyAbilityForMastery = "appearance78"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE79 EffectMasteryStatEquipModifyAbilityForMastery = "appearance79"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE80 EffectMasteryStatEquipModifyAbilityForMastery = "appearance80"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE81 EffectMasteryStatEquipModifyAbilityForMastery = "appearance81"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE82 EffectMasteryStatEquipModifyAbilityForMastery = "appearance82"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE83 EffectMasteryStatEquipModifyAbilityForMastery = "appearance83"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE84 EffectMasteryStatEquipModifyAbilityForMastery = "appearance84"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE85 EffectMasteryStatEquipModifyAbilityForMastery = "appearance85"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE86 EffectMasteryStatEquipModifyAbilityForMastery = "appearance86"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE87 EffectMasteryStatEquipModifyAbilityForMastery = "appearance87"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE88 EffectMasteryStatEquipModifyAbilityForMastery = "appearance88"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE89 EffectMasteryStatEquipModifyAbilityForMastery = "appearance89"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE90 EffectMasteryStatEquipModifyAbilityForMastery = "appearance90"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE91 EffectMasteryStatEquipModifyAbilityForMastery = "appearance91"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE92 EffectMasteryStatEquipModifyAbilityForMastery = "appearance92"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE93 EffectMasteryStatEquipModifyAbilityForMastery = "appearance93"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE94 EffectMasteryStatEquipModifyAbilityForMastery = "appearance94"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE95 EffectMasteryStatEquipModifyAbilityForMastery = "appearance95"
	EffectMasteryStatEquipModifyAbilityForMastery_APPEARANCE96 EffectMasteryStatEquipModifyAbilityForMastery = "appearance96"
	EffectMasteryStatEquipModifyAbilityForMastery_NAME EffectMasteryStatEquipModifyAbilityForMastery = "name"
	EffectMasteryStatEquipModifyAbilityForMastery_GEO_ZONE EffectMasteryStatEquipModifyAbilityForMastery = "geo-zone"
	EffectMasteryStatEquipModifyAbilityForMastery_X EffectMasteryStatEquipModifyAbilityForMastery = "x"
	EffectMasteryStatEquipModifyAbilityForMastery_Y EffectMasteryStatEquipModifyAbilityForMastery = "y"
	EffectMasteryStatEquipModifyAbilityForMastery_Z EffectMasteryStatEquipModifyAbilityForMastery = "z"
	EffectMasteryStatEquipModifyAbilityForMastery_YAW EffectMasteryStatEquipModifyAbilityForMastery = "yaw"
	EffectMasteryStatEquipModifyAbilityForMastery_LEVEL EffectMasteryStatEquipModifyAbilityForMastery = "level"
	EffectMasteryStatEquipModifyAbilityForMastery_EXP EffectMasteryStatEquipModifyAbilityForMastery = "exp"
	EffectMasteryStatEquipModifyAbilityForMastery_MASTERY_LEVEL EffectMasteryStatEquipModifyAbilityForMastery = "mastery-level"
	EffectMasteryStatEquipModifyAbilityForMastery_MASTERY_EXP EffectMasteryStatEquipModifyAbilityForMastery = "mastery-exp"
	EffectMasteryStatEquipModifyAbilityForMastery_HP EffectMasteryStatEquipModifyAbilityForMastery = "hp"
	EffectMasteryStatEquipModifyAbilityForMastery_GUARD_GAUGE EffectMasteryStatEquipModifyAbilityForMastery = "guard-gauge"
	EffectMasteryStatEquipModifyAbilityForMastery_MONEY EffectMasteryStatEquipModifyAbilityForMastery = "money"
	EffectMasteryStatEquipModifyAbilityForMastery_MONEY_DIFF EffectMasteryStatEquipModifyAbilityForMastery = "money-diff"
	EffectMasteryStatEquipModifyAbilityForMastery_FACTION EffectMasteryStatEquipModifyAbilityForMastery = "faction"
	EffectMasteryStatEquipModifyAbilityForMastery_FACTION2 EffectMasteryStatEquipModifyAbilityForMastery = "faction2"
	EffectMasteryStatEquipModifyAbilityForMastery_GUILD_ID EffectMasteryStatEquipModifyAbilityForMastery = "guild-id"
	EffectMasteryStatEquipModifyAbilityForMastery_ACTIVATED_FACTION EffectMasteryStatEquipModifyAbilityForMastery = "activated-faction"
	EffectMasteryStatEquipModifyAbilityForMastery_FACTION_REPUTATION EffectMasteryStatEquipModifyAbilityForMastery = "faction-reputation"
	EffectMasteryStatEquipModifyAbilityForMastery_ACHIEVEMENT_ID EffectMasteryStatEquipModifyAbilityForMastery = "achievement-id"
	EffectMasteryStatEquipModifyAbilityForMastery_ACHIEVEMENT_STEP EffectMasteryStatEquipModifyAbilityForMastery = "achievement-step"
	EffectMasteryStatEquipModifyAbilityForMastery_ABILITY_ACHIEVEMENT_ID EffectMasteryStatEquipModifyAbilityForMastery = "ability-achievement-id"
	EffectMasteryStatEquipModifyAbilityForMastery_ABILITY_ACHIEVEMENT_STEP EffectMasteryStatEquipModifyAbilityForMastery = "ability-achievement-step"
	EffectMasteryStatEquipModifyAbilityForMastery_SP EffectMasteryStatEquipModifyAbilityForMastery = "sp"
	EffectMasteryStatEquipModifyAbilityForMastery_SP2 EffectMasteryStatEquipModifyAbilityForMastery = "sp2"
	EffectMasteryStatEquipModifyAbilityForMastery_STANCE EffectMasteryStatEquipModifyAbilityForMastery = "stance"
	EffectMasteryStatEquipModifyAbilityForMastery_LINK_TARGET EffectMasteryStatEquipModifyAbilityForMastery = "link-target"
	EffectMasteryStatEquipModifyAbilityForMastery_LINK_TYPE EffectMasteryStatEquipModifyAbilityForMastery = "link-type"
	EffectMasteryStatEquipModifyAbilityForMastery_LINK_STATE EffectMasteryStatEquipModifyAbilityForMastery = "link-state"
	EffectMasteryStatEquipModifyAbilityForMastery_LINK_STAGE EffectMasteryStatEquipModifyAbilityForMastery = "link-stage"
	EffectMasteryStatEquipModifyAbilityForMastery_TARGET EffectMasteryStatEquipModifyAbilityForMastery = "target"
	EffectMasteryStatEquipModifyAbilityForMastery_ACTION_TYPE EffectMasteryStatEquipModifyAbilityForMastery = "action-type"
	EffectMasteryStatEquipModifyAbilityForMastery_ACTION_TARGET EffectMasteryStatEquipModifyAbilityForMastery = "action-target"
	EffectMasteryStatEquipModifyAbilityForMastery_ADDITIONAL_HP EffectMasteryStatEquipModifyAbilityForMastery = "additional-hp"
	EffectMasteryStatEquipModifyAbilityForMastery_ADDITIONAL_HP2 EffectMasteryStatEquipModifyAbilityForMastery = "additional-hp2"
	EffectMasteryStatEquipModifyAbilityForMastery_ADDITIONAL_HP3 EffectMasteryStatEquipModifyAbilityForMastery = "additional-hp3"
	EffectMasteryStatEquipModifyAbilityForMastery_EFFECT_ATTRIBUTE EffectMasteryStatEquipModifyAbilityForMastery = "effect-attribute"
	EffectMasteryStatEquipModifyAbilityForMastery_EFFECT_ATTRIBUTE_2 EffectMasteryStatEquipModifyAbilityForMastery = "effect-attribute-2"
	EffectMasteryStatEquipModifyAbilityForMastery_EFFECT_ATTRIBUTE_3 EffectMasteryStatEquipModifyAbilityForMastery = "effect-attribute-3"
	EffectMasteryStatEquipModifyAbilityForMastery_IMMUNE_EFFECT_ATTRIBUTE EffectMasteryStatEquipModifyAbilityForMastery = "immune-effect-attribute"
	EffectMasteryStatEquipModifyAbilityForMastery_IMMUNE_EFFECT_ATTRIBUTE_2 EffectMasteryStatEquipModifyAbilityForMastery = "immune-effect-attribute-2"
	EffectMasteryStatEquipModifyAbilityForMastery_IMMUNE_EFFECT_ATTRIBUTE_3 EffectMasteryStatEquipModifyAbilityForMastery = "immune-effect-attribute-3"
	EffectMasteryStatEquipModifyAbilityForMastery_EFFECT_FLAG EffectMasteryStatEquipModifyAbilityForMastery = "effect-flag"
	EffectMasteryStatEquipModifyAbilityForMastery_EFFECT_FLAG_2 EffectMasteryStatEquipModifyAbilityForMastery = "effect-flag-2"
	EffectMasteryStatEquipModifyAbilityForMastery_EFFECT_FLAG_3 EffectMasteryStatEquipModifyAbilityForMastery = "effect-flag-3"
	EffectMasteryStatEquipModifyAbilityForMastery_EFFECT_FLAG_4 EffectMasteryStatEquipModifyAbilityForMastery = "effect-flag-4"
	EffectMasteryStatEquipModifyAbilityForMastery_FIELD_ITEM EffectMasteryStatEquipModifyAbilityForMastery = "field-item"
	EffectMasteryStatEquipModifyAbilityForMastery_SUMMONED EffectMasteryStatEquipModifyAbilityForMastery = "summoned"
	EffectMasteryStatEquipModifyAbilityForMastery_CONVOY_ID EffectMasteryStatEquipModifyAbilityForMastery = "convoy-id"
	EffectMasteryStatEquipModifyAbilityForMastery_TOP_CONTRIBUTION_GROUP_ID EffectMasteryStatEquipModifyAbilityForMastery = "top-contribution-group-id"
	EffectMasteryStatEquipModifyAbilityForMastery_INVENTORY_SIZE EffectMasteryStatEquipModifyAbilityForMastery = "inventory-size"
	EffectMasteryStatEquipModifyAbilityForMastery_DEPOSITORY_SIZE EffectMasteryStatEquipModifyAbilityForMastery = "depository-size"
	EffectMasteryStatEquipModifyAbilityForMastery_DEPOSITORY_2_SIZE EffectMasteryStatEquipModifyAbilityForMastery = "depository-2-size"
	EffectMasteryStatEquipModifyAbilityForMastery_WARDROBE_SIZE EffectMasteryStatEquipModifyAbilityForMastery = "wardrobe-size"
	EffectMasteryStatEquipModifyAbilityForMastery_PREMIUM_DEPOSITORY_SIZE EffectMasteryStatEquipModifyAbilityForMastery = "premium-depository-size"
	EffectMasteryStatEquipModifyAbilityForMastery_BUILDER_RIGHT EffectMasteryStatEquipModifyAbilityForMastery = "builder-right"
	EffectMasteryStatEquipModifyAbilityForMastery_SURVEY EffectMasteryStatEquipModifyAbilityForMastery = "survey"
	EffectMasteryStatEquipModifyAbilityForMastery_STYLE_SCORE EffectMasteryStatEquipModifyAbilityForMastery = "style-score"
	EffectMasteryStatEquipModifyAbilityForMastery_IMMUNE_BREAKER_ATTRIBUTE EffectMasteryStatEquipModifyAbilityForMastery = "immune-breaker-attribute"
	EffectMasteryStatEquipModifyAbilityForMastery_IMMUNE_BREAKER_COUNT EffectMasteryStatEquipModifyAbilityForMastery = "immune-breaker-count"
	EffectMasteryStatEquipModifyAbilityForMastery_FACTION_SCORE EffectMasteryStatEquipModifyAbilityForMastery = "faction-score"
	EffectMasteryStatEquipModifyAbilityForMastery_FACTION_KILLED_COUNT EffectMasteryStatEquipModifyAbilityForMastery = "faction-killed-count"
	EffectMasteryStatEquipModifyAbilityForMastery_COMBAT_SIDE EffectMasteryStatEquipModifyAbilityForMastery = "combat-side"
	EffectMasteryStatEquipModifyAbilityForMastery_DUEL_POINT EffectMasteryStatEquipModifyAbilityForMastery = "duel-point"
	EffectMasteryStatEquipModifyAbilityForMastery_PARTY_BATTLE_POINT EffectMasteryStatEquipModifyAbilityForMastery = "party-battle-point"
	EffectMasteryStatEquipModifyAbilityForMastery_FIELD_PLAY_POINT EffectMasteryStatEquipModifyAbilityForMastery = "field-play-point"
	EffectMasteryStatEquipModifyAbilityForMastery_LIFE_CONTENTS_POINT EffectMasteryStatEquipModifyAbilityForMastery = "life-contents-point"
	EffectMasteryStatEquipModifyAbilityForMastery_DUEL_GRADE EffectMasteryStatEquipModifyAbilityForMastery = "duel-grade"
	EffectMasteryStatEquipModifyAbilityForMastery_DUEL_GRADE_TYPE EffectMasteryStatEquipModifyAbilityForMastery = "duel-grade-type"
	EffectMasteryStatEquipModifyAbilityForMastery_DEAD EffectMasteryStatEquipModifyAbilityForMastery = "dead"
	EffectMasteryStatEquipModifyAbilityForMastery_GM_MODE EffectMasteryStatEquipModifyAbilityForMastery = "gm-mode"
	EffectMasteryStatEquipModifyAbilityForMastery_GRADE_LEVEL EffectMasteryStatEquipModifyAbilityForMastery = "grade-level"
	EffectMasteryStatEquipModifyAbilityForMastery_GRADE_BROADCAST_BENEFIT_1 EffectMasteryStatEquipModifyAbilityForMastery = "grade-broadcast-benefit-1"
	EffectMasteryStatEquipModifyAbilityForMastery_GRADE_BROADCAST_BENEFIT_2 EffectMasteryStatEquipModifyAbilityForMastery = "grade-broadcast-benefit-2"
	EffectMasteryStatEquipModifyAbilityForMastery_GRADE_BROADCAST_BENEFIT_3 EffectMasteryStatEquipModifyAbilityForMastery = "grade-broadcast-benefit-3"
	EffectMasteryStatEquipModifyAbilityForMastery_GRADE_BROADCAST_BENEFIT_4 EffectMasteryStatEquipModifyAbilityForMastery = "grade-broadcast-benefit-4"
	EffectMasteryStatEquipModifyAbilityForMastery_GRADE_BROADCAST_BENEFIT_5 EffectMasteryStatEquipModifyAbilityForMastery = "grade-broadcast-benefit-5"
	EffectMasteryStatEquipModifyAbilityForMastery_GRADE_BROADCAST_BENEFIT_6 EffectMasteryStatEquipModifyAbilityForMastery = "grade-broadcast-benefit-6"
	EffectMasteryStatEquipModifyAbilityForMastery_GRADE_BROADCAST_BENEFIT_7 EffectMasteryStatEquipModifyAbilityForMastery = "grade-broadcast-benefit-7"
	EffectMasteryStatEquipModifyAbilityForMastery_GRADE_BROADCAST_BENEFIT_8 EffectMasteryStatEquipModifyAbilityForMastery = "grade-broadcast-benefit-8"
	EffectMasteryStatEquipModifyAbilityForMastery_LOGOUT_TIME EffectMasteryStatEquipModifyAbilityForMastery = "logout-time"
	EffectMasteryStatEquipModifyAbilityForMastery_INSTANT_HEART_COUNT EffectMasteryStatEquipModifyAbilityForMastery = "instant-heart-count"
	EffectMasteryStatEquipModifyAbilityForMastery_HEART_COUNT EffectMasteryStatEquipModifyAbilityForMastery = "heart-count"
	EffectMasteryStatEquipModifyAbilityForMastery_SKILL_SCORE EffectMasteryStatEquipModifyAbilityForMastery = "skill-score"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_1 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-1"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_2 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-2"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_3 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-3"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_4 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-4"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_5 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-5"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_6 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-6"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_7 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-7"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_8 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-8"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_9 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-9"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_10 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-10"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_11 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-11"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_12 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-12"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_13 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-13"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_14 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-14"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_15 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-15"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_16 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-16"
	EffectMasteryStatEquipModifyAbilityForMastery_BOUND_RAID_DUNGEON_ID_17 EffectMasteryStatEquipModifyAbilityForMastery = "bound-raid-dungeon-id-17"
	EffectMasteryStatEquipModifyAbilityForMastery_BOSS_SECOND_GAUGE EffectMasteryStatEquipModifyAbilityForMastery = "boss-second-gauge"
	EffectMasteryStatEquipModifyAbilityForMastery_ACCUMULATED_DAMAGE_SLOT_TAO EffectMasteryStatEquipModifyAbilityForMastery = "accumulated-damage-slot-tao"
	EffectMasteryStatEquipModifyAbilityForMastery_ACCUMULATED_DAMAGE_SLOT_1 EffectMasteryStatEquipModifyAbilityForMastery = "accumulated-damage-slot-1"
	EffectMasteryStatEquipModifyAbilityForMastery_ACCUMULATED_DAMAGE_SLOT_2 EffectMasteryStatEquipModifyAbilityForMastery = "accumulated-damage-slot-2"
	EffectMasteryStatEquipModifyAbilityForMastery_ACCUMULATED_DAMAGE_SLOT_3 EffectMasteryStatEquipModifyAbilityForMastery = "accumulated-damage-slot-3"
	EffectMasteryStatEquipModifyAbilityForMastery_SKILL_SKIN_ID EffectMasteryStatEquipModifyAbilityForMastery = "skill-skin-id"
	EffectMasteryStatEquipModifyAbilityForMastery_PVP_MODE_COOLTIME EffectMasteryStatEquipModifyAbilityForMastery = "pvp-mode-cooltime"
	EffectMasteryStatEquipModifyAbilityForMastery_GHOST_TYPE EffectMasteryStatEquipModifyAbilityForMastery = "ghost-type"
	EffectMasteryStatEquipModifyAbilityForMastery_CHALLENGE_PARTY_ID EffectMasteryStatEquipModifyAbilityForMastery = "challenge-party-id"
	EffectMasteryStatEquipModifyAbilityForMastery_CHALLENGE_PARTY_OUT_TIME EffectMasteryStatEquipModifyAbilityForMastery = "challenge-party-out-time"
	EffectMasteryStatEquipModifyAbilityForMastery_ACQUIRED_SKILL_BUILD_UP_POINT EffectMasteryStatEquipModifyAbilityForMastery = "acquired-skill-build-up-point"
	EffectMasteryStatEquipModifyAbilityForMastery_USABLE_SKILL_BUILD_UP_POINT EffectMasteryStatEquipModifyAbilityForMastery = "usable-skill-build-up-point"
	EffectMasteryStatEquipModifyAbilityForMastery_JOB_STYLE EffectMasteryStatEquipModifyAbilityForMastery = "job-style"
	EffectMasteryStatEquipModifyAbilityForMastery_ACCOUNT_EXP_TO_ADD EffectMasteryStatEquipModifyAbilityForMastery = "account-exp-to-add"
	EffectMasteryStatEquipModifyAbilityForMastery_ACCOUNT_EXP_ADDED EffectMasteryStatEquipModifyAbilityForMastery = "account-exp-added"
	EffectMasteryStatEquipModifyAbilityForMastery_ACCOUNT_EXP_ADDED_TIME EffectMasteryStatEquipModifyAbilityForMastery = "account-exp-added-time"
	EffectMasteryStatEquipModifyAbilityForMastery_ACCOUNT_EXP_BY_PC EffectMasteryStatEquipModifyAbilityForMastery = "account-exp-by-pc"
	EffectMasteryStatEquipModifyAbilityForMastery_ACCOUNT_LEVEL EffectMasteryStatEquipModifyAbilityForMastery = "account-level"
	EffectMasteryStatEquipModifyAbilityForMastery_ACCOUNT_EXP EffectMasteryStatEquipModifyAbilityForMastery = "account-exp"
	EffectMasteryStatEquipModifyAbilityForMastery_ACCOUNT_EXP_QUOTA_PER_DAY EffectMasteryStatEquipModifyAbilityForMastery = "account-exp-quota-per-day"
	EffectMasteryStatEquipModifyAbilityForMastery_ACCOUNT_EXP_LAST_UPDATE_TIME EffectMasteryStatEquipModifyAbilityForMastery = "account-exp-last-update-time"
	EffectMasteryStatEquipModifyAbilityForMastery_ACTIVATED_BADGE_PAGE EffectMasteryStatEquipModifyAbilityForMastery = "activated-badge-page"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BADGE_GEAR_SCORE EffectMasteryStatEquipModifyAbilityForMastery = "equip-badge-gear-score"
	EffectMasteryStatEquipModifyAbilityForMastery_COMBAT_MODE EffectMasteryStatEquipModifyAbilityForMastery = "combat-mode"
	EffectMasteryStatEquipModifyAbilityForMastery_FALLING EffectMasteryStatEquipModifyAbilityForMastery = "falling"
	EffectMasteryStatEquipModifyAbilityForMastery_CONVOY EffectMasteryStatEquipModifyAbilityForMastery = "convoy"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACKABLE EffectMasteryStatEquipModifyAbilityForMastery = "attackable"
	EffectMasteryStatEquipModifyAbilityForMastery_CASTING EffectMasteryStatEquipModifyAbilityForMastery = "casting"
	EffectMasteryStatEquipModifyAbilityForMastery_IMMUNE_BREAKER_DISABLE EffectMasteryStatEquipModifyAbilityForMastery = "immune-breaker-disable"
	EffectMasteryStatEquipModifyAbilityForMastery_NPC_INTERACTIVE EffectMasteryStatEquipModifyAbilityForMastery = "npc-interactive"
	EffectMasteryStatEquipModifyAbilityForMastery_NPC_TALKABLE EffectMasteryStatEquipModifyAbilityForMastery = "npc-talkable"
	EffectMasteryStatEquipModifyAbilityForMastery_SPECIAL_SKILL_GAUGE_FULL EffectMasteryStatEquipModifyAbilityForMastery = "special-skill-gauge-full"
	EffectMasteryStatEquipModifyAbilityForMastery_PVP_MODE EffectMasteryStatEquipModifyAbilityForMastery = "pvp-mode"
	EffectMasteryStatEquipModifyAbilityForMastery_BREAK_STATE EffectMasteryStatEquipModifyAbilityForMastery = "break-state"
	EffectMasteryStatEquipModifyAbilityForMastery_BREAK_GAUGE_BLOCK_STATE EffectMasteryStatEquipModifyAbilityForMastery = "break-gauge-block-state"
	EffectMasteryStatEquipModifyAbilityForMastery_PUBLIC_RESERVE_5 EffectMasteryStatEquipModifyAbilityForMastery = "public-reserve-5"
	EffectMasteryStatEquipModifyAbilityForMastery_PUBLIC_RESERVE_6 EffectMasteryStatEquipModifyAbilityForMastery = "public-reserve-6"
	EffectMasteryStatEquipModifyAbilityForMastery_PUBLIC_RESERVE_7 EffectMasteryStatEquipModifyAbilityForMastery = "public-reserve-7"
	EffectMasteryStatEquipModifyAbilityForMastery_PUBLIC_RESERVE_8 EffectMasteryStatEquipModifyAbilityForMastery = "public-reserve-8"
	EffectMasteryStatEquipModifyAbilityForMastery_DETECT_HIDING EffectMasteryStatEquipModifyAbilityForMastery = "detect-hiding"
	EffectMasteryStatEquipModifyAbilityForMastery_GUILD_INVITATION_REFUSAL EffectMasteryStatEquipModifyAbilityForMastery = "guild-invitation-refusal"
	EffectMasteryStatEquipModifyAbilityForMastery_PVP_SAFE_AREA EffectMasteryStatEquipModifyAbilityForMastery = "pvp-safe-area"
	EffectMasteryStatEquipModifyAbilityForMastery_ZONE_MOVE_STATE EffectMasteryStatEquipModifyAbilityForMastery = "zone-move-state"
	EffectMasteryStatEquipModifyAbilityForMastery_PRIVATE_RESERVE_5 EffectMasteryStatEquipModifyAbilityForMastery = "private-reserve-5"
	EffectMasteryStatEquipModifyAbilityForMastery_PRIVATE_RESERVE_6 EffectMasteryStatEquipModifyAbilityForMastery = "private-reserve-6"
	EffectMasteryStatEquipModifyAbilityForMastery_PRIVATE_RESERVE_7 EffectMasteryStatEquipModifyAbilityForMastery = "private-reserve-7"
	EffectMasteryStatEquipModifyAbilityForMastery_PRIVATE_RESERVE_8 EffectMasteryStatEquipModifyAbilityForMastery = "private-reserve-8"
	EffectMasteryStatEquipModifyAbilityForMastery_SLATE_PAGE EffectMasteryStatEquipModifyAbilityForMastery = "slate-page"
	EffectMasteryStatEquipModifyAbilityForMastery_GUILD_POINT EffectMasteryStatEquipModifyAbilityForMastery = "guild-point"
	EffectMasteryStatEquipModifyAbilityForMastery_ACTIVATED_VEHICLE_ID EffectMasteryStatEquipModifyAbilityForMastery = "activated-vehicle-id"
	EffectMasteryStatEquipModifyAbilityForMastery_BREAK_GAUGE EffectMasteryStatEquipModifyAbilityForMastery = "break-gauge"
	EffectMasteryStatEquipModifyAbilityForMastery_BREAK_STATE_COUNT EffectMasteryStatEquipModifyAbilityForMastery = "break-state-count"
	EffectMasteryStatEquipModifyAbilityForMastery_PERSONAL_RAID_DUNGEON_1_PROGRESS_STEP EffectMasteryStatEquipModifyAbilityForMastery = "personal-raid-dungeon-1-progress-step"
	EffectMasteryStatEquipModifyAbilityForMastery_PERSONAL_RAID_DUNGEON_1_EXPIRATION_TIME EffectMasteryStatEquipModifyAbilityForMastery = "personal-raid-dungeon-1-expiration-time"
	EffectMasteryStatEquipModifyAbilityForMastery_PERSONAL_RAID_DUNGEON_2_PROGRESS_STEP EffectMasteryStatEquipModifyAbilityForMastery = "personal-raid-dungeon-2-progress-step"
	EffectMasteryStatEquipModifyAbilityForMastery_PERSONAL_RAID_DUNGEON_2_EXPIRATION_TIME EffectMasteryStatEquipModifyAbilityForMastery = "personal-raid-dungeon-2-expiration-time"
	EffectMasteryStatEquipModifyAbilityForMastery_PERSONAL_RAID_DUNGEON_3_PROGRESS_STEP EffectMasteryStatEquipModifyAbilityForMastery = "personal-raid-dungeon-3-progress-step"
	EffectMasteryStatEquipModifyAbilityForMastery_PERSONAL_RAID_DUNGEON_3_EXPIRATION_TIME EffectMasteryStatEquipModifyAbilityForMastery = "personal-raid-dungeon-3-expiration-time"
	EffectMasteryStatEquipModifyAbilityForMastery_LOGIN_RESET_TIME EffectMasteryStatEquipModifyAbilityForMastery = "login-reset-time"
	EffectMasteryStatEquipModifyAbilityForMastery_ACTIVATED_GLYPH_PAGE EffectMasteryStatEquipModifyAbilityForMastery = "activated-glyph-page"
	EffectMasteryStatEquipModifyAbilityForMastery_ACTIVATED_CARD_COLLECTION_PAGE EffectMasteryStatEquipModifyAbilityForMastery = "activated-card-collection-page"
	EffectMasteryStatEquipModifyAbilityForMastery_BLUE_VIRTUAL_CURRENCY_QUOTA EffectMasteryStatEquipModifyAbilityForMastery = "blue-virtual-currency-quota"
	EffectMasteryStatEquipModifyAbilityForMastery_BLUE_VIRTUAL_CURRENCY_QUOTA_UPDATE_TIME EffectMasteryStatEquipModifyAbilityForMastery = "blue-virtual-currency-quota-update-time"
	EffectMasteryStatEquipModifyAbilityForMastery_BLUE_VIRTUAL_CURRENCY_ADDITIONAL_QUOTA EffectMasteryStatEquipModifyAbilityForMastery = "blue-virtual-currency-additional-quota"
	EffectMasteryStatEquipModifyAbilityForMastery_ACTIVATED_RELIC_PAGE EffectMasteryStatEquipModifyAbilityForMastery = "activated-relic-page"
	EffectMasteryStatEquipModifyAbilityForMastery_COMBAT_POWER EffectMasteryStatEquipModifyAbilityForMastery = "combat-power"
	EffectMasteryStatEquipModifyAbilityForMastery_MAX_COMBAT_POWER_VERSION EffectMasteryStatEquipModifyAbilityForMastery = "max-combat-power-version"
	EffectMasteryStatEquipModifyAbilityForMastery_MAX_COMBAT_POWER EffectMasteryStatEquipModifyAbilityForMastery = "max-combat-power"
	EffectMasteryStatEquipModifyAbilityForMastery_LEVEL_UP_REWARD EffectMasteryStatEquipModifyAbilityForMastery = "level-up-reward"
	EffectMasteryStatEquipModifyAbilityForMastery_MAX_HP EffectMasteryStatEquipModifyAbilityForMastery = "max-hp"
	EffectMasteryStatEquipModifyAbilityForMastery_MAX_HP_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "max-hp-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_MAX_GUARD_GAUGE EffectMasteryStatEquipModifyAbilityForMastery = "max-guard-gauge"
	EffectMasteryStatEquipModifyAbilityForMastery_MAX_GUARD_GAUGE_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "max-guard-gauge-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_MAX_SP EffectMasteryStatEquipModifyAbilityForMastery = "max-sp"
	EffectMasteryStatEquipModifyAbilityForMastery_MAX_SP2 EffectMasteryStatEquipModifyAbilityForMastery = "max-sp2"
	EffectMasteryStatEquipModifyAbilityForMastery_SPEED EffectMasteryStatEquipModifyAbilityForMastery = "speed"
	EffectMasteryStatEquipModifyAbilityForMastery_VEHICLE_SPEED EffectMasteryStatEquipModifyAbilityForMastery = "vehicle-speed"
	EffectMasteryStatEquipModifyAbilityForMastery_MODIFY_CAST_SPEED_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "modify-cast-speed-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_HP_REGEN EffectMasteryStatEquipModifyAbilityForMastery = "hp-regen"
	EffectMasteryStatEquipModifyAbilityForMastery_HP_REGEN_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "hp-regen-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_HP_REGEN_COMBAT EffectMasteryStatEquipModifyAbilityForMastery = "hp-regen-combat"
	EffectMasteryStatEquipModifyAbilityForMastery_HP_REGEN_COMBAT_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "hp-regen-combat-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_HIT_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attack-hit-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_HIT_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "attack-hit-value"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_HIT_VALUE_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "attack-hit-value-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_PIERCE_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attack-pierce-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_PARRY_PIERCE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attack-parry-pierce-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_PIERCE_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "attack-pierce-value"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_PIERCE_VALUE_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "attack-pierce-value-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_CRITICAL_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attack-critical-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_CRITICAL_DAMAGE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attack-critical-damage-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_CRITICAL_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "attack-critical-value"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_CRITICAL_VALUE_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "attack-critical-value-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_CRITICAL_DAMAGE_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "attack-critical-damage-value"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_CRITICAL_DAMAGE_VALUE_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "attack-critical-damage-value-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_CRITICAL_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-critical-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_CRITICAL_DAMAGE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-critical-damage-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_CRITICAL_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "defend-critical-value"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_CRITICAL_VALUE_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "defend-critical-value-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_BOUNCE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-bounce-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_DODGE_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-dodge-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_DODGE_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "defend-dodge-value"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_DODGE_VALUE_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "defend-dodge-value-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_PARRY_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-parry-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_PARRY_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "defend-parry-value"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_PARRY_VALUE_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "defend-parry-value-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_PARRY_REDUCE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-parry-reduce-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_PARRY_REDUCE_DIFF EffectMasteryStatEquipModifyAbilityForMastery = "defend-parry-reduce-diff"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_PERFECT_PARRY_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-perfect-parry-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_IMMUNE_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-immune-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_POWER_CREATURE_MIN EffectMasteryStatEquipModifyAbilityForMastery = "attack-power-creature-min"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_POWER_CREATURE_MAX EffectMasteryStatEquipModifyAbilityForMastery = "attack-power-creature-max"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_POWER_EQUIP_MIN EffectMasteryStatEquipModifyAbilityForMastery = "attack-power-equip-min"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_POWER_EQUIP_MAX EffectMasteryStatEquipModifyAbilityForMastery = "attack-power-equip-max"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_POWER_CREATURE_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "defend-power-creature-value"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_POWER_EQUIP_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "defend-power-equip-value"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_RESIST_POWER_CREATURE_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "defend-resist-power-creature-value"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_RESIST_POWER_EQUIP_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "defend-resist-power-equip-value"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_PHYSICAL_DAMAGE_REDUCE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-physical-damage-reduce-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_FORCE_DAMAGE_REDUCE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-force-damage-reduce-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_DAMAGE_MODIFY_DIFF EffectMasteryStatEquipModifyAbilityForMastery = "attack-damage-modify-diff"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_DAMAGE_MODIFY_DIFF EffectMasteryStatEquipModifyAbilityForMastery = "defend-damage-modify-diff"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_MISS_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-miss-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_STIFF_DURATION_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attack-stiff-duration-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_STIFF_DURATION_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "attack-stiff-duration-value"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_STIFF_DURATION_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-stiff-duration-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_STIFF_DURATION_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "defend-stiff-duration-value"
	EffectMasteryStatEquipModifyAbilityForMastery_CAST_DURATION_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "cast-duration-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_CAST_DURATION_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "cast-duration-value"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_CONCENTRATE_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "attack-concentrate-value"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_CONCENTRATE_VALUE_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "attack-concentrate-value-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_PERFECT_PARRY_REDUCE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-perfect-parry-reduce-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_COUNTER_REDUCE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-counter-reduce-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN EffectMasteryStatEquipModifyAbilityForMastery = "pve-boss-level-npc-attack-power-creature-min"
	EffectMasteryStatEquipModifyAbilityForMastery_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MAX EffectMasteryStatEquipModifyAbilityForMastery = "pve-boss-level-npc-attack-power-creature-max"
	EffectMasteryStatEquipModifyAbilityForMastery_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MIN EffectMasteryStatEquipModifyAbilityForMastery = "pve-boss-level-npc-attack-power-equip-min"
	EffectMasteryStatEquipModifyAbilityForMastery_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MAX EffectMasteryStatEquipModifyAbilityForMastery = "pve-boss-level-npc-attack-power-equip-max"
	EffectMasteryStatEquipModifyAbilityForMastery_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "pve-boss-level-npc-defend-power-creature-value"
	EffectMasteryStatEquipModifyAbilityForMastery_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_EQUIP_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "pve-boss-level-npc-defend-power-equip-value"
	EffectMasteryStatEquipModifyAbilityForMastery_PVP_ATTACK_POWER_CREATURE_MIN EffectMasteryStatEquipModifyAbilityForMastery = "pvp-attack-power-creature-min"
	EffectMasteryStatEquipModifyAbilityForMastery_PVP_ATTACK_POWER_CREATURE_MAX EffectMasteryStatEquipModifyAbilityForMastery = "pvp-attack-power-creature-max"
	EffectMasteryStatEquipModifyAbilityForMastery_PVP_ATTACK_POWER_EQUIP_MIN EffectMasteryStatEquipModifyAbilityForMastery = "pvp-attack-power-equip-min"
	EffectMasteryStatEquipModifyAbilityForMastery_PVP_ATTACK_POWER_EQUIP_MAX EffectMasteryStatEquipModifyAbilityForMastery = "pvp-attack-power-equip-max"
	EffectMasteryStatEquipModifyAbilityForMastery_PVP_DEFEND_POWER_CREATURE_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "pvp-defend-power-creature-value"
	EffectMasteryStatEquipModifyAbilityForMastery_PVP_DEFEND_POWER_EQUIP_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "pvp-defend-power-equip-value"
	EffectMasteryStatEquipModifyAbilityForMastery_JOB_ABILITY_1 EffectMasteryStatEquipModifyAbilityForMastery = "job-ability-1"
	EffectMasteryStatEquipModifyAbilityForMastery_JOB_ABILITY_2 EffectMasteryStatEquipModifyAbilityForMastery = "job-ability-2"
	EffectMasteryStatEquipModifyAbilityForMastery_HEAL_POWER_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "heal-power-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_HEAL_POWER_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "heal-power-value"
	EffectMasteryStatEquipModifyAbilityForMastery_HEAL_POWER_DIFF EffectMasteryStatEquipModifyAbilityForMastery = "heal-power-diff"
	EffectMasteryStatEquipModifyAbilityForMastery_AOE_DEFEND_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "aoe-defend-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_AOE_DEFEND_POWER_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "aoe-defend-power-value"
	EffectMasteryStatEquipModifyAbilityForMastery_ABNORMAL_ATTACK_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "abnormal-attack-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ABNORMAL_ATTACK_POWER_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "abnormal-attack-power-value"
	EffectMasteryStatEquipModifyAbilityForMastery_ABNORMAL_ATTACK_POWER_VALUE_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "abnormal-attack-power-value-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_ABNORMAL_DEFEND_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "abnormal-defend-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ABNORMAL_DEFEND_POWER_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "abnormal-defend-power-value"
	EffectMasteryStatEquipModifyAbilityForMastery_HATE_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "hate-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_HATE_POWER_CREATURE_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "hate-power-creature-value"
	EffectMasteryStatEquipModifyAbilityForMastery_HATE_POWER_EQUIP_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "hate-power-equip-value"
	EffectMasteryStatEquipModifyAbilityForMastery_ADDITIONAL_EXP_DIFF_BY_KILL EffectMasteryStatEquipModifyAbilityForMastery = "additional-exp-diff-by-kill"
	EffectMasteryStatEquipModifyAbilityForMastery_ADDITIONAL_EXP_PERCENT_BY_KILL EffectMasteryStatEquipModifyAbilityForMastery = "additional-exp-percent-by-kill"
	EffectMasteryStatEquipModifyAbilityForMastery_ADDITIONAL_MASTERY_EXP_DIFF_BY_KILL EffectMasteryStatEquipModifyAbilityForMastery = "additional-mastery-exp-diff-by-kill"
	EffectMasteryStatEquipModifyAbilityForMastery_ADDITIONAL_MASTERY_EXP_PERCENT_BY_KILL EffectMasteryStatEquipModifyAbilityForMastery = "additional-mastery-exp-percent-by-kill"
	EffectMasteryStatEquipModifyAbilityForMastery_ADDITIONAL_FACTION_SCORE_MAX_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "additional-faction-score-max-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ADDITIONAL_SEALED_DUNGEON_EXP_DIFF_BY_KILL EffectMasteryStatEquipModifyAbilityForMastery = "additional-sealed-dungeon-exp-diff-by-kill"
	EffectMasteryStatEquipModifyAbilityForMastery_ADDITIONAL_SEALED_DUNGEON_EXP_PERCENT_BY_KILL EffectMasteryStatEquipModifyAbilityForMastery = "additional-sealed-dungeon-exp-percent-by-kill"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_ATTRIBUTE_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "attack-attribute-value"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_ATTRIBUTE_VALUE_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "attack-attribute-value-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_ATTRIBUTE_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attack-attribute-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_DIFFICULTY_TYPE_DAMAGE_REDUCE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-difficulty-type-damage-reduce-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "race-type-1-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "race-type-2-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "race-type-3-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "race-type-4-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "race-type-5-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "race-type-6-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "race-type-7-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "race-type-1-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "race-type-2-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "race-type-3-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "race-type-4-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "race-type-5-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "race-type-6-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "race-type-7-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-1-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-2-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-3-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-4-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-5-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-6-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-7-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-8-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-9-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-10-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-11-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-12-attack-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-1-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-2-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-3-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-4-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-5-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-6-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-7-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-8-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-9-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-10-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-11-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attribute-type-12-defend-damage-modify-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_CRITICAL_DAMAGE_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "defend-critical-damage-value"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_CRITICAL_DAMAGE_VALUE_EQUIP EffectMasteryStatEquipModifyAbilityForMastery = "defend-critical-damage-value-equip"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_ABNORMAL_HIT_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "attack-abnormal-hit-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_ABNORMAL_HIT_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "attack-abnormal-hit-value"
	EffectMasteryStatEquipModifyAbilityForMastery_ATTACK_ABNORMAL_HIT_EQUIP_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "attack-abnormal-hit-equip-value"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_ABNORMAL_RESISTANCE_BASE_PERCENT EffectMasteryStatEquipModifyAbilityForMastery = "defend-abnormal-resistance-base-percent"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_ABNORMAL_RESISTANCE_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "defend-abnormal-resistance-value"
	EffectMasteryStatEquipModifyAbilityForMastery_DEFEND_ABNORMAL_RESISTANCE_EQUIP_VALUE EffectMasteryStatEquipModifyAbilityForMastery = "defend-abnormal-resistance-equip-value"
	EffectMasteryStatEquipModifyAbilityForMastery_INVISIBLE EffectMasteryStatEquipModifyAbilityForMastery = "invisible"
	EffectMasteryStatEquipModifyAbilityForMastery_BLOCK_MOVE EffectMasteryStatEquipModifyAbilityForMastery = "block-move"
	EffectMasteryStatEquipModifyAbilityForMastery_BLOCK_SKILL EffectMasteryStatEquipModifyAbilityForMastery = "block-skill"
	EffectMasteryStatEquipModifyAbilityForMastery_BLOCK_PHYSICAL_SKILL EffectMasteryStatEquipModifyAbilityForMastery = "block-physical-skill"
	EffectMasteryStatEquipModifyAbilityForMastery_BLOCK_FORCE_SKILL EffectMasteryStatEquipModifyAbilityForMastery = "block-force-skill"
	EffectMasteryStatEquipModifyAbilityForMastery_IMMUNE_DAMAGE EffectMasteryStatEquipModifyAbilityForMastery = "immune-damage"
	EffectMasteryStatEquipModifyAbilityForMastery_IMMUNE_DEATH EffectMasteryStatEquipModifyAbilityForMastery = "immune-death"
	EffectMasteryStatEquipModifyAbilityForMastery_IMMUNE_DEBUFF EffectMasteryStatEquipModifyAbilityForMastery = "immune-debuff"
	EffectMasteryStatEquipModifyAbilityForMastery_EXCEPTION_TARGET EffectMasteryStatEquipModifyAbilityForMastery = "exception-target"
	EffectMasteryStatEquipModifyAbilityForMastery_EXCEPTION_DETECT EffectMasteryStatEquipModifyAbilityForMastery = "exception-detect"
	EffectMasteryStatEquipModifyAbilityForMastery_EXCEPTION_HOSTILE_TARGET EffectMasteryStatEquipModifyAbilityForMastery = "exception-hostile-target"
	EffectMasteryStatEquipModifyAbilityForMastery_IMMUNE_CASTING_DELAY EffectMasteryStatEquipModifyAbilityForMastery = "immune-casting-delay"
	EffectMasteryStatEquipModifyAbilityForMastery_BLOCK_DODGE EffectMasteryStatEquipModifyAbilityForMastery = "block-dodge"
	EffectMasteryStatEquipModifyAbilityForMastery_BLOCK_BOUNCE EffectMasteryStatEquipModifyAbilityForMastery = "block-bounce"
	EffectMasteryStatEquipModifyAbilityForMastery_BLOCK_PARRY EffectMasteryStatEquipModifyAbilityForMastery = "block-parry"
	EffectMasteryStatEquipModifyAbilityForMastery_BLOCK_PERFECT_PARRY EffectMasteryStatEquipModifyAbilityForMastery = "block-perfect-parry"
	EffectMasteryStatEquipModifyAbilityForMastery_FRONT_PERFECT_PARRY EffectMasteryStatEquipModifyAbilityForMastery = "front-perfect-parry"
	EffectMasteryStatEquipModifyAbilityForMastery_BACK_PERFECT_PARRY EffectMasteryStatEquipModifyAbilityForMastery = "back-perfect-parry"
	EffectMasteryStatEquipModifyAbilityForMastery_FRONT_BOUNCE EffectMasteryStatEquipModifyAbilityForMastery = "front-bounce"
	EffectMasteryStatEquipModifyAbilityForMastery_BACK_BOUNCE EffectMasteryStatEquipModifyAbilityForMastery = "back-bounce"
	EffectMasteryStatEquipModifyAbilityForMastery_DEBUG_INVINCIBLE EffectMasteryStatEquipModifyAbilityForMastery = "debug-invincible"
	EffectMasteryStatEquipModifyAbilityForMastery_DEBUG_INVISIBLE EffectMasteryStatEquipModifyAbilityForMastery = "debug-invisible"
	EffectMasteryStatEquipModifyAbilityForMastery_ABNORMALITY_RESERVE_7 EffectMasteryStatEquipModifyAbilityForMastery = "abnormality-reserve-7"
	EffectMasteryStatEquipModifyAbilityForMastery_ABNORMALITY_RESERVE_8 EffectMasteryStatEquipModifyAbilityForMastery = "abnormality-reserve-8"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_HAND EffectMasteryStatEquipModifyAbilityForMastery = "equip-hand"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_HAND_LEVEL EffectMasteryStatEquipModifyAbilityForMastery = "equip-hand-level"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_HAND_APPEARANCE_ITEM EffectMasteryStatEquipModifyAbilityForMastery = "equip-hand-appearance-item"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_HAND_APPEARANCE_ITEM_LEVEL EffectMasteryStatEquipModifyAbilityForMastery = "equip-hand-appearance-item-level"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_HAND_ALT EffectMasteryStatEquipModifyAbilityForMastery = "equip-hand-alt"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BODY EffectMasteryStatEquipModifyAbilityForMastery = "equip-body"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BODY_GUILD_ID EffectMasteryStatEquipModifyAbilityForMastery = "equip-body-guild-id"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BODY_CUSTOM1 EffectMasteryStatEquipModifyAbilityForMastery = "equip-body-custom1"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BODY_CUSTOM2 EffectMasteryStatEquipModifyAbilityForMastery = "equip-body-custom2"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BODY_CUSTOM3 EffectMasteryStatEquipModifyAbilityForMastery = "equip-body-custom3"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BODY_CUSTOM4 EffectMasteryStatEquipModifyAbilityForMastery = "equip-body-custom4"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BODY_CUSTOM5 EffectMasteryStatEquipModifyAbilityForMastery = "equip-body-custom5"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BODY_CUSTOM6 EffectMasteryStatEquipModifyAbilityForMastery = "equip-body-custom6"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BODY_CUSTOM7 EffectMasteryStatEquipModifyAbilityForMastery = "equip-body-custom7"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BODY_CUSTOM8 EffectMasteryStatEquipModifyAbilityForMastery = "equip-body-custom8"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_EAR EffectMasteryStatEquipModifyAbilityForMastery = "equip-ear"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_EYE EffectMasteryStatEquipModifyAbilityForMastery = "equip-eye"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_EYE_CUSTOM1 EffectMasteryStatEquipModifyAbilityForMastery = "equip-eye-custom1"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_EYE_CUSTOM2 EffectMasteryStatEquipModifyAbilityForMastery = "equip-eye-custom2"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_EYE_CUSTOM3 EffectMasteryStatEquipModifyAbilityForMastery = "equip-eye-custom3"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_HEAD EffectMasteryStatEquipModifyAbilityForMastery = "equip-head"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_HEAD_CUSTOM1 EffectMasteryStatEquipModifyAbilityForMastery = "equip-head-custom1"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_HEAD_CUSTOM2 EffectMasteryStatEquipModifyAbilityForMastery = "equip-head-custom2"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_HEAD_CUSTOM3 EffectMasteryStatEquipModifyAbilityForMastery = "equip-head-custom3"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BODY_ATTACH EffectMasteryStatEquipModifyAbilityForMastery = "equip-body-attach"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BODY_ATTACH_CUSTOM1 EffectMasteryStatEquipModifyAbilityForMastery = "equip-body-attach-custom1"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BODY_ATTACH_CUSTOM2 EffectMasteryStatEquipModifyAbilityForMastery = "equip-body-attach-custom2"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BODY_ATTACH_CUSTOM3 EffectMasteryStatEquipModifyAbilityForMastery = "equip-body-attach-custom3"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_WEAPON_GEM EffectMasteryStatEquipModifyAbilityForMastery = "equip-weapon-gem"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_PET_1 EffectMasteryStatEquipModifyAbilityForMastery = "equip-pet-1"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_PET_1_APPEARANCE_ITEM EffectMasteryStatEquipModifyAbilityForMastery = "equip-pet-1-appearance-item"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_PET_2 EffectMasteryStatEquipModifyAbilityForMastery = "equip-pet-2"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_PET_2_APPEARANCE_ITEM EffectMasteryStatEquipModifyAbilityForMastery = "equip-pet-2-appearance-item"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_BADGE_APPEARANCE_ITEM EffectMasteryStatEquipModifyAbilityForMastery = "equip-badge-appearance-item"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_NORMAL_STATE_APPEARANCE EffectMasteryStatEquipModifyAbilityForMastery = "equip-normal-state-appearance"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_IDLE_STATE_APPEARANCE EffectMasteryStatEquipModifyAbilityForMastery = "equip-idle-state-appearance"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_HYPERMOVE_APPEARANCE EffectMasteryStatEquipModifyAbilityForMastery = "equip-hypermove-appearance"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_NAME_PLATE_APPEARANCE EffectMasteryStatEquipModifyAbilityForMastery = "equip-name-plate-appearance"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_SPEECH_BUBBLE_APPEARANCE EffectMasteryStatEquipModifyAbilityForMastery = "equip-speech-bubble-appearance"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_TALK_SOCIAL_ITEM EffectMasteryStatEquipModifyAbilityForMastery = "equip-talk-social-item"
	EffectMasteryStatEquipModifyAbilityForMastery_EQUIP_SOUL_GEM EffectMasteryStatEquipModifyAbilityForMastery = "equip-soul-gem"
)

func (t *EffectMasteryStatEquipModifyAbilityForMastery) UnmarshalText(text []byte) error {
	*t = EffectMasteryStatEquipModifyAbilityForMastery(string(text))
	return nil
}


// EffectShooterLockOn 子结构
type EffectShooterLockOn struct {
	LockOnTargetId  int64 `bns:"lock-on-target-id;min:-9223372036854775807;max:9223372036854775807;default:0" json:"lock-on-target-id" xml:"lock-on-target-id,attr"`
}

// EffectAttackGlide 子结构
type EffectAttackGlide struct {
}

// EffectSecondGaugePoint 子结构
type EffectSecondGaugePoint struct {
	GpDiff  int16 `bns:"gp-diff;min:-1000;max:1000;default:0" json:"gp-diff" xml:"gp-diff,attr"`
}

// EffectIntervalSecondGaugePoint 子结构
type EffectIntervalSecondGaugePoint struct {
	GpDiff  int16 `bns:"gp-diff;min:-1000;max:1000;default:0" json:"gp-diff" xml:"gp-diff,attr"`
}

// EffectStopSecondGaugePoint 子结构
type EffectStopSecondGaugePoint struct {
}

// EffectSetSecondGaugePoint 子结构
type EffectSetSecondGaugePoint struct {
	GpFix  int16 `bns:"gp-fix;min:-1000;max:1000;default:0" json:"gp-fix" xml:"gp-fix,attr"`
}

// EffectParticleSocket 子结构
type EffectParticleSocket struct {
	EffectParticle                 string `bns:"effect-particle;max:256" json:"effect-particle" xml:"effect-particle,attr"`
	EffectParticle2                string `bns:"effect-particle2;max:256" json:"effect-particle2" xml:"effect-particle2,attr"`
	EffectParticle3                string `bns:"effect-particle3;max:256" json:"effect-particle3" xml:"effect-particle3,attr"`
	EffectParticle4                string `bns:"effect-particle4;max:256" json:"effect-particle4" xml:"effect-particle4,attr"`
	EffectParticle5                string `bns:"effect-particle5;max:256" json:"effect-particle5" xml:"effect-particle5,attr"`
	EffectParticleFollowupTimeMin  float32 `bns:"effect-particle-followup-time-min;max:0;default:0.0" json:"effect-particle-followup-time-min" xml:"effect-particle-followup-time-min,attr"`
	EffectParticleFollowupTimeMax  float32 `bns:"effect-particle-followup-time-max;max:0;default:0.0" json:"effect-particle-followup-time-max" xml:"effect-particle-followup-time-max,attr"`
	SpawnShow                      string `bns:"spawn-show;max:256" json:"spawn-show" xml:"spawn-show,attr"`
	SpawnShow2                     string `bns:"spawn-show2;max:256" json:"spawn-show2" xml:"spawn-show2,attr"`
	SpawnShow3                     string `bns:"spawn-show3;max:256" json:"spawn-show3" xml:"spawn-show3,attr"`
	SpawnShow4                     string `bns:"spawn-show4;max:256" json:"spawn-show4" xml:"spawn-show4,attr"`
	SpawnShow5                     string `bns:"spawn-show5;max:256" json:"spawn-show5" xml:"spawn-show5,attr"`
	DespawnShow                    string `bns:"despawn-show;max:256" json:"despawn-show" xml:"despawn-show,attr"`
	DespawnShow2                   string `bns:"despawn-show2;max:256" json:"despawn-show2" xml:"despawn-show2,attr"`
	DespawnShow3                   string `bns:"despawn-show3;max:256" json:"despawn-show3" xml:"despawn-show3,attr"`
	DespawnShow4                   string `bns:"despawn-show4;max:256" json:"despawn-show4" xml:"despawn-show4,attr"`
	DespawnShow5                   string `bns:"despawn-show5;max:256" json:"despawn-show5" xml:"despawn-show5,attr"`
}

// EffectSetAppearance 子结构
type EffectSetAppearance struct {
}

// EffectBoutiqueFree 子结构
type EffectBoutiqueFree struct {
}

// EffectDifficultyTypeDispelAttributeHpDamage 子结构
type EffectDifficultyTypeDispelAttributeHpDamage struct {
}

// EffectSealedDungeonDispelAttributeHpDamage 子结构
type EffectSealedDungeonDispelAttributeHpDamage struct {
}

// EffectSoulMask1 子结构
type EffectSoulMask1 struct {
	SoulMaskId  int8 `bns:"soul-mask-id;min:-128;max:127;default:0" json:"soul-mask-id" xml:"soul-mask-id,attr"`
}

// EffectSoulMask2 子结构
type EffectSoulMask2 struct {
	SoulMaskId  int8 `bns:"soul-mask-id;min:-128;max:127;default:0" json:"soul-mask-id" xml:"soul-mask-id,attr"`
}

// EffectNpcChangeAppearance 子结构
type EffectNpcChangeAppearance struct {
	Npc     string `bns:"npc;max:0" json:"npc" xml:"npc,attr"`
	Weapon  string `bns:"weapon;max:0" json:"weapon" xml:"weapon,attr"`
}

// EffectModifyHyperEnergy 子结构
type EffectModifyHyperEnergy struct {
	DiffHyperEnergy  int32 `bns:"diff-hyper-energy;min:-60000;max:60000;default:0" json:"diff-hyper-energy" xml:"diff-hyper-energy,attr"`
}

// EffectModifyAbilityByCaster 子结构
type EffectModifyAbilityByCaster struct {
}
