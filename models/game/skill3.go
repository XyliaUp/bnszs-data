package game

import (
	"bnszs-data/models"
)

// Skill3 模型
type Skill3 struct {
	models.Record
	Id                             int32 `bns:"id;key:true;required:true;min:1;max:200000000" json:"id" xml:"id,attr"`
	VariationId                    int8 `bns:"variation-id;key:true;required:true;min:-128;max:127" json:"variation-id" xml:"variation-id,attr"`
	Alias                          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	RevisedEventProbabilityInExec  []int16 `bns:"revised-event-probability-in-exec;repeat:5;max:10000;default:100" json:"revised-event-probability-in-exec" xml:"revised-event-probability-in-exec,attr"`
	SkillModifyLimit               string `bns:"skill-modify-limit;max:0" json:"skill-modify-limit" xml:"skill-modify-limit,attr"`
	IsEgoSkill                     bool `bns:"is-ego-skill;max:0;default:n" json:"is-ego-skill" xml:"is-ego-skill,attr"`
	UseEgoSkillTrainingSequence    bool `bns:"use-ego-skill-training-sequence;max:0;default:y" json:"use-ego-skill-training-sequence" xml:"use-ego-skill-training-sequence,attr"`
	Systematization                []string `bns:"systematization;repeat:16;max:0" json:"systematization" xml:"systematization,attr"`
	DamageRatePvp                  int16 `bns:"damage-rate-pvp;max:10000;default:1000" json:"damage-rate-pvp" xml:"damage-rate-pvp,attr"`
	DamageRateStandardStats        int16 `bns:"damage-rate-standard-stats;max:10000;default:1000" json:"damage-rate-standard-stats" xml:"damage-rate-standard-stats,attr"`
	Quest                          string `bns:"quest;max:0" json:"quest" xml:"quest,attr"`
	Mission                        int8 `bns:"mission;min:-128;max:127;default:0" json:"mission" xml:"mission,attr"`
	Caseindex                      int8 `bns:"caseindex;min:-128;max:127;default:0" json:"caseindex" xml:"caseindex,attr"`
	Forwardingtype                 int8 `bns:"forwardingtype;min:-128;max:127;default:0" json:"forwardingtype" xml:"forwardingtype,attr"`
	Name                           string `bns:"name;max:70" json:"name" xml:"name,attr"`
	Name2                          string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	UiStance                       models.StanceSeq `bns:"ui-stance;repeat:3;max:0;default:stance-none" json:"ui-stance" xml:"ui-stance,attr"`
	ShortCutKey                    Skill3ShortCutKey `bns:"short-cut-key;max:0;default:none" json:"short-cut-key" xml:"short-cut-key,attr"`
	ShortCutKeyClassic             Skill3ShortCutKeyClassic `bns:"short-cut-key-classic;max:0;default:none" json:"short-cut-key-classic" xml:"short-cut-key-classic,attr"`
	ShortCutKeyBnsSimpleContext    Skill3ShortCutKeyBnsSimpleContext `bns:"short-cut-key-bns-simple-context;max:0;default:none" json:"short-cut-key-bns-simple-context" xml:"short-cut-key-bns-simple-context,attr"`
	UiCategory                     Skill3UiCategory `bns:"ui-category;required:true;max:0" json:"ui-category" xml:"ui-category,attr"`
	UiIsShowContextCombo           bool `bns:"ui-is-show-context-combo;max:0;default:y" json:"ui-is-show-context-combo" xml:"ui-is-show-context-combo,attr"`
	UiIsShowContextKeyChange       bool `bns:"ui-is-show-context-key-change;max:0;default:y" json:"ui-is-show-context-key-change" xml:"ui-is-show-context-key-change,attr"`
	UiIsShowContextImmuneBreak     bool `bns:"ui-is-show-context-immune-break;max:0;default:y" json:"ui-is-show-context-immune-break" xml:"ui-is-show-context-immune-break,attr"`
	UiIsShowContextComboHighlight  bool `bns:"ui-is-show-context-combo-highlight;max:0;default:y" json:"ui-is-show-context-combo-highlight" xml:"ui-is-show-context-combo-highlight,attr"`
	UseDuelObserverHistory         bool `bns:"use-duel-observer-history;max:0;default:y" json:"use-duel-observer-history" xml:"use-duel-observer-history,attr"`
	CastDecalComponent             string `bns:"cast-decal-component;max:256" json:"cast-decal-component" xml:"cast-decal-component,attr"`
	DecalComponent                 string `bns:"decal-component;max:256" json:"decal-component" xml:"decal-component,attr"`
	InvokeFxMsg                    bool `bns:"invoke-fx-msg;max:0;default:n" json:"invoke-fx-msg" xml:"invoke-fx-msg,attr"`
	StopExecShow                   bool `bns:"stop-exec-show;max:0;default:n" json:"stop-exec-show" xml:"stop-exec-show,attr"`
	WeaponProperty                 bool `bns:"weapon-property;max:0;default:n" json:"weapon-property" xml:"weapon-property,attr"`
	AutoCasting                    bool `bns:"auto-casting;max:0;default:n" json:"auto-casting" xml:"auto-casting,attr"`
	IconTexture                    string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex                      int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	Icon                           models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	MainInfo1                      string `bns:"main-info1;max:0" json:"main-info1" xml:"main-info1,attr"`
	MainInfo2                      string `bns:"main-info2;max:0" json:"main-info2" xml:"main-info2,attr"`
	SubInfo                        string `bns:"sub-info;max:0" json:"sub-info" xml:"sub-info,attr"`
	MainInfo1Diff                  string `bns:"main-info1-diff;max:0" json:"main-info1-diff" xml:"main-info1-diff,attr"`
	MainInfo2Diff                  string `bns:"main-info2-diff;max:0" json:"main-info2-diff" xml:"main-info2-diff,attr"`
	SubInfoDiff                    string `bns:"sub-info-diff;max:0" json:"sub-info-diff" xml:"sub-info-diff,attr"`
	MainTooltip1                   []string `bns:"main-tooltip-1;repeat:5;max:0" json:"main-tooltip-1" xml:"main-tooltip-1,attr"`
	MainTooltip2                   []string `bns:"main-tooltip-2;repeat:5;max:0" json:"main-tooltip-2" xml:"main-tooltip-2,attr"`
	SubTooltip                     []string `bns:"sub-tooltip;repeat:15;max:0" json:"sub-tooltip" xml:"sub-tooltip,attr"`
	StanceTooltip                  []string `bns:"stance-tooltip;repeat:5;max:0" json:"stance-tooltip" xml:"stance-tooltip,attr"`
	ConditionTooltip               []string `bns:"condition-tooltip;repeat:5;max:0" json:"condition-tooltip" xml:"condition-tooltip,attr"`
	UiCombo                        string `bns:"ui-combo;max:0" json:"ui-combo" xml:"ui-combo,attr"`
	UiCategoryDisplayType          Skill3UiCategoryDisplayType `bns:"ui-category-display-type;max:0;default:main" json:"ui-category-display-type" xml:"ui-category-display-type,attr"`
	UiMainBuff                     string `bns:"ui-main-buff;max:0" json:"ui-main-buff" xml:"ui-main-buff,attr"`
	ShowCastBar                    bool `bns:"show-cast-bar;max:0;default:y" json:"show-cast-bar" xml:"show-cast-bar,attr"`
	ShowExecBar                    bool `bns:"show-exec-bar;max:0;default:y" json:"show-exec-bar" xml:"show-exec-bar,attr"`
	ShowRepeatBar                  bool `bns:"show-repeat-bar;max:0;default:n" json:"show-repeat-bar" xml:"show-repeat-bar,attr"`
	SkillAttackPowerMin            int32 `bns:"skill-attack-power-min;min:-2147483647;default:0" json:"skill-attack-power-min" xml:"skill-attack-power-min,attr"`
	SkillAttackPowerMax            int32 `bns:"skill-attack-power-max;min:-2147483647;default:0" json:"skill-attack-power-max" xml:"skill-attack-power-max,attr"`
	SkillAttackSubPowerMin         int32 `bns:"skill-attack-sub-power-min;min:-2147483647;default:0" json:"skill-attack-sub-power-min" xml:"skill-attack-sub-power-min,attr"`
	SkillAttackSubPowerMax         int32 `bns:"skill-attack-sub-power-max;min:-2147483647;default:0" json:"skill-attack-sub-power-max" xml:"skill-attack-sub-power-max,attr"`
	IgnoreParentTooltip            bool `bns:"ignore-parent-tooltip;max:0;default:n" json:"ignore-parent-tooltip" xml:"ignore-parent-tooltip,attr"`
	DieKnockback                   bool `bns:"die-knockback;max:0;default:y" json:"die-knockback" xml:"die-knockback,attr"`
	CastLastAnimPause              bool `bns:"cast-last-anim-pause;max:0;default:n" json:"cast-last-anim-pause" xml:"cast-last-anim-pause,attr"`
	FilterGroup1                   bool `bns:"filter-group-1;max:0;default:n" json:"filter-group-1" xml:"filter-group-1,attr"`
	FilterGroup2                   bool `bns:"filter-group-2;max:0;default:n" json:"filter-group-2" xml:"filter-group-2,attr"`
	FilterGroup3                   bool `bns:"filter-group-3;max:0;default:n" json:"filter-group-3" xml:"filter-group-3,attr"`
	PlayExtraSound                 bool `bns:"play-extra-sound;max:0;default:n" json:"play-extra-sound" xml:"play-extra-sound,attr"`
	ExtraSoundShow                 string `bns:"extra-sound-show;max:256" json:"extra-sound-show" xml:"extra-sound-show,attr"`
	ExtraSoundShowLmittime         float32 `bns:"extra-sound-show-lmittime;max:0;default:0.0" json:"extra-sound-show-lmittime" xml:"extra-sound-show-lmittime,attr"`
	BulletEffectStartSkillFlow     Skill3BulletEffectStartSkillFlow `bns:"bullet-effect-start-skill-flow;max:0;default:none" json:"bullet-effect-start-skill-flow" xml:"bullet-effect-start-skill-flow,attr"`
	BulletEffectShowOffset         float32 `bns:"bullet-effect-show-offset;max:0;default:0.0" json:"bullet-effect-show-offset" xml:"bullet-effect-show-offset,attr"`
	BulletEffectDuration           float32 `bns:"bullet-effect-duration;max:0;default:0.0" json:"bullet-effect-duration" xml:"bullet-effect-duration,attr"`
	DescriptionWeaponSoulGem       string `bns:"description-weapon-soul-gem;max:0" json:"description-weapon-soul-gem" xml:"description-weapon-soul-gem,attr"`
	SkillStyle                     string `bns:"skill-style;max:0" json:"skill-style" xml:"skill-style,attr"`
	SkillArcaneInfo                string `bns:"skill-arcane-info;max:0" json:"skill-arcane-info" xml:"skill-arcane-info,attr"`
	Skill3ActiveSkill              Skill3ActiveSkill `bns:"active-skill" json:"active-skill" xml:"active-skill"`
	Skill3PassiveSkill             Skill3PassiveSkill `bns:"passive-skill" json:"passive-skill" xml:"passive-skill"`
	Skill3Action                   Skill3Action `bns:"action" json:"action" xml:"action"`
}

// 指定表名
func (Skill3) TableName() string {
	return "Skill3Data.xml"
}

// 指定版本
func (Skill3) TableVersion() string {
	return "10.10"
}


// Skill3ShortCutKey 枚举类型定义
type Skill3ShortCutKey string

const (
	Skill3ShortCutKey_NONE Skill3ShortCutKey = "none"
	Skill3ShortCutKey_ACTION1 Skill3ShortCutKey = "action1"
	Skill3ShortCutKey_ACTION2 Skill3ShortCutKey = "action2"
	Skill3ShortCutKey_ACTION3 Skill3ShortCutKey = "action3"
	Skill3ShortCutKey_CLASSIC_ACTION1 Skill3ShortCutKey = "classic-action1"
	Skill3ShortCutKey_CLASSIC_ACTION2 Skill3ShortCutKey = "classic-action2"
	Skill3ShortCutKey_CLASSIC_ACTION3 Skill3ShortCutKey = "classic-action3"
	Skill3ShortCutKey_SKILL_RECOMMEND Skill3ShortCutKey = "skill-recommend"
	Skill3ShortCutKey_SKILL_STANCE Skill3ShortCutKey = "skill-stance"
	Skill3ShortCutKey_SKILL_SLOT1 Skill3ShortCutKey = "skill-slot1"
	Skill3ShortCutKey_SKILL_SLOT2 Skill3ShortCutKey = "skill-slot2"
	Skill3ShortCutKey_SKILL_SLOT3 Skill3ShortCutKey = "skill-slot3"
	Skill3ShortCutKey_SKILL_SLOT4 Skill3ShortCutKey = "skill-slot4"
	Skill3ShortCutKey_SKILL_SLOT5 Skill3ShortCutKey = "skill-slot5"
	Skill3ShortCutKey_SKILL_SLOT6 Skill3ShortCutKey = "skill-slot6"
	Skill3ShortCutKey_SKILL_SLOT7 Skill3ShortCutKey = "skill-slot7"
	Skill3ShortCutKey_SKILL_SLOT8 Skill3ShortCutKey = "skill-slot8"
	Skill3ShortCutKey_SKILL_SLOT9 Skill3ShortCutKey = "skill-slot9"
	Skill3ShortCutKey_SKILL_SLOT10 Skill3ShortCutKey = "skill-slot10"
	Skill3ShortCutKey_SKILL_SLOT11 Skill3ShortCutKey = "skill-slot11"
	Skill3ShortCutKey_SKILL_SLOT12 Skill3ShortCutKey = "skill-slot12"
	Skill3ShortCutKey_SKILL_Q Skill3ShortCutKey = "skill-q"
	Skill3ShortCutKey_SKILL_E Skill3ShortCutKey = "skill-e"
	Skill3ShortCutKey_SKILL_SPECIAL_1 Skill3ShortCutKey = "skill-special-1"
	Skill3ShortCutKey_SKILL_SPECIAL_2 Skill3ShortCutKey = "skill-special-2"
	Skill3ShortCutKey_ITEM_SLOT1 Skill3ShortCutKey = "item-slot1"
	Skill3ShortCutKey_ITEM_SLOT2 Skill3ShortCutKey = "item-slot2"
	Skill3ShortCutKey_ITEM_SLOT3 Skill3ShortCutKey = "item-slot3"
	Skill3ShortCutKey_ITEM_SLOT4 Skill3ShortCutKey = "item-slot4"
	Skill3ShortCutKey_EXTRA_SKILL_SLOT5 Skill3ShortCutKey = "extra-skill-slot5"
	Skill3ShortCutKey_SKILL_DUEL_TAG Skill3ShortCutKey = "skill-duel-tag"
	Skill3ShortCutKey_SKILL_DUEL_NPC_CHALLENGE Skill3ShortCutKey = "skill-duel-npc-challenge"
	Skill3ShortCutKey_TOGGLE_HELP Skill3ShortCutKey = "toggle-help"
	Skill3ShortCutKey_TOGGLE_DUNGEON_GUIDE Skill3ShortCutKey = "toggle-dungeon-guide"
	Skill3ShortCutKey_TOGGLE_INVENTORY Skill3ShortCutKey = "toggle-inventory"
	Skill3ShortCutKey_TOGGLE_GEM Skill3ShortCutKey = "toggle-gem"
	Skill3ShortCutKey_TOGGLE_EQUIPPED Skill3ShortCutKey = "toggle-equipped"
	Skill3ShortCutKey_TOGGLE_SKILL_BOOK Skill3ShortCutKey = "toggle-skill-book"
	Skill3ShortCutKey_TOGGLE_QUEST_JOURNAL Skill3ShortCutKey = "toggle-quest-journal"
	Skill3ShortCutKey_TOGGLE_MINIMAP_SCALE Skill3ShortCutKey = "toggle-minimap-scale"
	Skill3ShortCutKey_TOGGLE_MINIMAP_VISIBLE Skill3ShortCutKey = "toggle-minimap-visible"
	Skill3ShortCutKey_TOGGLE_QUEST_QUICK_SLOT Skill3ShortCutKey = "toggle-quest-quick-slot"
	Skill3ShortCutKey_TOGGLE_COLLECT_MANUFACTURE Skill3ShortCutKey = "toggle-collect-manufacture"
	Skill3ShortCutKey_TOGGLE_PETITION Skill3ShortCutKey = "toggle-petition"
	Skill3ShortCutKey_TOGGLE_OPTION Skill3ShortCutKey = "toggle-option"
	Skill3ShortCutKey_TOGGLE_MINIMAP_ALPHA Skill3ShortCutKey = "toggle-minimap-alpha"
	Skill3ShortCutKey_TOGGLE_PARTY_PANEL Skill3ShortCutKey = "toggle-party-panel"
	Skill3ShortCutKey_TOGGLE_PARTY_MARK Skill3ShortCutKey = "toggle-party-mark"
	Skill3ShortCutKey_TOGGLE_PARTY_SEARCH Skill3ShortCutKey = "toggle-party-search"
	Skill3ShortCutKey_TOGGLE_HUD_CUSTOMIZE Skill3ShortCutKey = "toggle-hud-customize"
	Skill3ShortCutKey_PARTY_MATCH Skill3ShortCutKey = "party-match"
	Skill3ShortCutKey_MANUAL_TARGETING Skill3ShortCutKey = "manual-targeting"
	Skill3ShortCutKey_STRAFE_LEFT Skill3ShortCutKey = "strafe-left"
	Skill3ShortCutKey_STRAFE_RIGHT Skill3ShortCutKey = "strafe-right"
	Skill3ShortCutKey_DASH_FORWARD Skill3ShortCutKey = "dash-forward"
	Skill3ShortCutKey_MOVE_FORWARD Skill3ShortCutKey = "move-forward"
	Skill3ShortCutKey_MOVE_BACKWARD Skill3ShortCutKey = "move-backward"
	Skill3ShortCutKey_TURN_LEFT Skill3ShortCutKey = "turn-left"
	Skill3ShortCutKey_TURN_RIGHT Skill3ShortCutKey = "turn-right"
	Skill3ShortCutKey_JUMP_UP Skill3ShortCutKey = "jump-up"
	Skill3ShortCutKey_TOGGLE_WALK_RUN Skill3ShortCutKey = "toggle-walk-run"
	Skill3ShortCutKey_SOCIAL_ACTION1 Skill3ShortCutKey = "social-action1"
	Skill3ShortCutKey_SOCIAL_ACTION2 Skill3ShortCutKey = "social-action2"
	Skill3ShortCutKey_SOCIAL_ACTION3 Skill3ShortCutKey = "social-action3"
	Skill3ShortCutKey_SOCIAL_ACTION4 Skill3ShortCutKey = "social-action4"
	Skill3ShortCutKey_SOCIAL_ACTION5 Skill3ShortCutKey = "social-action5"
	Skill3ShortCutKey_SOCIAL_ACTION6 Skill3ShortCutKey = "social-action6"
	Skill3ShortCutKey_SOCIAL_ACTION7 Skill3ShortCutKey = "social-action7"
	Skill3ShortCutKey_SOCIAL_ACTION8 Skill3ShortCutKey = "social-action8"
	Skill3ShortCutKey_SOCIAL_ACTION9 Skill3ShortCutKey = "social-action9"
	Skill3ShortCutKey_SOCIAL_ACTION10 Skill3ShortCutKey = "social-action10"
	Skill3ShortCutKey_TOGGLE_AUTO_MOVE_FORWARD Skill3ShortCutKey = "toggle-auto-move-forward"
	Skill3ShortCutKey_ENTER_SLASH_CHATTING Skill3ShortCutKey = "enter-slash-chatting"
	Skill3ShortCutKey_ENTER_NORMAL_CHATTING Skill3ShortCutKey = "enter-normal-chatting"
	Skill3ShortCutKey_ENTER_PARTY_CHATTING Skill3ShortCutKey = "enter-party-chatting"
	Skill3ShortCutKey_ENTER_LOCAL_CHATTING Skill3ShortCutKey = "enter-local-chatting"
	Skill3ShortCutKey_ENTER_PRIVATE_CHATTING Skill3ShortCutKey = "enter-private-chatting"
	Skill3ShortCutKey_TOGGLE_HUD Skill3ShortCutKey = "toggle-hud"
	Skill3ShortCutKey_TOGGLE_LIGHT_HUD_MODE Skill3ShortCutKey = "toggle-light-hud-mode"
	Skill3ShortCutKey_CAMERA_UP Skill3ShortCutKey = "camera-up"
	Skill3ShortCutKey_CAMERA_DOWN Skill3ShortCutKey = "camera-down"
	Skill3ShortCutKey_CAMERA_ZOOMIN Skill3ShortCutKey = "camera-zoomin"
	Skill3ShortCutKey_CAMERA_ZOOMOUT Skill3ShortCutKey = "camera-zoomout"
	Skill3ShortCutKey_TOGGLE_VOICE_CHAT_OPTION Skill3ShortCutKey = "toggle-voice-chat-option"
	Skill3ShortCutKey_MARK1 Skill3ShortCutKey = "mark1"
	Skill3ShortCutKey_MARK2 Skill3ShortCutKey = "mark2"
	Skill3ShortCutKey_MARK3 Skill3ShortCutKey = "mark3"
	Skill3ShortCutKey_MARK4 Skill3ShortCutKey = "mark4"
	Skill3ShortCutKey_MARK5 Skill3ShortCutKey = "mark5"
	Skill3ShortCutKey_MARK6 Skill3ShortCutKey = "mark6"
	Skill3ShortCutKey_MARK7 Skill3ShortCutKey = "mark7"
	Skill3ShortCutKey_MARK8 Skill3ShortCutKey = "mark8"
	Skill3ShortCutKey_MARK_TIMER Skill3ShortCutKey = "mark-timer"
	Skill3ShortCutKey_MARK_TIMER_IMMUNE_BREAK_DOWN Skill3ShortCutKey = "mark-timer-immune-break-down"
	Skill3ShortCutKey_MARK_TIMER_IMMUNE_BREAK_KNEEL Skill3ShortCutKey = "mark-timer-immune-break-kneel"
	Skill3ShortCutKey_MARK_TIMER_IMMUNE_BREAK_STUN Skill3ShortCutKey = "mark-timer-immune-break-stun"
	Skill3ShortCutKey_MARK_TIMER_IMMUNE_BREAK_KNOCKBACK Skill3ShortCutKey = "mark-timer-immune-break-knockback"
	Skill3ShortCutKey_UNMARK Skill3ShortCutKey = "unmark"
	Skill3ShortCutKey_HEADLINE_START_TIMER Skill3ShortCutKey = "headline-start-timer"
	Skill3ShortCutKey_MINIMAP_DEPTH_PLUS Skill3ShortCutKey = "minimap-depth-plus"
	Skill3ShortCutKey_MINIMAP_DEPTH_MINUS Skill3ShortCutKey = "minimap-depth-minus"
	Skill3ShortCutKey_ROTATE_CAMERA Skill3ShortCutKey = "rotate-camera"
	Skill3ShortCutKey_ROTATE_PLAYER Skill3ShortCutKey = "rotate-player"
	Skill3ShortCutKey_RESET_CAMERA Skill3ShortCutKey = "reset-camera"
	Skill3ShortCutKey_TOGGLE_BNS Skill3ShortCutKey = "toggle-bns"
	Skill3ShortCutKey_NOTIFICATION_ACCEPT Skill3ShortCutKey = "notification-accept"
	Skill3ShortCutKey_NOTIFICATION_DECLINE Skill3ShortCutKey = "notification-decline"
	Skill3ShortCutKey_TOGGLE_JOYPAD_UI_MODE Skill3ShortCutKey = "toggle-joypad-ui-mode"
	Skill3ShortCutKey_CLOSE_FLOATING_PANELS Skill3ShortCutKey = "close-floating-panels"
	Skill3ShortCutKey_JOYPAD_ESC Skill3ShortCutKey = "joypad-esc"
	Skill3ShortCutKey_JOYPAD_SET_MOUSE_POSITION Skill3ShortCutKey = "joypad-set-mouse-position"
	Skill3ShortCutKey_JOYPAD_TOGGLE_ROTATE_TYPE Skill3ShortCutKey = "joypad-toggle-rotate-type"
	Skill3ShortCutKey_TURN_ON_SOCIAL_MODE Skill3ShortCutKey = "turn-on-social-mode"
	Skill3ShortCutKey_ENTER_PARTY_SEARCH_CHANNEL_IN_PARTY_MATCH Skill3ShortCutKey = "enter-party-search-channel-in-party-match"
	Skill3ShortCutKey_TOGGLE_SNS Skill3ShortCutKey = "toggle-sns"
	Skill3ShortCutKey_TOGGLE_POWERBOOK Skill3ShortCutKey = "toggle-powerbook"
	Skill3ShortCutKey_TOGGLE_SKILL_POWERBOOK Skill3ShortCutKey = "toggle-skill-powerbook"
	Skill3ShortCutKey_TOGGLE_NSHOP Skill3ShortCutKey = "toggle-nshop"
	Skill3ShortCutKey_TOGGLE_CHARACTER_INFO Skill3ShortCutKey = "toggle-character-info"
	Skill3ShortCutKey_TOGGLE_MARKET Skill3ShortCutKey = "toggle-market"
	Skill3ShortCutKey_TOGGLE_MONEY_MARKET Skill3ShortCutKey = "toggle-money-market"
	Skill3ShortCutKey_TOGGLE_POSTBOX Skill3ShortCutKey = "toggle-postbox"
	Skill3ShortCutKey_TOGGLE_TENCENT_IN_GAME_SHOP Skill3ShortCutKey = "toggle-tencent-in-game-shop"
	Skill3ShortCutKey_TOGGLE_TENCENT_CROSS Skill3ShortCutKey = "toggle-tencent-cross"
	Skill3ShortCutKey_TOGGLE_SECOND_PASSWORD Skill3ShortCutKey = "toggle-second-password"
	Skill3ShortCutKey_TOGGLE_ACHIEVEMENT Skill3ShortCutKey = "toggle-achievement"
	Skill3ShortCutKey_TOGGLE_PC_FILTER_HIDDEN Skill3ShortCutKey = "toggle-pc-filter-hidden"
	Skill3ShortCutKey_TOGGLE_GUILD2 Skill3ShortCutKey = "toggle-guild2"
	Skill3ShortCutKey_TOGGLE_ECONOMY_COMMUNICATION Skill3ShortCutKey = "toggle-economy-communication"
	Skill3ShortCutKey_CANCEL_ORDER Skill3ShortCutKey = "cancel-order"
	Skill3ShortCutKey_INVITE_PARTY Skill3ShortCutKey = "invite-party"
	Skill3ShortCutKey_DUEL_START Skill3ShortCutKey = "duel-start"
	Skill3ShortCutKey_TOGGLE_FRIEND Skill3ShortCutKey = "toggle-friend"
	Skill3ShortCutKey_TOGGLE_WARDROBE Skill3ShortCutKey = "toggle-wardrobe"
	Skill3ShortCutKey_TOGGLE_DRAGON_JADE_SHOP Skill3ShortCutKey = "toggle-dragon-jade-shop"
	Skill3ShortCutKey_TOGGLE_RANKING Skill3ShortCutKey = "toggle-ranking"
	Skill3ShortCutKey_TOGGLE_INGAME_NOTICE Skill3ShortCutKey = "toggle-ingame-notice"
	Skill3ShortCutKey_CHANGE_ITEM_BAR_PAGE Skill3ShortCutKey = "change-item-bar-page"
	Skill3ShortCutKey_DUEL_TAG_ORDER_FIRST Skill3ShortCutKey = "duel-tag-order-first"
	Skill3ShortCutKey_DUEL_TAG_ORDER_RANDOM Skill3ShortCutKey = "duel-tag-order-random"
	Skill3ShortCutKey_LEAVE_ARENA_SQUARE Skill3ShortCutKey = "leave-arena-square"
	Skill3ShortCutKey_QUICK_TURN Skill3ShortCutKey = "quick-turn"
	Skill3ShortCutKey_JOYPAD_SPECIAL_FUNCTION1 Skill3ShortCutKey = "joypad-special-function1"
	Skill3ShortCutKey_JOYPAD_SPECIAL_FUNCTION2 Skill3ShortCutKey = "joypad-special-function2"
	Skill3ShortCutKey_ACCELERATE_MOUSE_CURSOR_SPEED Skill3ShortCutKey = "accelerate-mouse-cursor-speed"
	Skill3ShortCutKey_JOYPAD_MOUSE_LEFT_BUTTON Skill3ShortCutKey = "joypad-mouse-left-button"
	Skill3ShortCutKey_JOYPAD_MOUSE_RIGHT_BUTTON Skill3ShortCutKey = "joypad-mouse-right-button"
	Skill3ShortCutKey_CHANGE_PET_FILTER_HIDDEN Skill3ShortCutKey = "change-pet-filter-hidden"
	Skill3ShortCutKey_TOGGLE_DAMAGE_METER Skill3ShortCutKey = "toggle-damage-meter"
	Skill3ShortCutKey_DUEL_CAMERA_FITPAWN_NEW Skill3ShortCutKey = "duel-camera-fitpawn-new"
	Skill3ShortCutKey_DUEL_CAMERA_FREE_NEW Skill3ShortCutKey = "duel-camera-free-new"
	Skill3ShortCutKey_DUEL_CAMERA_QUATER_NEW Skill3ShortCutKey = "duel-camera-quater-new"
	Skill3ShortCutKey_DUEL_CAMERA_ALPHA_NEW Skill3ShortCutKey = "duel-camera-alpha-new"
	Skill3ShortCutKey_DUEL_CAMERA_BETA_NEW Skill3ShortCutKey = "duel-camera-beta-new"
	Skill3ShortCutKey_DUEL_CAMERA_FREE_UP_NEW Skill3ShortCutKey = "duel-camera-free-up-new"
	Skill3ShortCutKey_DUEL_CAMERA_FREE_DOWN_NEW Skill3ShortCutKey = "duel-camera-free-down-new"
	Skill3ShortCutKey_TOGGLE_GOODS_STORE Skill3ShortCutKey = "toggle-goods-store"
	Skill3ShortCutKey_ENTER_SKILL_TRAINING_ROOM Skill3ShortCutKey = "enter-skill-training-room"
	Skill3ShortCutKey_TOGGLE_ARENA_ENTRANCE Skill3ShortCutKey = "toggle-arena-entrance"
	Skill3ShortCutKey_TOGGLE_APPEARANCE_PICTORIAL Skill3ShortCutKey = "toggle-appearance-pictorial"
	Skill3ShortCutKey_TOGGLE_HYBRID_MODE Skill3ShortCutKey = "toggle-hybrid-mode"
	Skill3ShortCutKey_TOGGLE_PERSONAL_CUSTOMIZE Skill3ShortCutKey = "toggle-personal-customize"
	Skill3ShortCutKey_TOGGLE_CONTEXT_SIMPLE_MODE Skill3ShortCutKey = "toggle-context-simple-mode"
	Skill3ShortCutKey_TOGGLE_MENTORING Skill3ShortCutKey = "toggle-mentoring"
	Skill3ShortCutKey_TOGGLE_PVP_ENABLE Skill3ShortCutKey = "toggle-pvp-enable"
	Skill3ShortCutKey_NOVA_EQUIP_SKILL_QUICK_SLOT Skill3ShortCutKey = "nova-equip-skill-quick-slot"
	Skill3ShortCutKey_TOGGLE_ACCOUNT_CONTENTS Skill3ShortCutKey = "toggle-account-contents"
	Skill3ShortCutKey_TOGGLE_CONTENTS_JOURNAL_2 Skill3ShortCutKey = "toggle-contents-journal-2"
	Skill3ShortCutKey_TOGGLE_FISH_COLLECTING Skill3ShortCutKey = "toggle-fish-collecting"
	Skill3ShortCutKey_TOGGLE_SLATE Skill3ShortCutKey = "toggle-slate"
	Skill3ShortCutKey_TOGGLE_AUTO_MODE Skill3ShortCutKey = "toggle-auto-mode"
	Skill3ShortCutKey_TOGGLE_AUTO_MODE_OPTION Skill3ShortCutKey = "toggle-auto-mode-option"
	Skill3ShortCutKey_TOGGLE_AUTO_MODE_ENABLE_ITEM_SUPPORT Skill3ShortCutKey = "toggle-auto-mode-enable-item-support"
	Skill3ShortCutKey_TOGGLE_PVP_DATA Skill3ShortCutKey = "toggle-pvp-data"
	Skill3ShortCutKey_TOGGLE_RIDE_VEHICLE Skill3ShortCutKey = "toggle-ride-vehicle"
	Skill3ShortCutKey_TOGGLE_MUSEUM Skill3ShortCutKey = "toggle-museum"
	Skill3ShortCutKey_EQUIP_SPARE_ITEM Skill3ShortCutKey = "equip-spare-item"
	Skill3ShortCutKey_TOGGLE_CHAT_MINIMIZE Skill3ShortCutKey = "toggle-chat-minimize"
	Skill3ShortCutKey_TOGGLE_RANKING2 Skill3ShortCutKey = "toggle-ranking2"
	Skill3ShortCutKey_TOGGLE_GLYPH_INVENTORY Skill3ShortCutKey = "toggle-glyph-inventory"
	Skill3ShortCutKey_TOGGLE_CONSTELLATION Skill3ShortCutKey = "toggle-constellation"
	Skill3ShortCutKey_TOGGLE_SEALED_SCROLL Skill3ShortCutKey = "toggle-sealed-scroll"
	Skill3ShortCutKey_TOGGLE_INTER_BATTLE_FIELD Skill3ShortCutKey = "toggle-inter-battle-field"
	Skill3ShortCutKey_TOGGLE_WANTED_MISSION Skill3ShortCutKey = "toggle-wanted-mission"
	Skill3ShortCutKey_TOGGLE_EXPEDITION Skill3ShortCutKey = "toggle-expedition"
	Skill3ShortCutKey_TOGGLE_GAME_INFORMATION Skill3ShortCutKey = "toggle-game-information"
	Skill3ShortCutKey_TOGGLE_MARK_MODE Skill3ShortCutKey = "toggle-mark-mode"
	Skill3ShortCutKey_TOGGLE_RELIC_INVENTORY Skill3ShortCutKey = "toggle-relic-inventory"
	Skill3ShortCutKey_ZONE_EXIT Skill3ShortCutKey = "zone-exit"
	Skill3ShortCutKey_TOGGLE_NEOPASS Skill3ShortCutKey = "toggle-neopass"
	Skill3ShortCutKey_TOGGLE_NOTIFICATION_CENTER Skill3ShortCutKey = "toggle-notification-center"
	Skill3ShortCutKey_TOGGLE_JOYPAD_LOCK_ON Skill3ShortCutKey = "toggle-joypad-lock-on"
	Skill3ShortCutKey_JOYPAD_DASH_BACKWARD Skill3ShortCutKey = "joypad-dash-backward"
	Skill3ShortCutKey_CLASSIC_CONTROL_MODE_LOCK_ON Skill3ShortCutKey = "classic-control-mode-lock-on"
	Skill3ShortCutKey_TOGGLE_VOICE_CHAT_MUTE Skill3ShortCutKey = "toggle-voice-chat-mute"
)

func (t *Skill3ShortCutKey) UnmarshalText(text []byte) error {
	*t = Skill3ShortCutKey(string(text))
	return nil
}


// Skill3ShortCutKeyClassic 枚举类型定义
type Skill3ShortCutKeyClassic string

const (
	Skill3ShortCutKeyClassic_NONE Skill3ShortCutKeyClassic = "none"
	Skill3ShortCutKeyClassic_ACTION1 Skill3ShortCutKeyClassic = "action1"
	Skill3ShortCutKeyClassic_ACTION2 Skill3ShortCutKeyClassic = "action2"
	Skill3ShortCutKeyClassic_ACTION3 Skill3ShortCutKeyClassic = "action3"
	Skill3ShortCutKeyClassic_CLASSIC_ACTION1 Skill3ShortCutKeyClassic = "classic-action1"
	Skill3ShortCutKeyClassic_CLASSIC_ACTION2 Skill3ShortCutKeyClassic = "classic-action2"
	Skill3ShortCutKeyClassic_CLASSIC_ACTION3 Skill3ShortCutKeyClassic = "classic-action3"
	Skill3ShortCutKeyClassic_SKILL_RECOMMEND Skill3ShortCutKeyClassic = "skill-recommend"
	Skill3ShortCutKeyClassic_SKILL_STANCE Skill3ShortCutKeyClassic = "skill-stance"
	Skill3ShortCutKeyClassic_SKILL_SLOT1 Skill3ShortCutKeyClassic = "skill-slot1"
	Skill3ShortCutKeyClassic_SKILL_SLOT2 Skill3ShortCutKeyClassic = "skill-slot2"
	Skill3ShortCutKeyClassic_SKILL_SLOT3 Skill3ShortCutKeyClassic = "skill-slot3"
	Skill3ShortCutKeyClassic_SKILL_SLOT4 Skill3ShortCutKeyClassic = "skill-slot4"
	Skill3ShortCutKeyClassic_SKILL_SLOT5 Skill3ShortCutKeyClassic = "skill-slot5"
	Skill3ShortCutKeyClassic_SKILL_SLOT6 Skill3ShortCutKeyClassic = "skill-slot6"
	Skill3ShortCutKeyClassic_SKILL_SLOT7 Skill3ShortCutKeyClassic = "skill-slot7"
	Skill3ShortCutKeyClassic_SKILL_SLOT8 Skill3ShortCutKeyClassic = "skill-slot8"
	Skill3ShortCutKeyClassic_SKILL_SLOT9 Skill3ShortCutKeyClassic = "skill-slot9"
	Skill3ShortCutKeyClassic_SKILL_SLOT10 Skill3ShortCutKeyClassic = "skill-slot10"
	Skill3ShortCutKeyClassic_SKILL_SLOT11 Skill3ShortCutKeyClassic = "skill-slot11"
	Skill3ShortCutKeyClassic_SKILL_SLOT12 Skill3ShortCutKeyClassic = "skill-slot12"
	Skill3ShortCutKeyClassic_SKILL_Q Skill3ShortCutKeyClassic = "skill-q"
	Skill3ShortCutKeyClassic_SKILL_E Skill3ShortCutKeyClassic = "skill-e"
	Skill3ShortCutKeyClassic_SKILL_SPECIAL_1 Skill3ShortCutKeyClassic = "skill-special-1"
	Skill3ShortCutKeyClassic_SKILL_SPECIAL_2 Skill3ShortCutKeyClassic = "skill-special-2"
	Skill3ShortCutKeyClassic_ITEM_SLOT1 Skill3ShortCutKeyClassic = "item-slot1"
	Skill3ShortCutKeyClassic_ITEM_SLOT2 Skill3ShortCutKeyClassic = "item-slot2"
	Skill3ShortCutKeyClassic_ITEM_SLOT3 Skill3ShortCutKeyClassic = "item-slot3"
	Skill3ShortCutKeyClassic_ITEM_SLOT4 Skill3ShortCutKeyClassic = "item-slot4"
	Skill3ShortCutKeyClassic_EXTRA_SKILL_SLOT5 Skill3ShortCutKeyClassic = "extra-skill-slot5"
	Skill3ShortCutKeyClassic_SKILL_DUEL_TAG Skill3ShortCutKeyClassic = "skill-duel-tag"
	Skill3ShortCutKeyClassic_SKILL_DUEL_NPC_CHALLENGE Skill3ShortCutKeyClassic = "skill-duel-npc-challenge"
	Skill3ShortCutKeyClassic_TOGGLE_HELP Skill3ShortCutKeyClassic = "toggle-help"
	Skill3ShortCutKeyClassic_TOGGLE_DUNGEON_GUIDE Skill3ShortCutKeyClassic = "toggle-dungeon-guide"
	Skill3ShortCutKeyClassic_TOGGLE_INVENTORY Skill3ShortCutKeyClassic = "toggle-inventory"
	Skill3ShortCutKeyClassic_TOGGLE_GEM Skill3ShortCutKeyClassic = "toggle-gem"
	Skill3ShortCutKeyClassic_TOGGLE_EQUIPPED Skill3ShortCutKeyClassic = "toggle-equipped"
	Skill3ShortCutKeyClassic_TOGGLE_SKILL_BOOK Skill3ShortCutKeyClassic = "toggle-skill-book"
	Skill3ShortCutKeyClassic_TOGGLE_QUEST_JOURNAL Skill3ShortCutKeyClassic = "toggle-quest-journal"
	Skill3ShortCutKeyClassic_TOGGLE_MINIMAP_SCALE Skill3ShortCutKeyClassic = "toggle-minimap-scale"
	Skill3ShortCutKeyClassic_TOGGLE_MINIMAP_VISIBLE Skill3ShortCutKeyClassic = "toggle-minimap-visible"
	Skill3ShortCutKeyClassic_TOGGLE_QUEST_QUICK_SLOT Skill3ShortCutKeyClassic = "toggle-quest-quick-slot"
	Skill3ShortCutKeyClassic_TOGGLE_COLLECT_MANUFACTURE Skill3ShortCutKeyClassic = "toggle-collect-manufacture"
	Skill3ShortCutKeyClassic_TOGGLE_PETITION Skill3ShortCutKeyClassic = "toggle-petition"
	Skill3ShortCutKeyClassic_TOGGLE_OPTION Skill3ShortCutKeyClassic = "toggle-option"
	Skill3ShortCutKeyClassic_TOGGLE_MINIMAP_ALPHA Skill3ShortCutKeyClassic = "toggle-minimap-alpha"
	Skill3ShortCutKeyClassic_TOGGLE_PARTY_PANEL Skill3ShortCutKeyClassic = "toggle-party-panel"
	Skill3ShortCutKeyClassic_TOGGLE_PARTY_MARK Skill3ShortCutKeyClassic = "toggle-party-mark"
	Skill3ShortCutKeyClassic_TOGGLE_PARTY_SEARCH Skill3ShortCutKeyClassic = "toggle-party-search"
	Skill3ShortCutKeyClassic_TOGGLE_HUD_CUSTOMIZE Skill3ShortCutKeyClassic = "toggle-hud-customize"
	Skill3ShortCutKeyClassic_PARTY_MATCH Skill3ShortCutKeyClassic = "party-match"
	Skill3ShortCutKeyClassic_MANUAL_TARGETING Skill3ShortCutKeyClassic = "manual-targeting"
	Skill3ShortCutKeyClassic_STRAFE_LEFT Skill3ShortCutKeyClassic = "strafe-left"
	Skill3ShortCutKeyClassic_STRAFE_RIGHT Skill3ShortCutKeyClassic = "strafe-right"
	Skill3ShortCutKeyClassic_DASH_FORWARD Skill3ShortCutKeyClassic = "dash-forward"
	Skill3ShortCutKeyClassic_MOVE_FORWARD Skill3ShortCutKeyClassic = "move-forward"
	Skill3ShortCutKeyClassic_MOVE_BACKWARD Skill3ShortCutKeyClassic = "move-backward"
	Skill3ShortCutKeyClassic_TURN_LEFT Skill3ShortCutKeyClassic = "turn-left"
	Skill3ShortCutKeyClassic_TURN_RIGHT Skill3ShortCutKeyClassic = "turn-right"
	Skill3ShortCutKeyClassic_JUMP_UP Skill3ShortCutKeyClassic = "jump-up"
	Skill3ShortCutKeyClassic_TOGGLE_WALK_RUN Skill3ShortCutKeyClassic = "toggle-walk-run"
	Skill3ShortCutKeyClassic_SOCIAL_ACTION1 Skill3ShortCutKeyClassic = "social-action1"
	Skill3ShortCutKeyClassic_SOCIAL_ACTION2 Skill3ShortCutKeyClassic = "social-action2"
	Skill3ShortCutKeyClassic_SOCIAL_ACTION3 Skill3ShortCutKeyClassic = "social-action3"
	Skill3ShortCutKeyClassic_SOCIAL_ACTION4 Skill3ShortCutKeyClassic = "social-action4"
	Skill3ShortCutKeyClassic_SOCIAL_ACTION5 Skill3ShortCutKeyClassic = "social-action5"
	Skill3ShortCutKeyClassic_SOCIAL_ACTION6 Skill3ShortCutKeyClassic = "social-action6"
	Skill3ShortCutKeyClassic_SOCIAL_ACTION7 Skill3ShortCutKeyClassic = "social-action7"
	Skill3ShortCutKeyClassic_SOCIAL_ACTION8 Skill3ShortCutKeyClassic = "social-action8"
	Skill3ShortCutKeyClassic_SOCIAL_ACTION9 Skill3ShortCutKeyClassic = "social-action9"
	Skill3ShortCutKeyClassic_SOCIAL_ACTION10 Skill3ShortCutKeyClassic = "social-action10"
	Skill3ShortCutKeyClassic_TOGGLE_AUTO_MOVE_FORWARD Skill3ShortCutKeyClassic = "toggle-auto-move-forward"
	Skill3ShortCutKeyClassic_ENTER_SLASH_CHATTING Skill3ShortCutKeyClassic = "enter-slash-chatting"
	Skill3ShortCutKeyClassic_ENTER_NORMAL_CHATTING Skill3ShortCutKeyClassic = "enter-normal-chatting"
	Skill3ShortCutKeyClassic_ENTER_PARTY_CHATTING Skill3ShortCutKeyClassic = "enter-party-chatting"
	Skill3ShortCutKeyClassic_ENTER_LOCAL_CHATTING Skill3ShortCutKeyClassic = "enter-local-chatting"
	Skill3ShortCutKeyClassic_ENTER_PRIVATE_CHATTING Skill3ShortCutKeyClassic = "enter-private-chatting"
	Skill3ShortCutKeyClassic_TOGGLE_HUD Skill3ShortCutKeyClassic = "toggle-hud"
	Skill3ShortCutKeyClassic_TOGGLE_LIGHT_HUD_MODE Skill3ShortCutKeyClassic = "toggle-light-hud-mode"
	Skill3ShortCutKeyClassic_CAMERA_UP Skill3ShortCutKeyClassic = "camera-up"
	Skill3ShortCutKeyClassic_CAMERA_DOWN Skill3ShortCutKeyClassic = "camera-down"
	Skill3ShortCutKeyClassic_CAMERA_ZOOMIN Skill3ShortCutKeyClassic = "camera-zoomin"
	Skill3ShortCutKeyClassic_CAMERA_ZOOMOUT Skill3ShortCutKeyClassic = "camera-zoomout"
	Skill3ShortCutKeyClassic_TOGGLE_VOICE_CHAT_OPTION Skill3ShortCutKeyClassic = "toggle-voice-chat-option"
	Skill3ShortCutKeyClassic_MARK1 Skill3ShortCutKeyClassic = "mark1"
	Skill3ShortCutKeyClassic_MARK2 Skill3ShortCutKeyClassic = "mark2"
	Skill3ShortCutKeyClassic_MARK3 Skill3ShortCutKeyClassic = "mark3"
	Skill3ShortCutKeyClassic_MARK4 Skill3ShortCutKeyClassic = "mark4"
	Skill3ShortCutKeyClassic_MARK5 Skill3ShortCutKeyClassic = "mark5"
	Skill3ShortCutKeyClassic_MARK6 Skill3ShortCutKeyClassic = "mark6"
	Skill3ShortCutKeyClassic_MARK7 Skill3ShortCutKeyClassic = "mark7"
	Skill3ShortCutKeyClassic_MARK8 Skill3ShortCutKeyClassic = "mark8"
	Skill3ShortCutKeyClassic_MARK_TIMER Skill3ShortCutKeyClassic = "mark-timer"
	Skill3ShortCutKeyClassic_MARK_TIMER_IMMUNE_BREAK_DOWN Skill3ShortCutKeyClassic = "mark-timer-immune-break-down"
	Skill3ShortCutKeyClassic_MARK_TIMER_IMMUNE_BREAK_KNEEL Skill3ShortCutKeyClassic = "mark-timer-immune-break-kneel"
	Skill3ShortCutKeyClassic_MARK_TIMER_IMMUNE_BREAK_STUN Skill3ShortCutKeyClassic = "mark-timer-immune-break-stun"
	Skill3ShortCutKeyClassic_MARK_TIMER_IMMUNE_BREAK_KNOCKBACK Skill3ShortCutKeyClassic = "mark-timer-immune-break-knockback"
	Skill3ShortCutKeyClassic_UNMARK Skill3ShortCutKeyClassic = "unmark"
	Skill3ShortCutKeyClassic_HEADLINE_START_TIMER Skill3ShortCutKeyClassic = "headline-start-timer"
	Skill3ShortCutKeyClassic_MINIMAP_DEPTH_PLUS Skill3ShortCutKeyClassic = "minimap-depth-plus"
	Skill3ShortCutKeyClassic_MINIMAP_DEPTH_MINUS Skill3ShortCutKeyClassic = "minimap-depth-minus"
	Skill3ShortCutKeyClassic_ROTATE_CAMERA Skill3ShortCutKeyClassic = "rotate-camera"
	Skill3ShortCutKeyClassic_ROTATE_PLAYER Skill3ShortCutKeyClassic = "rotate-player"
	Skill3ShortCutKeyClassic_RESET_CAMERA Skill3ShortCutKeyClassic = "reset-camera"
	Skill3ShortCutKeyClassic_TOGGLE_BNS Skill3ShortCutKeyClassic = "toggle-bns"
	Skill3ShortCutKeyClassic_NOTIFICATION_ACCEPT Skill3ShortCutKeyClassic = "notification-accept"
	Skill3ShortCutKeyClassic_NOTIFICATION_DECLINE Skill3ShortCutKeyClassic = "notification-decline"
	Skill3ShortCutKeyClassic_TOGGLE_JOYPAD_UI_MODE Skill3ShortCutKeyClassic = "toggle-joypad-ui-mode"
	Skill3ShortCutKeyClassic_CLOSE_FLOATING_PANELS Skill3ShortCutKeyClassic = "close-floating-panels"
	Skill3ShortCutKeyClassic_JOYPAD_ESC Skill3ShortCutKeyClassic = "joypad-esc"
	Skill3ShortCutKeyClassic_JOYPAD_SET_MOUSE_POSITION Skill3ShortCutKeyClassic = "joypad-set-mouse-position"
	Skill3ShortCutKeyClassic_JOYPAD_TOGGLE_ROTATE_TYPE Skill3ShortCutKeyClassic = "joypad-toggle-rotate-type"
	Skill3ShortCutKeyClassic_TURN_ON_SOCIAL_MODE Skill3ShortCutKeyClassic = "turn-on-social-mode"
	Skill3ShortCutKeyClassic_ENTER_PARTY_SEARCH_CHANNEL_IN_PARTY_MATCH Skill3ShortCutKeyClassic = "enter-party-search-channel-in-party-match"
	Skill3ShortCutKeyClassic_TOGGLE_SNS Skill3ShortCutKeyClassic = "toggle-sns"
	Skill3ShortCutKeyClassic_TOGGLE_POWERBOOK Skill3ShortCutKeyClassic = "toggle-powerbook"
	Skill3ShortCutKeyClassic_TOGGLE_SKILL_POWERBOOK Skill3ShortCutKeyClassic = "toggle-skill-powerbook"
	Skill3ShortCutKeyClassic_TOGGLE_NSHOP Skill3ShortCutKeyClassic = "toggle-nshop"
	Skill3ShortCutKeyClassic_TOGGLE_CHARACTER_INFO Skill3ShortCutKeyClassic = "toggle-character-info"
	Skill3ShortCutKeyClassic_TOGGLE_MARKET Skill3ShortCutKeyClassic = "toggle-market"
	Skill3ShortCutKeyClassic_TOGGLE_MONEY_MARKET Skill3ShortCutKeyClassic = "toggle-money-market"
	Skill3ShortCutKeyClassic_TOGGLE_POSTBOX Skill3ShortCutKeyClassic = "toggle-postbox"
	Skill3ShortCutKeyClassic_TOGGLE_TENCENT_IN_GAME_SHOP Skill3ShortCutKeyClassic = "toggle-tencent-in-game-shop"
	Skill3ShortCutKeyClassic_TOGGLE_TENCENT_CROSS Skill3ShortCutKeyClassic = "toggle-tencent-cross"
	Skill3ShortCutKeyClassic_TOGGLE_SECOND_PASSWORD Skill3ShortCutKeyClassic = "toggle-second-password"
	Skill3ShortCutKeyClassic_TOGGLE_ACHIEVEMENT Skill3ShortCutKeyClassic = "toggle-achievement"
	Skill3ShortCutKeyClassic_TOGGLE_PC_FILTER_HIDDEN Skill3ShortCutKeyClassic = "toggle-pc-filter-hidden"
	Skill3ShortCutKeyClassic_TOGGLE_GUILD2 Skill3ShortCutKeyClassic = "toggle-guild2"
	Skill3ShortCutKeyClassic_TOGGLE_ECONOMY_COMMUNICATION Skill3ShortCutKeyClassic = "toggle-economy-communication"
	Skill3ShortCutKeyClassic_CANCEL_ORDER Skill3ShortCutKeyClassic = "cancel-order"
	Skill3ShortCutKeyClassic_INVITE_PARTY Skill3ShortCutKeyClassic = "invite-party"
	Skill3ShortCutKeyClassic_DUEL_START Skill3ShortCutKeyClassic = "duel-start"
	Skill3ShortCutKeyClassic_TOGGLE_FRIEND Skill3ShortCutKeyClassic = "toggle-friend"
	Skill3ShortCutKeyClassic_TOGGLE_WARDROBE Skill3ShortCutKeyClassic = "toggle-wardrobe"
	Skill3ShortCutKeyClassic_TOGGLE_DRAGON_JADE_SHOP Skill3ShortCutKeyClassic = "toggle-dragon-jade-shop"
	Skill3ShortCutKeyClassic_TOGGLE_RANKING Skill3ShortCutKeyClassic = "toggle-ranking"
	Skill3ShortCutKeyClassic_TOGGLE_INGAME_NOTICE Skill3ShortCutKeyClassic = "toggle-ingame-notice"
	Skill3ShortCutKeyClassic_CHANGE_ITEM_BAR_PAGE Skill3ShortCutKeyClassic = "change-item-bar-page"
	Skill3ShortCutKeyClassic_DUEL_TAG_ORDER_FIRST Skill3ShortCutKeyClassic = "duel-tag-order-first"
	Skill3ShortCutKeyClassic_DUEL_TAG_ORDER_RANDOM Skill3ShortCutKeyClassic = "duel-tag-order-random"
	Skill3ShortCutKeyClassic_LEAVE_ARENA_SQUARE Skill3ShortCutKeyClassic = "leave-arena-square"
	Skill3ShortCutKeyClassic_QUICK_TURN Skill3ShortCutKeyClassic = "quick-turn"
	Skill3ShortCutKeyClassic_JOYPAD_SPECIAL_FUNCTION1 Skill3ShortCutKeyClassic = "joypad-special-function1"
	Skill3ShortCutKeyClassic_JOYPAD_SPECIAL_FUNCTION2 Skill3ShortCutKeyClassic = "joypad-special-function2"
	Skill3ShortCutKeyClassic_ACCELERATE_MOUSE_CURSOR_SPEED Skill3ShortCutKeyClassic = "accelerate-mouse-cursor-speed"
	Skill3ShortCutKeyClassic_JOYPAD_MOUSE_LEFT_BUTTON Skill3ShortCutKeyClassic = "joypad-mouse-left-button"
	Skill3ShortCutKeyClassic_JOYPAD_MOUSE_RIGHT_BUTTON Skill3ShortCutKeyClassic = "joypad-mouse-right-button"
	Skill3ShortCutKeyClassic_CHANGE_PET_FILTER_HIDDEN Skill3ShortCutKeyClassic = "change-pet-filter-hidden"
	Skill3ShortCutKeyClassic_TOGGLE_DAMAGE_METER Skill3ShortCutKeyClassic = "toggle-damage-meter"
	Skill3ShortCutKeyClassic_DUEL_CAMERA_FITPAWN_NEW Skill3ShortCutKeyClassic = "duel-camera-fitpawn-new"
	Skill3ShortCutKeyClassic_DUEL_CAMERA_FREE_NEW Skill3ShortCutKeyClassic = "duel-camera-free-new"
	Skill3ShortCutKeyClassic_DUEL_CAMERA_QUATER_NEW Skill3ShortCutKeyClassic = "duel-camera-quater-new"
	Skill3ShortCutKeyClassic_DUEL_CAMERA_ALPHA_NEW Skill3ShortCutKeyClassic = "duel-camera-alpha-new"
	Skill3ShortCutKeyClassic_DUEL_CAMERA_BETA_NEW Skill3ShortCutKeyClassic = "duel-camera-beta-new"
	Skill3ShortCutKeyClassic_DUEL_CAMERA_FREE_UP_NEW Skill3ShortCutKeyClassic = "duel-camera-free-up-new"
	Skill3ShortCutKeyClassic_DUEL_CAMERA_FREE_DOWN_NEW Skill3ShortCutKeyClassic = "duel-camera-free-down-new"
	Skill3ShortCutKeyClassic_TOGGLE_GOODS_STORE Skill3ShortCutKeyClassic = "toggle-goods-store"
	Skill3ShortCutKeyClassic_ENTER_SKILL_TRAINING_ROOM Skill3ShortCutKeyClassic = "enter-skill-training-room"
	Skill3ShortCutKeyClassic_TOGGLE_ARENA_ENTRANCE Skill3ShortCutKeyClassic = "toggle-arena-entrance"
	Skill3ShortCutKeyClassic_TOGGLE_APPEARANCE_PICTORIAL Skill3ShortCutKeyClassic = "toggle-appearance-pictorial"
	Skill3ShortCutKeyClassic_TOGGLE_HYBRID_MODE Skill3ShortCutKeyClassic = "toggle-hybrid-mode"
	Skill3ShortCutKeyClassic_TOGGLE_PERSONAL_CUSTOMIZE Skill3ShortCutKeyClassic = "toggle-personal-customize"
	Skill3ShortCutKeyClassic_TOGGLE_CONTEXT_SIMPLE_MODE Skill3ShortCutKeyClassic = "toggle-context-simple-mode"
	Skill3ShortCutKeyClassic_TOGGLE_MENTORING Skill3ShortCutKeyClassic = "toggle-mentoring"
	Skill3ShortCutKeyClassic_TOGGLE_PVP_ENABLE Skill3ShortCutKeyClassic = "toggle-pvp-enable"
	Skill3ShortCutKeyClassic_NOVA_EQUIP_SKILL_QUICK_SLOT Skill3ShortCutKeyClassic = "nova-equip-skill-quick-slot"
	Skill3ShortCutKeyClassic_TOGGLE_ACCOUNT_CONTENTS Skill3ShortCutKeyClassic = "toggle-account-contents"
	Skill3ShortCutKeyClassic_TOGGLE_CONTENTS_JOURNAL_2 Skill3ShortCutKeyClassic = "toggle-contents-journal-2"
	Skill3ShortCutKeyClassic_TOGGLE_FISH_COLLECTING Skill3ShortCutKeyClassic = "toggle-fish-collecting"
	Skill3ShortCutKeyClassic_TOGGLE_SLATE Skill3ShortCutKeyClassic = "toggle-slate"
	Skill3ShortCutKeyClassic_TOGGLE_AUTO_MODE Skill3ShortCutKeyClassic = "toggle-auto-mode"
	Skill3ShortCutKeyClassic_TOGGLE_AUTO_MODE_OPTION Skill3ShortCutKeyClassic = "toggle-auto-mode-option"
	Skill3ShortCutKeyClassic_TOGGLE_AUTO_MODE_ENABLE_ITEM_SUPPORT Skill3ShortCutKeyClassic = "toggle-auto-mode-enable-item-support"
	Skill3ShortCutKeyClassic_TOGGLE_PVP_DATA Skill3ShortCutKeyClassic = "toggle-pvp-data"
	Skill3ShortCutKeyClassic_TOGGLE_RIDE_VEHICLE Skill3ShortCutKeyClassic = "toggle-ride-vehicle"
	Skill3ShortCutKeyClassic_TOGGLE_MUSEUM Skill3ShortCutKeyClassic = "toggle-museum"
	Skill3ShortCutKeyClassic_EQUIP_SPARE_ITEM Skill3ShortCutKeyClassic = "equip-spare-item"
	Skill3ShortCutKeyClassic_TOGGLE_CHAT_MINIMIZE Skill3ShortCutKeyClassic = "toggle-chat-minimize"
	Skill3ShortCutKeyClassic_TOGGLE_RANKING2 Skill3ShortCutKeyClassic = "toggle-ranking2"
	Skill3ShortCutKeyClassic_TOGGLE_GLYPH_INVENTORY Skill3ShortCutKeyClassic = "toggle-glyph-inventory"
	Skill3ShortCutKeyClassic_TOGGLE_CONSTELLATION Skill3ShortCutKeyClassic = "toggle-constellation"
	Skill3ShortCutKeyClassic_TOGGLE_SEALED_SCROLL Skill3ShortCutKeyClassic = "toggle-sealed-scroll"
	Skill3ShortCutKeyClassic_TOGGLE_INTER_BATTLE_FIELD Skill3ShortCutKeyClassic = "toggle-inter-battle-field"
	Skill3ShortCutKeyClassic_TOGGLE_WANTED_MISSION Skill3ShortCutKeyClassic = "toggle-wanted-mission"
	Skill3ShortCutKeyClassic_TOGGLE_EXPEDITION Skill3ShortCutKeyClassic = "toggle-expedition"
	Skill3ShortCutKeyClassic_TOGGLE_GAME_INFORMATION Skill3ShortCutKeyClassic = "toggle-game-information"
	Skill3ShortCutKeyClassic_TOGGLE_MARK_MODE Skill3ShortCutKeyClassic = "toggle-mark-mode"
	Skill3ShortCutKeyClassic_TOGGLE_RELIC_INVENTORY Skill3ShortCutKeyClassic = "toggle-relic-inventory"
	Skill3ShortCutKeyClassic_ZONE_EXIT Skill3ShortCutKeyClassic = "zone-exit"
	Skill3ShortCutKeyClassic_TOGGLE_NEOPASS Skill3ShortCutKeyClassic = "toggle-neopass"
	Skill3ShortCutKeyClassic_TOGGLE_NOTIFICATION_CENTER Skill3ShortCutKeyClassic = "toggle-notification-center"
	Skill3ShortCutKeyClassic_TOGGLE_JOYPAD_LOCK_ON Skill3ShortCutKeyClassic = "toggle-joypad-lock-on"
	Skill3ShortCutKeyClassic_JOYPAD_DASH_BACKWARD Skill3ShortCutKeyClassic = "joypad-dash-backward"
	Skill3ShortCutKeyClassic_CLASSIC_CONTROL_MODE_LOCK_ON Skill3ShortCutKeyClassic = "classic-control-mode-lock-on"
	Skill3ShortCutKeyClassic_TOGGLE_VOICE_CHAT_MUTE Skill3ShortCutKeyClassic = "toggle-voice-chat-mute"
)

func (t *Skill3ShortCutKeyClassic) UnmarshalText(text []byte) error {
	*t = Skill3ShortCutKeyClassic(string(text))
	return nil
}


// Skill3ShortCutKeyBnsSimpleContext 枚举类型定义
type Skill3ShortCutKeyBnsSimpleContext string

const (
	Skill3ShortCutKeyBnsSimpleContext_NONE Skill3ShortCutKeyBnsSimpleContext = "none"
	Skill3ShortCutKeyBnsSimpleContext_ACTION1 Skill3ShortCutKeyBnsSimpleContext = "action1"
	Skill3ShortCutKeyBnsSimpleContext_ACTION2 Skill3ShortCutKeyBnsSimpleContext = "action2"
	Skill3ShortCutKeyBnsSimpleContext_ACTION3 Skill3ShortCutKeyBnsSimpleContext = "action3"
	Skill3ShortCutKeyBnsSimpleContext_CLASSIC_ACTION1 Skill3ShortCutKeyBnsSimpleContext = "classic-action1"
	Skill3ShortCutKeyBnsSimpleContext_CLASSIC_ACTION2 Skill3ShortCutKeyBnsSimpleContext = "classic-action2"
	Skill3ShortCutKeyBnsSimpleContext_CLASSIC_ACTION3 Skill3ShortCutKeyBnsSimpleContext = "classic-action3"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_RECOMMEND Skill3ShortCutKeyBnsSimpleContext = "skill-recommend"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_STANCE Skill3ShortCutKeyBnsSimpleContext = "skill-stance"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_SLOT1 Skill3ShortCutKeyBnsSimpleContext = "skill-slot1"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_SLOT2 Skill3ShortCutKeyBnsSimpleContext = "skill-slot2"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_SLOT3 Skill3ShortCutKeyBnsSimpleContext = "skill-slot3"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_SLOT4 Skill3ShortCutKeyBnsSimpleContext = "skill-slot4"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_SLOT5 Skill3ShortCutKeyBnsSimpleContext = "skill-slot5"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_SLOT6 Skill3ShortCutKeyBnsSimpleContext = "skill-slot6"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_SLOT7 Skill3ShortCutKeyBnsSimpleContext = "skill-slot7"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_SLOT8 Skill3ShortCutKeyBnsSimpleContext = "skill-slot8"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_SLOT9 Skill3ShortCutKeyBnsSimpleContext = "skill-slot9"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_SLOT10 Skill3ShortCutKeyBnsSimpleContext = "skill-slot10"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_SLOT11 Skill3ShortCutKeyBnsSimpleContext = "skill-slot11"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_SLOT12 Skill3ShortCutKeyBnsSimpleContext = "skill-slot12"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_Q Skill3ShortCutKeyBnsSimpleContext = "skill-q"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_E Skill3ShortCutKeyBnsSimpleContext = "skill-e"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_SPECIAL_1 Skill3ShortCutKeyBnsSimpleContext = "skill-special-1"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_SPECIAL_2 Skill3ShortCutKeyBnsSimpleContext = "skill-special-2"
	Skill3ShortCutKeyBnsSimpleContext_ITEM_SLOT1 Skill3ShortCutKeyBnsSimpleContext = "item-slot1"
	Skill3ShortCutKeyBnsSimpleContext_ITEM_SLOT2 Skill3ShortCutKeyBnsSimpleContext = "item-slot2"
	Skill3ShortCutKeyBnsSimpleContext_ITEM_SLOT3 Skill3ShortCutKeyBnsSimpleContext = "item-slot3"
	Skill3ShortCutKeyBnsSimpleContext_ITEM_SLOT4 Skill3ShortCutKeyBnsSimpleContext = "item-slot4"
	Skill3ShortCutKeyBnsSimpleContext_EXTRA_SKILL_SLOT5 Skill3ShortCutKeyBnsSimpleContext = "extra-skill-slot5"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_DUEL_TAG Skill3ShortCutKeyBnsSimpleContext = "skill-duel-tag"
	Skill3ShortCutKeyBnsSimpleContext_SKILL_DUEL_NPC_CHALLENGE Skill3ShortCutKeyBnsSimpleContext = "skill-duel-npc-challenge"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_HELP Skill3ShortCutKeyBnsSimpleContext = "toggle-help"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_DUNGEON_GUIDE Skill3ShortCutKeyBnsSimpleContext = "toggle-dungeon-guide"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_INVENTORY Skill3ShortCutKeyBnsSimpleContext = "toggle-inventory"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_GEM Skill3ShortCutKeyBnsSimpleContext = "toggle-gem"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_EQUIPPED Skill3ShortCutKeyBnsSimpleContext = "toggle-equipped"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_SKILL_BOOK Skill3ShortCutKeyBnsSimpleContext = "toggle-skill-book"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_QUEST_JOURNAL Skill3ShortCutKeyBnsSimpleContext = "toggle-quest-journal"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_MINIMAP_SCALE Skill3ShortCutKeyBnsSimpleContext = "toggle-minimap-scale"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_MINIMAP_VISIBLE Skill3ShortCutKeyBnsSimpleContext = "toggle-minimap-visible"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_QUEST_QUICK_SLOT Skill3ShortCutKeyBnsSimpleContext = "toggle-quest-quick-slot"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_COLLECT_MANUFACTURE Skill3ShortCutKeyBnsSimpleContext = "toggle-collect-manufacture"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_PETITION Skill3ShortCutKeyBnsSimpleContext = "toggle-petition"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_OPTION Skill3ShortCutKeyBnsSimpleContext = "toggle-option"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_MINIMAP_ALPHA Skill3ShortCutKeyBnsSimpleContext = "toggle-minimap-alpha"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_PARTY_PANEL Skill3ShortCutKeyBnsSimpleContext = "toggle-party-panel"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_PARTY_MARK Skill3ShortCutKeyBnsSimpleContext = "toggle-party-mark"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_PARTY_SEARCH Skill3ShortCutKeyBnsSimpleContext = "toggle-party-search"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_HUD_CUSTOMIZE Skill3ShortCutKeyBnsSimpleContext = "toggle-hud-customize"
	Skill3ShortCutKeyBnsSimpleContext_PARTY_MATCH Skill3ShortCutKeyBnsSimpleContext = "party-match"
	Skill3ShortCutKeyBnsSimpleContext_MANUAL_TARGETING Skill3ShortCutKeyBnsSimpleContext = "manual-targeting"
	Skill3ShortCutKeyBnsSimpleContext_STRAFE_LEFT Skill3ShortCutKeyBnsSimpleContext = "strafe-left"
	Skill3ShortCutKeyBnsSimpleContext_STRAFE_RIGHT Skill3ShortCutKeyBnsSimpleContext = "strafe-right"
	Skill3ShortCutKeyBnsSimpleContext_DASH_FORWARD Skill3ShortCutKeyBnsSimpleContext = "dash-forward"
	Skill3ShortCutKeyBnsSimpleContext_MOVE_FORWARD Skill3ShortCutKeyBnsSimpleContext = "move-forward"
	Skill3ShortCutKeyBnsSimpleContext_MOVE_BACKWARD Skill3ShortCutKeyBnsSimpleContext = "move-backward"
	Skill3ShortCutKeyBnsSimpleContext_TURN_LEFT Skill3ShortCutKeyBnsSimpleContext = "turn-left"
	Skill3ShortCutKeyBnsSimpleContext_TURN_RIGHT Skill3ShortCutKeyBnsSimpleContext = "turn-right"
	Skill3ShortCutKeyBnsSimpleContext_JUMP_UP Skill3ShortCutKeyBnsSimpleContext = "jump-up"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_WALK_RUN Skill3ShortCutKeyBnsSimpleContext = "toggle-walk-run"
	Skill3ShortCutKeyBnsSimpleContext_SOCIAL_ACTION1 Skill3ShortCutKeyBnsSimpleContext = "social-action1"
	Skill3ShortCutKeyBnsSimpleContext_SOCIAL_ACTION2 Skill3ShortCutKeyBnsSimpleContext = "social-action2"
	Skill3ShortCutKeyBnsSimpleContext_SOCIAL_ACTION3 Skill3ShortCutKeyBnsSimpleContext = "social-action3"
	Skill3ShortCutKeyBnsSimpleContext_SOCIAL_ACTION4 Skill3ShortCutKeyBnsSimpleContext = "social-action4"
	Skill3ShortCutKeyBnsSimpleContext_SOCIAL_ACTION5 Skill3ShortCutKeyBnsSimpleContext = "social-action5"
	Skill3ShortCutKeyBnsSimpleContext_SOCIAL_ACTION6 Skill3ShortCutKeyBnsSimpleContext = "social-action6"
	Skill3ShortCutKeyBnsSimpleContext_SOCIAL_ACTION7 Skill3ShortCutKeyBnsSimpleContext = "social-action7"
	Skill3ShortCutKeyBnsSimpleContext_SOCIAL_ACTION8 Skill3ShortCutKeyBnsSimpleContext = "social-action8"
	Skill3ShortCutKeyBnsSimpleContext_SOCIAL_ACTION9 Skill3ShortCutKeyBnsSimpleContext = "social-action9"
	Skill3ShortCutKeyBnsSimpleContext_SOCIAL_ACTION10 Skill3ShortCutKeyBnsSimpleContext = "social-action10"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_AUTO_MOVE_FORWARD Skill3ShortCutKeyBnsSimpleContext = "toggle-auto-move-forward"
	Skill3ShortCutKeyBnsSimpleContext_ENTER_SLASH_CHATTING Skill3ShortCutKeyBnsSimpleContext = "enter-slash-chatting"
	Skill3ShortCutKeyBnsSimpleContext_ENTER_NORMAL_CHATTING Skill3ShortCutKeyBnsSimpleContext = "enter-normal-chatting"
	Skill3ShortCutKeyBnsSimpleContext_ENTER_PARTY_CHATTING Skill3ShortCutKeyBnsSimpleContext = "enter-party-chatting"
	Skill3ShortCutKeyBnsSimpleContext_ENTER_LOCAL_CHATTING Skill3ShortCutKeyBnsSimpleContext = "enter-local-chatting"
	Skill3ShortCutKeyBnsSimpleContext_ENTER_PRIVATE_CHATTING Skill3ShortCutKeyBnsSimpleContext = "enter-private-chatting"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_HUD Skill3ShortCutKeyBnsSimpleContext = "toggle-hud"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_LIGHT_HUD_MODE Skill3ShortCutKeyBnsSimpleContext = "toggle-light-hud-mode"
	Skill3ShortCutKeyBnsSimpleContext_CAMERA_UP Skill3ShortCutKeyBnsSimpleContext = "camera-up"
	Skill3ShortCutKeyBnsSimpleContext_CAMERA_DOWN Skill3ShortCutKeyBnsSimpleContext = "camera-down"
	Skill3ShortCutKeyBnsSimpleContext_CAMERA_ZOOMIN Skill3ShortCutKeyBnsSimpleContext = "camera-zoomin"
	Skill3ShortCutKeyBnsSimpleContext_CAMERA_ZOOMOUT Skill3ShortCutKeyBnsSimpleContext = "camera-zoomout"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_VOICE_CHAT_OPTION Skill3ShortCutKeyBnsSimpleContext = "toggle-voice-chat-option"
	Skill3ShortCutKeyBnsSimpleContext_MARK1 Skill3ShortCutKeyBnsSimpleContext = "mark1"
	Skill3ShortCutKeyBnsSimpleContext_MARK2 Skill3ShortCutKeyBnsSimpleContext = "mark2"
	Skill3ShortCutKeyBnsSimpleContext_MARK3 Skill3ShortCutKeyBnsSimpleContext = "mark3"
	Skill3ShortCutKeyBnsSimpleContext_MARK4 Skill3ShortCutKeyBnsSimpleContext = "mark4"
	Skill3ShortCutKeyBnsSimpleContext_MARK5 Skill3ShortCutKeyBnsSimpleContext = "mark5"
	Skill3ShortCutKeyBnsSimpleContext_MARK6 Skill3ShortCutKeyBnsSimpleContext = "mark6"
	Skill3ShortCutKeyBnsSimpleContext_MARK7 Skill3ShortCutKeyBnsSimpleContext = "mark7"
	Skill3ShortCutKeyBnsSimpleContext_MARK8 Skill3ShortCutKeyBnsSimpleContext = "mark8"
	Skill3ShortCutKeyBnsSimpleContext_MARK_TIMER Skill3ShortCutKeyBnsSimpleContext = "mark-timer"
	Skill3ShortCutKeyBnsSimpleContext_MARK_TIMER_IMMUNE_BREAK_DOWN Skill3ShortCutKeyBnsSimpleContext = "mark-timer-immune-break-down"
	Skill3ShortCutKeyBnsSimpleContext_MARK_TIMER_IMMUNE_BREAK_KNEEL Skill3ShortCutKeyBnsSimpleContext = "mark-timer-immune-break-kneel"
	Skill3ShortCutKeyBnsSimpleContext_MARK_TIMER_IMMUNE_BREAK_STUN Skill3ShortCutKeyBnsSimpleContext = "mark-timer-immune-break-stun"
	Skill3ShortCutKeyBnsSimpleContext_MARK_TIMER_IMMUNE_BREAK_KNOCKBACK Skill3ShortCutKeyBnsSimpleContext = "mark-timer-immune-break-knockback"
	Skill3ShortCutKeyBnsSimpleContext_UNMARK Skill3ShortCutKeyBnsSimpleContext = "unmark"
	Skill3ShortCutKeyBnsSimpleContext_HEADLINE_START_TIMER Skill3ShortCutKeyBnsSimpleContext = "headline-start-timer"
	Skill3ShortCutKeyBnsSimpleContext_MINIMAP_DEPTH_PLUS Skill3ShortCutKeyBnsSimpleContext = "minimap-depth-plus"
	Skill3ShortCutKeyBnsSimpleContext_MINIMAP_DEPTH_MINUS Skill3ShortCutKeyBnsSimpleContext = "minimap-depth-minus"
	Skill3ShortCutKeyBnsSimpleContext_ROTATE_CAMERA Skill3ShortCutKeyBnsSimpleContext = "rotate-camera"
	Skill3ShortCutKeyBnsSimpleContext_ROTATE_PLAYER Skill3ShortCutKeyBnsSimpleContext = "rotate-player"
	Skill3ShortCutKeyBnsSimpleContext_RESET_CAMERA Skill3ShortCutKeyBnsSimpleContext = "reset-camera"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_BNS Skill3ShortCutKeyBnsSimpleContext = "toggle-bns"
	Skill3ShortCutKeyBnsSimpleContext_NOTIFICATION_ACCEPT Skill3ShortCutKeyBnsSimpleContext = "notification-accept"
	Skill3ShortCutKeyBnsSimpleContext_NOTIFICATION_DECLINE Skill3ShortCutKeyBnsSimpleContext = "notification-decline"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_JOYPAD_UI_MODE Skill3ShortCutKeyBnsSimpleContext = "toggle-joypad-ui-mode"
	Skill3ShortCutKeyBnsSimpleContext_CLOSE_FLOATING_PANELS Skill3ShortCutKeyBnsSimpleContext = "close-floating-panels"
	Skill3ShortCutKeyBnsSimpleContext_JOYPAD_ESC Skill3ShortCutKeyBnsSimpleContext = "joypad-esc"
	Skill3ShortCutKeyBnsSimpleContext_JOYPAD_SET_MOUSE_POSITION Skill3ShortCutKeyBnsSimpleContext = "joypad-set-mouse-position"
	Skill3ShortCutKeyBnsSimpleContext_JOYPAD_TOGGLE_ROTATE_TYPE Skill3ShortCutKeyBnsSimpleContext = "joypad-toggle-rotate-type"
	Skill3ShortCutKeyBnsSimpleContext_TURN_ON_SOCIAL_MODE Skill3ShortCutKeyBnsSimpleContext = "turn-on-social-mode"
	Skill3ShortCutKeyBnsSimpleContext_ENTER_PARTY_SEARCH_CHANNEL_IN_PARTY_MATCH Skill3ShortCutKeyBnsSimpleContext = "enter-party-search-channel-in-party-match"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_SNS Skill3ShortCutKeyBnsSimpleContext = "toggle-sns"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_POWERBOOK Skill3ShortCutKeyBnsSimpleContext = "toggle-powerbook"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_SKILL_POWERBOOK Skill3ShortCutKeyBnsSimpleContext = "toggle-skill-powerbook"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_NSHOP Skill3ShortCutKeyBnsSimpleContext = "toggle-nshop"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_CHARACTER_INFO Skill3ShortCutKeyBnsSimpleContext = "toggle-character-info"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_MARKET Skill3ShortCutKeyBnsSimpleContext = "toggle-market"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_MONEY_MARKET Skill3ShortCutKeyBnsSimpleContext = "toggle-money-market"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_POSTBOX Skill3ShortCutKeyBnsSimpleContext = "toggle-postbox"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_TENCENT_IN_GAME_SHOP Skill3ShortCutKeyBnsSimpleContext = "toggle-tencent-in-game-shop"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_TENCENT_CROSS Skill3ShortCutKeyBnsSimpleContext = "toggle-tencent-cross"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_SECOND_PASSWORD Skill3ShortCutKeyBnsSimpleContext = "toggle-second-password"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_ACHIEVEMENT Skill3ShortCutKeyBnsSimpleContext = "toggle-achievement"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_PC_FILTER_HIDDEN Skill3ShortCutKeyBnsSimpleContext = "toggle-pc-filter-hidden"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_GUILD2 Skill3ShortCutKeyBnsSimpleContext = "toggle-guild2"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_ECONOMY_COMMUNICATION Skill3ShortCutKeyBnsSimpleContext = "toggle-economy-communication"
	Skill3ShortCutKeyBnsSimpleContext_CANCEL_ORDER Skill3ShortCutKeyBnsSimpleContext = "cancel-order"
	Skill3ShortCutKeyBnsSimpleContext_INVITE_PARTY Skill3ShortCutKeyBnsSimpleContext = "invite-party"
	Skill3ShortCutKeyBnsSimpleContext_DUEL_START Skill3ShortCutKeyBnsSimpleContext = "duel-start"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_FRIEND Skill3ShortCutKeyBnsSimpleContext = "toggle-friend"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_WARDROBE Skill3ShortCutKeyBnsSimpleContext = "toggle-wardrobe"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_DRAGON_JADE_SHOP Skill3ShortCutKeyBnsSimpleContext = "toggle-dragon-jade-shop"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_RANKING Skill3ShortCutKeyBnsSimpleContext = "toggle-ranking"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_INGAME_NOTICE Skill3ShortCutKeyBnsSimpleContext = "toggle-ingame-notice"
	Skill3ShortCutKeyBnsSimpleContext_CHANGE_ITEM_BAR_PAGE Skill3ShortCutKeyBnsSimpleContext = "change-item-bar-page"
	Skill3ShortCutKeyBnsSimpleContext_DUEL_TAG_ORDER_FIRST Skill3ShortCutKeyBnsSimpleContext = "duel-tag-order-first"
	Skill3ShortCutKeyBnsSimpleContext_DUEL_TAG_ORDER_RANDOM Skill3ShortCutKeyBnsSimpleContext = "duel-tag-order-random"
	Skill3ShortCutKeyBnsSimpleContext_LEAVE_ARENA_SQUARE Skill3ShortCutKeyBnsSimpleContext = "leave-arena-square"
	Skill3ShortCutKeyBnsSimpleContext_QUICK_TURN Skill3ShortCutKeyBnsSimpleContext = "quick-turn"
	Skill3ShortCutKeyBnsSimpleContext_JOYPAD_SPECIAL_FUNCTION1 Skill3ShortCutKeyBnsSimpleContext = "joypad-special-function1"
	Skill3ShortCutKeyBnsSimpleContext_JOYPAD_SPECIAL_FUNCTION2 Skill3ShortCutKeyBnsSimpleContext = "joypad-special-function2"
	Skill3ShortCutKeyBnsSimpleContext_ACCELERATE_MOUSE_CURSOR_SPEED Skill3ShortCutKeyBnsSimpleContext = "accelerate-mouse-cursor-speed"
	Skill3ShortCutKeyBnsSimpleContext_JOYPAD_MOUSE_LEFT_BUTTON Skill3ShortCutKeyBnsSimpleContext = "joypad-mouse-left-button"
	Skill3ShortCutKeyBnsSimpleContext_JOYPAD_MOUSE_RIGHT_BUTTON Skill3ShortCutKeyBnsSimpleContext = "joypad-mouse-right-button"
	Skill3ShortCutKeyBnsSimpleContext_CHANGE_PET_FILTER_HIDDEN Skill3ShortCutKeyBnsSimpleContext = "change-pet-filter-hidden"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_DAMAGE_METER Skill3ShortCutKeyBnsSimpleContext = "toggle-damage-meter"
	Skill3ShortCutKeyBnsSimpleContext_DUEL_CAMERA_FITPAWN_NEW Skill3ShortCutKeyBnsSimpleContext = "duel-camera-fitpawn-new"
	Skill3ShortCutKeyBnsSimpleContext_DUEL_CAMERA_FREE_NEW Skill3ShortCutKeyBnsSimpleContext = "duel-camera-free-new"
	Skill3ShortCutKeyBnsSimpleContext_DUEL_CAMERA_QUATER_NEW Skill3ShortCutKeyBnsSimpleContext = "duel-camera-quater-new"
	Skill3ShortCutKeyBnsSimpleContext_DUEL_CAMERA_ALPHA_NEW Skill3ShortCutKeyBnsSimpleContext = "duel-camera-alpha-new"
	Skill3ShortCutKeyBnsSimpleContext_DUEL_CAMERA_BETA_NEW Skill3ShortCutKeyBnsSimpleContext = "duel-camera-beta-new"
	Skill3ShortCutKeyBnsSimpleContext_DUEL_CAMERA_FREE_UP_NEW Skill3ShortCutKeyBnsSimpleContext = "duel-camera-free-up-new"
	Skill3ShortCutKeyBnsSimpleContext_DUEL_CAMERA_FREE_DOWN_NEW Skill3ShortCutKeyBnsSimpleContext = "duel-camera-free-down-new"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_GOODS_STORE Skill3ShortCutKeyBnsSimpleContext = "toggle-goods-store"
	Skill3ShortCutKeyBnsSimpleContext_ENTER_SKILL_TRAINING_ROOM Skill3ShortCutKeyBnsSimpleContext = "enter-skill-training-room"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_ARENA_ENTRANCE Skill3ShortCutKeyBnsSimpleContext = "toggle-arena-entrance"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_APPEARANCE_PICTORIAL Skill3ShortCutKeyBnsSimpleContext = "toggle-appearance-pictorial"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_HYBRID_MODE Skill3ShortCutKeyBnsSimpleContext = "toggle-hybrid-mode"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_PERSONAL_CUSTOMIZE Skill3ShortCutKeyBnsSimpleContext = "toggle-personal-customize"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_CONTEXT_SIMPLE_MODE Skill3ShortCutKeyBnsSimpleContext = "toggle-context-simple-mode"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_MENTORING Skill3ShortCutKeyBnsSimpleContext = "toggle-mentoring"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_PVP_ENABLE Skill3ShortCutKeyBnsSimpleContext = "toggle-pvp-enable"
	Skill3ShortCutKeyBnsSimpleContext_NOVA_EQUIP_SKILL_QUICK_SLOT Skill3ShortCutKeyBnsSimpleContext = "nova-equip-skill-quick-slot"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_ACCOUNT_CONTENTS Skill3ShortCutKeyBnsSimpleContext = "toggle-account-contents"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_CONTENTS_JOURNAL_2 Skill3ShortCutKeyBnsSimpleContext = "toggle-contents-journal-2"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_FISH_COLLECTING Skill3ShortCutKeyBnsSimpleContext = "toggle-fish-collecting"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_SLATE Skill3ShortCutKeyBnsSimpleContext = "toggle-slate"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_AUTO_MODE Skill3ShortCutKeyBnsSimpleContext = "toggle-auto-mode"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_AUTO_MODE_OPTION Skill3ShortCutKeyBnsSimpleContext = "toggle-auto-mode-option"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_AUTO_MODE_ENABLE_ITEM_SUPPORT Skill3ShortCutKeyBnsSimpleContext = "toggle-auto-mode-enable-item-support"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_PVP_DATA Skill3ShortCutKeyBnsSimpleContext = "toggle-pvp-data"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_RIDE_VEHICLE Skill3ShortCutKeyBnsSimpleContext = "toggle-ride-vehicle"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_MUSEUM Skill3ShortCutKeyBnsSimpleContext = "toggle-museum"
	Skill3ShortCutKeyBnsSimpleContext_EQUIP_SPARE_ITEM Skill3ShortCutKeyBnsSimpleContext = "equip-spare-item"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_CHAT_MINIMIZE Skill3ShortCutKeyBnsSimpleContext = "toggle-chat-minimize"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_RANKING2 Skill3ShortCutKeyBnsSimpleContext = "toggle-ranking2"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_GLYPH_INVENTORY Skill3ShortCutKeyBnsSimpleContext = "toggle-glyph-inventory"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_CONSTELLATION Skill3ShortCutKeyBnsSimpleContext = "toggle-constellation"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_SEALED_SCROLL Skill3ShortCutKeyBnsSimpleContext = "toggle-sealed-scroll"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_INTER_BATTLE_FIELD Skill3ShortCutKeyBnsSimpleContext = "toggle-inter-battle-field"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_WANTED_MISSION Skill3ShortCutKeyBnsSimpleContext = "toggle-wanted-mission"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_EXPEDITION Skill3ShortCutKeyBnsSimpleContext = "toggle-expedition"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_GAME_INFORMATION Skill3ShortCutKeyBnsSimpleContext = "toggle-game-information"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_MARK_MODE Skill3ShortCutKeyBnsSimpleContext = "toggle-mark-mode"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_RELIC_INVENTORY Skill3ShortCutKeyBnsSimpleContext = "toggle-relic-inventory"
	Skill3ShortCutKeyBnsSimpleContext_ZONE_EXIT Skill3ShortCutKeyBnsSimpleContext = "zone-exit"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_NEOPASS Skill3ShortCutKeyBnsSimpleContext = "toggle-neopass"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_NOTIFICATION_CENTER Skill3ShortCutKeyBnsSimpleContext = "toggle-notification-center"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_JOYPAD_LOCK_ON Skill3ShortCutKeyBnsSimpleContext = "toggle-joypad-lock-on"
	Skill3ShortCutKeyBnsSimpleContext_JOYPAD_DASH_BACKWARD Skill3ShortCutKeyBnsSimpleContext = "joypad-dash-backward"
	Skill3ShortCutKeyBnsSimpleContext_CLASSIC_CONTROL_MODE_LOCK_ON Skill3ShortCutKeyBnsSimpleContext = "classic-control-mode-lock-on"
	Skill3ShortCutKeyBnsSimpleContext_TOGGLE_VOICE_CHAT_MUTE Skill3ShortCutKeyBnsSimpleContext = "toggle-voice-chat-mute"
)

func (t *Skill3ShortCutKeyBnsSimpleContext) UnmarshalText(text []byte) error {
	*t = Skill3ShortCutKeyBnsSimpleContext(string(text))
	return nil
}


// Skill3UiCategory 枚举类型定义
type Skill3UiCategory string

const (
	Skill3UiCategory_DEFAULT Skill3UiCategory = "default"
	Skill3UiCategory_TARGET_NEAR Skill3UiCategory = "target-near"
	Skill3UiCategory_TARGET_FAR Skill3UiCategory = "target-far"
	Skill3UiCategory_TARGET_DOWN Skill3UiCategory = "target-down"
	Skill3UiCategory_TARGET_DISABLED Skill3UiCategory = "target-disabled"
	Skill3UiCategory_TARGET_IN_THE_AIR Skill3UiCategory = "target-in-the-air"
	Skill3UiCategory_TARGET_DODGE Skill3UiCategory = "target-dodge"
	Skill3UiCategory_TARGET_CARRYING Skill3UiCategory = "target-carrying"
	Skill3UiCategory_TAKEDOWN Skill3UiCategory = "takedown"
	Skill3UiCategory_DODGE_BY_COUNTER Skill3UiCategory = "dodge-by-counter"
	Skill3UiCategory_PARRY_BY_STEELBODY Skill3UiCategory = "parry-by-steelbody"
	Skill3UiCategory_HIT_WITH_HEAVYATTACK Skill3UiCategory = "hit-with-heavyattack"
	Skill3UiCategory_CAST_MAGNETIC_ENERGY Skill3UiCategory = "cast-magnetic-energy"
	Skill3UiCategory_PARRY_BY_BLOCKING Skill3UiCategory = "parry-by-blocking"
	Skill3UiCategory_AIRDASH Skill3UiCategory = "airdash"
)

func (t *Skill3UiCategory) UnmarshalText(text []byte) error {
	*t = Skill3UiCategory(string(text))
	return nil
}


// Skill3UiCategoryDisplayType 枚举类型定义
type Skill3UiCategoryDisplayType string

const (
	Skill3UiCategoryDisplayType_MAIN Skill3UiCategoryDisplayType = "main"
	Skill3UiCategoryDisplayType_SUB Skill3UiCategoryDisplayType = "sub"
)

func (t *Skill3UiCategoryDisplayType) UnmarshalText(text []byte) error {
	*t = Skill3UiCategoryDisplayType(string(text))
	return nil
}


// Skill3BulletEffectStartSkillFlow 枚举类型定义
type Skill3BulletEffectStartSkillFlow string

const (
	Skill3BulletEffectStartSkillFlow_NONE Skill3BulletEffectStartSkillFlow = "none"
	Skill3BulletEffectStartSkillFlow_CAST Skill3BulletEffectStartSkillFlow = "cast"
	Skill3BulletEffectStartSkillFlow_FIRE_1 Skill3BulletEffectStartSkillFlow = "fire-1"
	Skill3BulletEffectStartSkillFlow_EXEC_1 Skill3BulletEffectStartSkillFlow = "exec-1"
	Skill3BulletEffectStartSkillFlow_FIRE_2 Skill3BulletEffectStartSkillFlow = "fire-2"
	Skill3BulletEffectStartSkillFlow_EXEC_2 Skill3BulletEffectStartSkillFlow = "exec-2"
	Skill3BulletEffectStartSkillFlow_FIRE_3 Skill3BulletEffectStartSkillFlow = "fire-3"
	Skill3BulletEffectStartSkillFlow_EXEC_3 Skill3BulletEffectStartSkillFlow = "exec-3"
	Skill3BulletEffectStartSkillFlow_FIRE_4 Skill3BulletEffectStartSkillFlow = "fire-4"
	Skill3BulletEffectStartSkillFlow_EXEC_4 Skill3BulletEffectStartSkillFlow = "exec-4"
	Skill3BulletEffectStartSkillFlow_FIRE_5 Skill3BulletEffectStartSkillFlow = "fire-5"
	Skill3BulletEffectStartSkillFlow_EXEC_5 Skill3BulletEffectStartSkillFlow = "exec-5"
	Skill3BulletEffectStartSkillFlow_FINISH Skill3BulletEffectStartSkillFlow = "finish"
)

func (t *Skill3BulletEffectStartSkillFlow) UnmarshalText(text []byte) error {
	*t = Skill3BulletEffectStartSkillFlow(string(text))
	return nil
}


// Skill3ActiveSkill 子结构
type Skill3ActiveSkill struct {
	Attribute                               Skill3ActiveSkillAttribute `bns:"attribute;repeat:4;max:0;default:none" json:"attribute" xml:"attribute,attr"`
	Category                                Skill3ActiveSkillCategory `bns:"category;required:true;max:0" json:"category" xml:"category,attr"`
	Flowtype                                Skill3ActiveSkillFlowtype `bns:"flowtype;required:true;max:0" json:"flowtype" xml:"flowtype,attr"`
	SkillType                               Skill3ActiveSkillSkillType `bns:"skill-type;required:true;max:0" json:"skill-type" xml:"skill-type,attr"`
	Campfire                                string `bns:"campfire;max:0" json:"campfire" xml:"campfire,attr"`
	DashAttribute                           string `bns:"dash-attribute;required:true;max:0" json:"dash-attribute" xml:"dash-attribute,attr"`
	SitDown                                 bool `bns:"sit-down;max:0;default:n" json:"sit-down" xml:"sit-down,attr"`
	HostileType                             Skill3ActiveSkillHostileType `bns:"hostile-type;max:0;default:hostile" json:"hostile-type" xml:"hostile-type,attr"`
	TargetFilter                            string `bns:"target-filter;max:0" json:"target-filter" xml:"target-filter,attr"`
	GatherRange                             string `bns:"gather-range;required:true;max:0" json:"gather-range" xml:"gather-range,attr"`
	Hate                                    int16 `bns:"hate;max:10000;default:0" json:"hate" xml:"hate,attr"`
	Toggle                                  Skill3ActiveSkillToggle `bns:"toggle;max:0;default:none" json:"toggle" xml:"toggle,attr"`
	SwitchOffId                             string `bns:"switch-off-id;max:0" json:"switch-off-id" xml:"switch-off-id,attr"`
	PassiveEffect                           []string `bns:"passive-effect;repeat:8;max:0" json:"passive-effect" xml:"passive-effect,attr"`
	ResultControll                          string `bns:"result-controll;required:true;max:0" json:"result-controll" xml:"result-controll,attr"`
	SkillResultRule                         Skill3ActiveSkillSkillResultRule `bns:"skill-result-rule;max:0;default:decide-each" json:"skill-result-rule" xml:"skill-result-rule,attr"`
	AutoSkillResult                         Skill3ActiveSkillAutoSkillResult `bns:"auto-skill-result;max:0;default:none" json:"auto-skill-result" xml:"auto-skill-result,attr"`
	CancelByOverrideSkill                   Skill3ActiveSkillCancelByOverrideSkill `bns:"cancel-by-override-skill;max:0;default:none" json:"cancel-by-override-skill" xml:"cancel-by-override-skill,attr"`
	ComboDuration                           string `bns:"combo-duration;max:600000;default:3000" json:"combo-duration" xml:"combo-duration,attr"`
	SaveCombo                               bool `bns:"save-combo;max:0;default:y" json:"save-combo" xml:"save-combo,attr"`
	ChildrenSkill                           []string `bns:"children-skill;repeat:4;max:0" json:"children-skill" xml:"children-skill,attr"`
	ChildrenSkillYawPlusAngle               []int16 `bns:"children-skill-yaw-plus-angle;repeat:4;max:359;default:0" json:"children-skill-yaw-plus-angle" xml:"children-skill-yaw-plus-angle,attr"`
	CastCondition                           string `bns:"cast-condition;max:0" json:"cast-condition" xml:"cast-condition,attr"`
	CastDuration                            string `bns:"cast-duration;required:true;max:60000" json:"cast-duration" xml:"cast-duration,attr"`
	CastEffect                              []string `bns:"cast-effect;repeat:6;max:0" json:"cast-effect" xml:"cast-effect,attr"`
	CastEffectToMySummonedSummoner          []string `bns:"cast-effect-to-my-summoned-summoner;repeat:4;max:0" json:"cast-effect-to-my-summoned-summoner" xml:"cast-effect-to-my-summoned-summoner,attr"`
	ThrowLinkTarget                         bool `bns:"throw-link-target;max:0;default:n" json:"throw-link-target" xml:"throw-link-target,attr"`
	CastingDelay                            bool `bns:"casting-delay;max:0;default:y" json:"casting-delay" xml:"casting-delay,attr"`
	FireMiss                                bool `bns:"fire-miss;max:0;default:n" json:"fire-miss" xml:"fire-miss,attr"`
	IsConditionEventSkill                   bool `bns:"is-condition-event-skill;max:0;default:n" json:"is-condition-event-skill" xml:"is-condition-event-skill,attr"`
	GlobalRecycleGroup                      int8 `bns:"global-recycle-group;required:true;min:1;max:20" json:"global-recycle-group" xml:"global-recycle-group,attr"`
	GlobalRecycleGroupDuration              string `bns:"global-recycle-group-duration;max:6000000;default:0" json:"global-recycle-group-duration" xml:"global-recycle-group-duration,attr"`
	RecycleGroup                            Skill3ActiveSkillRecycleGroup `bns:"recycle-group;required:true;max:0" json:"recycle-group" xml:"recycle-group,attr"`
	RecycleGroupId                          int8 `bns:"recycle-group-id;required:true;min:1;max:65" json:"recycle-group-id" xml:"recycle-group-id,attr"`
	RecycleGroupDuration                    string `bns:"recycle-group-duration;max:86400000;default:0" json:"recycle-group-duration" xml:"recycle-group-duration,attr"`
	BoundRecycleGroup                       Skill3ActiveSkillBoundRecycleGroup `bns:"bound-recycle-group;required:true;max:0" json:"bound-recycle-group" xml:"bound-recycle-group,attr"`
	BoundRecycleGroupId                     int8 `bns:"bound-recycle-group-id;required:true;min:1;max:65" json:"bound-recycle-group-id" xml:"bound-recycle-group-id,attr"`
	ConsumeHpValue                          int16 `bns:"consume-hp-value;max:32767;default:0" json:"consume-hp-value" xml:"consume-hp-value,attr"`
	ConsumeHpType                           Skill3ActiveSkillConsumeHpType `bns:"consume-hp-type;max:0;default:point" json:"consume-hp-type" xml:"consume-hp-type,attr"`
	ConsumeSpValue                          []int16 `bns:"consume-sp-value;repeat:2;max:32767;default:0" json:"consume-sp-value" xml:"consume-sp-value,attr"`
	ConsumeSpType                           Skill3ActiveSkillConsumeSpType `bns:"consume-sp-type;repeat:2;max:0;default:point" json:"consume-sp-type" xml:"consume-sp-type,attr"`
	ConsumeSummonedHpValue                  int16 `bns:"consume-summoned-hp-value;max:32767;default:0" json:"consume-summoned-hp-value" xml:"consume-summoned-hp-value,attr"`
	ConsumeSummonedHpType                   Skill3ActiveSkillConsumeSummonedHpType `bns:"consume-summoned-hp-type;max:0;default:point" json:"consume-summoned-hp-type" xml:"consume-summoned-hp-type,attr"`
	TargetKillEffect                        []string `bns:"target-kill-effect;repeat:4;max:0" json:"target-kill-effect" xml:"target-kill-effect,attr"`
	GainStyleScore                          int16 `bns:"gain-style-score;min:-32768;max:32767;default:0" json:"gain-style-score" xml:"gain-style-score,attr"`
	MaxStyleScore                           int16 `bns:"max-style-score;min:-32768;max:32767;default:0" json:"max-style-score" xml:"max-style-score,attr"`
	StyleDuration                           string `bns:"style-duration;min:-2147483647;default:0" json:"style-duration" xml:"style-duration,attr"`
	ClearStyleScore                         bool `bns:"clear-style-score;max:0;default:n" json:"clear-style-score" xml:"clear-style-score,attr"`
	ReplaceTarget                           Skill3ActiveSkillReplaceTarget `bns:"replace-target;max:0;default:none" json:"replace-target" xml:"replace-target,attr"`
	FlowRepeat                              int8 `bns:"flow-repeat;min:1;max:5;default:1" json:"flow-repeat" xml:"flow-repeat,attr"`
	ExpandedFlowRepeatCount                 int8 `bns:"expanded-flow-repeat-count;max:20;default:0" json:"expanded-flow-repeat-count" xml:"expanded-flow-repeat-count,attr"`
	ExpandedFlowRepeatStartFlowStep         int8 `bns:"expanded-flow-repeat-start-flow-step;min:1;max:5;default:1" json:"expanded-flow-repeat-start-flow-step" xml:"expanded-flow-repeat-start-flow-step,attr"`
	CancelFlowRepeatNextSkill               string `bns:"cancel-flow-repeat-next-skill;max:0" json:"cancel-flow-repeat-next-skill" xml:"cancel-flow-repeat-next-skill,attr"`
	OccurrenceEventInExec                   []bool `bns:"occurrence-event-in-exec;repeat:5;max:0;default:y" json:"occurrence-event-in-exec" xml:"occurrence-event-in-exec,attr"`
	OccurrenceEventInTriggered              bool `bns:"occurrence-event-in-triggered;max:0;default:y" json:"occurrence-event-in-triggered" xml:"occurrence-event-in-triggered,attr"`
	OccurrenceUiSkillComboEventInExec       []bool `bns:"occurrence-ui-skill-combo-event-in-exec;repeat:5;max:0;default:n" json:"occurrence-ui-skill-combo-event-in-exec" xml:"occurrence-ui-skill-combo-event-in-exec,attr"`
	SwingCasterEffect1                      []string `bns:"swing-caster-effect-1;repeat:4;max:0" json:"swing-caster-effect-1" xml:"swing-caster-effect-1,attr"`
	SwingCasterEffect2                      []string `bns:"swing-caster-effect-2;repeat:4;max:0" json:"swing-caster-effect-2" xml:"swing-caster-effect-2,attr"`
	SwingCasterEffect3                      []string `bns:"swing-caster-effect-3;repeat:4;max:0" json:"swing-caster-effect-3" xml:"swing-caster-effect-3,attr"`
	SwingCasterEffect4                      []string `bns:"swing-caster-effect-4;repeat:4;max:0" json:"swing-caster-effect-4" xml:"swing-caster-effect-4,attr"`
	SwingCasterEffect5                      []string `bns:"swing-caster-effect-5;repeat:4;max:0" json:"swing-caster-effect-5" xml:"swing-caster-effect-5,attr"`
	ExecCasterEffect1                       []string `bns:"exec-caster-effect-1;repeat:4;max:0" json:"exec-caster-effect-1" xml:"exec-caster-effect-1,attr"`
	ExecCasterEffect2                       []string `bns:"exec-caster-effect-2;repeat:4;max:0" json:"exec-caster-effect-2" xml:"exec-caster-effect-2,attr"`
	ExecCasterEffect3                       []string `bns:"exec-caster-effect-3;repeat:4;max:0" json:"exec-caster-effect-3" xml:"exec-caster-effect-3,attr"`
	ExecCasterEffect4                       []string `bns:"exec-caster-effect-4;repeat:4;max:0" json:"exec-caster-effect-4" xml:"exec-caster-effect-4,attr"`
	ExecCasterEffect5                       []string `bns:"exec-caster-effect-5;repeat:4;max:0" json:"exec-caster-effect-5" xml:"exec-caster-effect-5,attr"`
	ExecCasterEffectTrigger                 []string `bns:"exec-caster-effect-trigger;repeat:4;max:0" json:"exec-caster-effect-trigger" xml:"exec-caster-effect-trigger,attr"`
	ExecCasterEffectSkillResult1            Skill3ActiveSkillExecCasterEffectSkillResult1 `bns:"exec-caster-effect-skill-result-1;repeat:4;max:0;default:all" json:"exec-caster-effect-skill-result-1" xml:"exec-caster-effect-skill-result-1,attr"`
	ExecCasterEffectSkillResult2            Skill3ActiveSkillExecCasterEffectSkillResult2 `bns:"exec-caster-effect-skill-result-2;repeat:4;max:0;default:all" json:"exec-caster-effect-skill-result-2" xml:"exec-caster-effect-skill-result-2,attr"`
	ExecCasterEffectSkillResult3            Skill3ActiveSkillExecCasterEffectSkillResult3 `bns:"exec-caster-effect-skill-result-3;repeat:4;max:0;default:all" json:"exec-caster-effect-skill-result-3" xml:"exec-caster-effect-skill-result-3,attr"`
	ExecCasterEffectSkillResult4            Skill3ActiveSkillExecCasterEffectSkillResult4 `bns:"exec-caster-effect-skill-result-4;repeat:4;max:0;default:all" json:"exec-caster-effect-skill-result-4" xml:"exec-caster-effect-skill-result-4,attr"`
	ExecCasterEffectSkillResult5            Skill3ActiveSkillExecCasterEffectSkillResult5 `bns:"exec-caster-effect-skill-result-5;repeat:4;max:0;default:all" json:"exec-caster-effect-skill-result-5" xml:"exec-caster-effect-skill-result-5,attr"`
	ExecCasterEffectSkillResultTrigger      Skill3ActiveSkillExecCasterEffectSkillResultTrigger `bns:"exec-caster-effect-skill-result-trigger;repeat:4;max:0;default:all" json:"exec-caster-effect-skill-result-trigger" xml:"exec-caster-effect-skill-result-trigger,attr"`
	StopSkillEventOnResult                  bool `bns:"stop-skill-event-on-result;max:0;default:y" json:"stop-skill-event-on-result" xml:"stop-skill-event-on-result,attr"`
	StopSkillResultCriticalHit              bool `bns:"stop-skill-result-critical-hit;max:0;default:n" json:"stop-skill-result-critical-hit" xml:"stop-skill-result-critical-hit,attr"`
	StopNextSkillCriticalHit                string `bns:"stop-next-skill-critical-hit;max:0" json:"stop-next-skill-critical-hit" xml:"stop-next-skill-critical-hit,attr"`
	StopSkillResultHit                      bool `bns:"stop-skill-result-hit;max:0;default:n" json:"stop-skill-result-hit" xml:"stop-skill-result-hit,attr"`
	StopNextSkillHit                        string `bns:"stop-next-skill-hit;max:0" json:"stop-next-skill-hit" xml:"stop-next-skill-hit,attr"`
	StopSkillResultParry                    bool `bns:"stop-skill-result-parry;max:0;default:n" json:"stop-skill-result-parry" xml:"stop-skill-result-parry,attr"`
	StopNextSkillParry                      string `bns:"stop-next-skill-parry;max:0" json:"stop-next-skill-parry" xml:"stop-next-skill-parry,attr"`
	StopSkillResultPerfectParry             bool `bns:"stop-skill-result-perfect-parry;max:0;default:n" json:"stop-skill-result-perfect-parry" xml:"stop-skill-result-perfect-parry,attr"`
	StopNextSkillPerfectParry               string `bns:"stop-next-skill-perfect-parry;max:0" json:"stop-next-skill-perfect-parry" xml:"stop-next-skill-perfect-parry,attr"`
	StopSkillResultCounter                  bool `bns:"stop-skill-result-counter;max:0;default:n" json:"stop-skill-result-counter" xml:"stop-skill-result-counter,attr"`
	StopNextSkillCounter                    string `bns:"stop-next-skill-counter;max:0" json:"stop-next-skill-counter" xml:"stop-next-skill-counter,attr"`
	StopSkillResultBounce                   bool `bns:"stop-skill-result-bounce;max:0;default:n" json:"stop-skill-result-bounce" xml:"stop-skill-result-bounce,attr"`
	StopNextSkillBounce                     string `bns:"stop-next-skill-bounce;max:0" json:"stop-next-skill-bounce" xml:"stop-next-skill-bounce,attr"`
	StopSkillResultMiss                     bool `bns:"stop-skill-result-miss;max:0;default:n" json:"stop-skill-result-miss" xml:"stop-skill-result-miss,attr"`
	StopNextSkillMiss                       string `bns:"stop-next-skill-miss;max:0" json:"stop-next-skill-miss" xml:"stop-next-skill-miss,attr"`
	StopSkillResultDodge                    bool `bns:"stop-skill-result-dodge;max:0;default:n" json:"stop-skill-result-dodge" xml:"stop-skill-result-dodge,attr"`
	StopNextSkillDodge                      string `bns:"stop-next-skill-dodge;max:0" json:"stop-next-skill-dodge" xml:"stop-next-skill-dodge,attr"`
	PerfectDodge                            Skill3ActiveSkillPerfectDodge `bns:"perfect-dodge;max:0;default:none" json:"perfect-dodge" xml:"perfect-dodge,attr"`
	PerfectDodgeGatherRange                 string `bns:"perfect-dodge-gather-range;max:0" json:"perfect-dodge-gather-range" xml:"perfect-dodge-gather-range,attr"`
	PerfectDodgeValidDuration               []string `bns:"perfect-dodge-valid-duration;repeat:5;min:-2147483647;default:0" json:"perfect-dodge-valid-duration" xml:"perfect-dodge-valid-duration,attr"`
	PerfectDodgeSuccessEffect               string `bns:"perfect-dodge-success-effect;max:0" json:"perfect-dodge-success-effect" xml:"perfect-dodge-success-effect,attr"`
	SwingDuration1                          string `bns:"swing-duration-1;max:60000;default:0" json:"swing-duration-1" xml:"swing-duration-1,attr"`
	FlySpeed1                               models.Velocity `bns:"fly-speed-1;max:80000;default:0" json:"fly-speed-1" xml:"fly-speed-1,attr"`
	ExecDuration1                           string `bns:"exec-duration-1;max:360000;default:0" json:"exec-duration-1" xml:"exec-duration-1,attr"`
	ExecGatherType1                         Skill3ActiveSkillExecGatherType1 `bns:"exec-gather-type-1;max:0;default:target" json:"exec-gather-type-1" xml:"exec-gather-type-1,attr"`
	ExecNegationDirGather1                  bool `bns:"exec-negation-dir-gather-1;max:0;default:n" json:"exec-negation-dir-gather-1" xml:"exec-negation-dir-gather-1,attr"`
	ExecTargetAngle1                        int16 `bns:"exec-target-angle-1;max:359;default:0" json:"exec-target-angle-1" xml:"exec-target-angle-1,attr"`
	ExecTargetOffsetAngle1                  int16 `bns:"exec-target-offset-angle-1;max:359;default:0" json:"exec-target-offset-angle-1" xml:"exec-target-offset-angle-1,attr"`
	ExecTargetOffsetDistance1               models.Distance `bns:"exec-target-offset-distance-1;min:-32768;max:32767;default:0" json:"exec-target-offset-distance-1" xml:"exec-target-offset-distance-1,attr"`
	ExecEffect1                             []string `bns:"exec-effect-1;repeat:8;max:0" json:"exec-effect-1" xml:"exec-effect-1,attr"`
	ReturnSpeed1                            models.Velocity `bns:"return-speed-1;max:80000;default:0" json:"return-speed-1" xml:"return-speed-1,attr"`
	ReturnDuration1                         string `bns:"return-duration-1;max:60000;default:0" json:"return-duration-1" xml:"return-duration-1,attr"`
	SwingDuration2                          string `bns:"swing-duration-2;max:60000;default:0" json:"swing-duration-2" xml:"swing-duration-2,attr"`
	FlySpeed2                               models.Velocity `bns:"fly-speed-2;max:80000;default:0" json:"fly-speed-2" xml:"fly-speed-2,attr"`
	ExecDuration2                           string `bns:"exec-duration-2;max:360000;default:0" json:"exec-duration-2" xml:"exec-duration-2,attr"`
	ExecGatherType2                         Skill3ActiveSkillExecGatherType2 `bns:"exec-gather-type-2;max:0;default:target" json:"exec-gather-type-2" xml:"exec-gather-type-2,attr"`
	ExecNegationDirGather2                  bool `bns:"exec-negation-dir-gather-2;max:0;default:n" json:"exec-negation-dir-gather-2" xml:"exec-negation-dir-gather-2,attr"`
	ExecTargetAngle2                        int16 `bns:"exec-target-angle-2;max:359;default:0" json:"exec-target-angle-2" xml:"exec-target-angle-2,attr"`
	ExecTargetOffsetAngle2                  int16 `bns:"exec-target-offset-angle-2;max:359;default:0" json:"exec-target-offset-angle-2" xml:"exec-target-offset-angle-2,attr"`
	ExecTargetOffsetDistance2               models.Distance `bns:"exec-target-offset-distance-2;min:-32768;max:32767;default:0" json:"exec-target-offset-distance-2" xml:"exec-target-offset-distance-2,attr"`
	ExecEffect2                             []string `bns:"exec-effect-2;repeat:8;max:0" json:"exec-effect-2" xml:"exec-effect-2,attr"`
	ReturnSpeed2                            models.Velocity `bns:"return-speed-2;max:80000;default:0" json:"return-speed-2" xml:"return-speed-2,attr"`
	ReturnDuration2                         string `bns:"return-duration-2;max:60000;default:0" json:"return-duration-2" xml:"return-duration-2,attr"`
	SwingDuration3                          string `bns:"swing-duration-3;max:60000;default:0" json:"swing-duration-3" xml:"swing-duration-3,attr"`
	FlySpeed3                               models.Velocity `bns:"fly-speed-3;max:80000;default:0" json:"fly-speed-3" xml:"fly-speed-3,attr"`
	ExecDuration3                           string `bns:"exec-duration-3;max:360000;default:0" json:"exec-duration-3" xml:"exec-duration-3,attr"`
	ExecGatherType3                         Skill3ActiveSkillExecGatherType3 `bns:"exec-gather-type-3;max:0;default:target" json:"exec-gather-type-3" xml:"exec-gather-type-3,attr"`
	ExecNegationDirGather3                  bool `bns:"exec-negation-dir-gather-3;max:0;default:n" json:"exec-negation-dir-gather-3" xml:"exec-negation-dir-gather-3,attr"`
	ExecTargetAngle3                        int16 `bns:"exec-target-angle-3;max:359;default:0" json:"exec-target-angle-3" xml:"exec-target-angle-3,attr"`
	ExecTargetOffsetAngle3                  int16 `bns:"exec-target-offset-angle-3;max:359;default:0" json:"exec-target-offset-angle-3" xml:"exec-target-offset-angle-3,attr"`
	ExecTargetOffsetDistance3               models.Distance `bns:"exec-target-offset-distance-3;min:-32768;max:32767;default:0" json:"exec-target-offset-distance-3" xml:"exec-target-offset-distance-3,attr"`
	ExecEffect3                             []string `bns:"exec-effect-3;repeat:8;max:0" json:"exec-effect-3" xml:"exec-effect-3,attr"`
	ReturnSpeed3                            models.Velocity `bns:"return-speed-3;max:80000;default:0" json:"return-speed-3" xml:"return-speed-3,attr"`
	ReturnDuration3                         string `bns:"return-duration-3;max:60000;default:0" json:"return-duration-3" xml:"return-duration-3,attr"`
	SwingDuration4                          string `bns:"swing-duration-4;max:60000;default:0" json:"swing-duration-4" xml:"swing-duration-4,attr"`
	FlySpeed4                               models.Velocity `bns:"fly-speed-4;max:80000;default:0" json:"fly-speed-4" xml:"fly-speed-4,attr"`
	ExecDuration4                           string `bns:"exec-duration-4;max:360000;default:0" json:"exec-duration-4" xml:"exec-duration-4,attr"`
	ExecGatherType4                         Skill3ActiveSkillExecGatherType4 `bns:"exec-gather-type-4;max:0;default:target" json:"exec-gather-type-4" xml:"exec-gather-type-4,attr"`
	ExecNegationDirGather4                  bool `bns:"exec-negation-dir-gather-4;max:0;default:n" json:"exec-negation-dir-gather-4" xml:"exec-negation-dir-gather-4,attr"`
	ExecTargetAngle4                        int16 `bns:"exec-target-angle-4;max:359;default:0" json:"exec-target-angle-4" xml:"exec-target-angle-4,attr"`
	ExecTargetOffsetAngle4                  int16 `bns:"exec-target-offset-angle-4;max:359;default:0" json:"exec-target-offset-angle-4" xml:"exec-target-offset-angle-4,attr"`
	ExecTargetOffsetDistance4               models.Distance `bns:"exec-target-offset-distance-4;min:-32768;max:32767;default:0" json:"exec-target-offset-distance-4" xml:"exec-target-offset-distance-4,attr"`
	ExecEffect4                             []string `bns:"exec-effect-4;repeat:8;max:0" json:"exec-effect-4" xml:"exec-effect-4,attr"`
	ReturnSpeed4                            models.Velocity `bns:"return-speed-4;max:80000;default:0" json:"return-speed-4" xml:"return-speed-4,attr"`
	ReturnDuration4                         string `bns:"return-duration-4;max:60000;default:0" json:"return-duration-4" xml:"return-duration-4,attr"`
	SwingDuration5                          string `bns:"swing-duration-5;max:60000;default:0" json:"swing-duration-5" xml:"swing-duration-5,attr"`
	FlySpeed5                               models.Velocity `bns:"fly-speed-5;max:80000;default:0" json:"fly-speed-5" xml:"fly-speed-5,attr"`
	ExecDuration5                           string `bns:"exec-duration-5;max:360000;default:0" json:"exec-duration-5" xml:"exec-duration-5,attr"`
	ExecGatherType5                         Skill3ActiveSkillExecGatherType5 `bns:"exec-gather-type-5;max:0;default:target" json:"exec-gather-type-5" xml:"exec-gather-type-5,attr"`
	ExecNegationDirGather5                  bool `bns:"exec-negation-dir-gather-5;max:0;default:n" json:"exec-negation-dir-gather-5" xml:"exec-negation-dir-gather-5,attr"`
	ExecTargetAngle5                        int16 `bns:"exec-target-angle-5;max:359;default:0" json:"exec-target-angle-5" xml:"exec-target-angle-5,attr"`
	ExecTargetOffsetAngle5                  int16 `bns:"exec-target-offset-angle-5;max:359;default:0" json:"exec-target-offset-angle-5" xml:"exec-target-offset-angle-5,attr"`
	ExecTargetOffsetDistance5               models.Distance `bns:"exec-target-offset-distance-5;min:-32768;max:32767;default:0" json:"exec-target-offset-distance-5" xml:"exec-target-offset-distance-5,attr"`
	ExecEffect5                             []string `bns:"exec-effect-5;repeat:8;max:0" json:"exec-effect-5" xml:"exec-effect-5,attr"`
	ReturnSpeed5                            models.Velocity `bns:"return-speed-5;max:80000;default:0" json:"return-speed-5" xml:"return-speed-5,attr"`
	ReturnDuration5                         string `bns:"return-duration-5;max:60000;default:0" json:"return-duration-5" xml:"return-duration-5,attr"`
	TriggerGatherType                       Skill3ActiveSkillTriggerGatherType `bns:"trigger-gather-type;max:0;default:target" json:"trigger-gather-type" xml:"trigger-gather-type,attr"`
	TriggerNegationDirGather                bool `bns:"trigger-negation-dir-gather;max:0;default:n" json:"trigger-negation-dir-gather" xml:"trigger-negation-dir-gather,attr"`
	TriggerEffect                           []string `bns:"trigger-effect;repeat:8;max:0" json:"trigger-effect" xml:"trigger-effect,attr"`
	TriggerPrevSkill                        string `bns:"trigger-prev-skill;max:0" json:"trigger-prev-skill" xml:"trigger-prev-skill,attr"`
	TriggerPrevSkillId                      int32 `bns:"trigger-prev-skill-id;min:-2147483647;default:0" json:"trigger-prev-skill-id" xml:"trigger-prev-skill-id,attr"`
	SuccessionPrevSkill                     string `bns:"succession-prev-skill;max:0" json:"succession-prev-skill" xml:"succession-prev-skill,attr"`
	SuccessionPrevSkillId                   int32 `bns:"succession-prev-skill-id;min:-2147483647;default:0" json:"succession-prev-skill-id" xml:"succession-prev-skill-id,attr"`
	ApplySealedDungeonSkillDuration         bool `bns:"apply-sealed-dungeon-skill-duration;max:0;default:n" json:"apply-sealed-dungeon-skill-duration" xml:"apply-sealed-dungeon-skill-duration,attr"`
	SimultaneousGroup                       Skill3ActiveSkillSimultaneousGroup `bns:"simultaneous-group;required:true;max:0" json:"simultaneous-group" xml:"simultaneous-group,attr"`
	UnnecessaryAcquired                     bool `bns:"unnecessary-acquired;max:0;default:n" json:"unnecessary-acquired" xml:"unnecessary-acquired,attr"`
	GatherViewIndex                         int8 `bns:"gather-view-index;min:1;max:5;default:1" json:"gather-view-index" xml:"gather-view-index,attr"`
	RecommendPriority                       int16 `bns:"recommend-priority;min:-32768;max:32767;default:0" json:"recommend-priority" xml:"recommend-priority,attr"`
	RecommendDistance                       models.Distance `bns:"recommend-distance;min:-32768;max:32767;default:0" json:"recommend-distance" xml:"recommend-distance,attr"`
	RecommendDistanceMin                    models.Distance `bns:"recommend-distance-min;min:-32768;max:32767;default:0" json:"recommend-distance-min" xml:"recommend-distance-min,attr"`
	RecommendDistanceMax                    models.Distance `bns:"recommend-distance-max;min:-32768;max:32767;default:0" json:"recommend-distance-max" xml:"recommend-distance-max,attr"`
	BossResistibleSkillType                 Skill3ActiveSkillBossResistibleSkillType `bns:"boss-resistible-skill-type;repeat:5;max:0;default:none" json:"boss-resistible-skill-type" xml:"boss-resistible-skill-type,attr"`
	BossResistibleSkillMessage              string `bns:"boss-resistible-skill-message;max:0" json:"boss-resistible-skill-message" xml:"boss-resistible-skill-message,attr"`
	BossResistanceSkillCast                 Skill3ActiveSkillBossResistanceSkillCast `bns:"boss-resistance-skill-cast;max:0;default:none" json:"boss-resistance-skill-cast" xml:"boss-resistance-skill-cast,attr"`
	BossResistanceSkillExec                 Skill3ActiveSkillBossResistanceSkillExec `bns:"boss-resistance-skill-exec;max:0;default:none" json:"boss-resistance-skill-exec" xml:"boss-resistance-skill-exec,attr"`
	BossResistanceSkillFinish               Skill3ActiveSkillBossResistanceSkillFinish `bns:"boss-resistance-skill-finish;max:0;default:none" json:"boss-resistance-skill-finish" xml:"boss-resistance-skill-finish,attr"`
	BossResistanceSkillTimeOffset           string `bns:"boss-resistance-skill-time-offset;max:600000;default:0" json:"boss-resistance-skill-time-offset" xml:"boss-resistance-skill-time-offset,attr"`
	ResetBossResistanceSkill                bool `bns:"reset-boss-resistance-skill;max:0;default:y" json:"reset-boss-resistance-skill" xml:"reset-boss-resistance-skill,attr"`
	ResistanceSkillType                     Skill3ActiveSkillResistanceSkillType `bns:"resistance-skill-type;max:0;default:none" json:"resistance-skill-type" xml:"resistance-skill-type,attr"`
	ResistanceSkillPriority                 int16 `bns:"resistance-skill-priority;min:-32768;max:32767;default:0" json:"resistance-skill-priority" xml:"resistance-skill-priority,attr"`
	AutoCombatApproachSkill                 int16 `bns:"auto-combat-approach-skill;min:-32768;max:32767;default:0" json:"auto-combat-approach-skill" xml:"auto-combat-approach-skill,attr"`
	AutoCombatCannotOverride                bool `bns:"auto-combat-cannot-override;max:0;default:n" json:"auto-combat-cannot-override" xml:"auto-combat-cannot-override,attr"`
	AutoCombatNpcResistibleSkillType        Skill3ActiveSkillAutoCombatNpcResistibleSkillType `bns:"auto-combat-npc-resistible-skill-type;repeat:5;max:0;default:none" json:"auto-combat-npc-resistible-skill-type" xml:"auto-combat-npc-resistible-skill-type,attr"`
	AutoCombatNpcResistanceSkillExec        Skill3ActiveSkillAutoCombatNpcResistanceSkillExec `bns:"auto-combat-npc-resistance-skill-exec;max:0;default:none" json:"auto-combat-npc-resistance-skill-exec" xml:"auto-combat-npc-resistance-skill-exec,attr"`
	AutoCombatNpcResistanceSkillTimeOffset  string `bns:"auto-combat-npc-resistance-skill-time-offset;max:600000;default:0" json:"auto-combat-npc-resistance-skill-time-offset" xml:"auto-combat-npc-resistance-skill-time-offset,attr"`
	AutoCombatResistanceSkillType           Skill3ActiveSkillAutoCombatResistanceSkillType `bns:"auto-combat-resistance-skill-type;max:0;default:none" json:"auto-combat-resistance-skill-type" xml:"auto-combat-resistance-skill-type,attr"`
	AutoCombatResistanceSkillPriority       int16 `bns:"auto-combat-resistance-skill-priority;min:-32768;max:32767;default:0" json:"auto-combat-resistance-skill-priority" xml:"auto-combat-resistance-skill-priority,attr"`
	DeactiveOnSkillFail                     bool `bns:"deactive-on-skill-fail;max:0;default:n" json:"deactive-on-skill-fail" xml:"deactive-on-skill-fail,attr"`
	DeactiveOnSkillFailDuration             string `bns:"deactive-on-skill-fail-duration;min:1000;max:5000;default:1000" json:"deactive-on-skill-fail-duration" xml:"deactive-on-skill-fail-duration,attr"`
	SkipDamageSplit                         bool `bns:"skip-damage-split;max:0;default:n" json:"skip-damage-split" xml:"skip-damage-split,attr"`
	CatchCastingTargetAnim                  string `bns:"catch-casting-target-anim;max:256" json:"catch-casting-target-anim" xml:"catch-casting-target-anim,attr"`
	CatchAttachCasterAnim                   string `bns:"catch-attach-caster-anim;max:256" json:"catch-attach-caster-anim" xml:"catch-attach-caster-anim,attr"`
	CatchAttachTargetAnim                   string `bns:"catch-attach-target-anim;max:256" json:"catch-attach-target-anim" xml:"catch-attach-target-anim,attr"`
	CatchDetachCasterAnim                   string `bns:"catch-detach-caster-anim;max:256" json:"catch-detach-caster-anim" xml:"catch-detach-caster-anim,attr"`
	CatchDetachTargetAnim                   string `bns:"catch-detach-target-anim;max:256" json:"catch-detach-target-anim" xml:"catch-detach-target-anim,attr"`
	CatchDetachTargetLandingAnim            string `bns:"catch-detach-target-landing-anim;max:256" json:"catch-detach-target-landing-anim" xml:"catch-detach-target-landing-anim,attr"`
	PhantomEndType                          Skill3ActiveSkillPhantomEndType `bns:"phantom-end-type;max:0;default:none" json:"phantom-end-type" xml:"phantom-end-type,attr"`
	SummonedWeaponType                      Skill3ActiveSkillSummonedWeaponType `bns:"summoned-weapon-type;max:0;default:summoned-none" json:"summoned-weapon-type" xml:"summoned-weapon-type,attr"`
	OverrideSkill                           bool `bns:"override-skill;max:0;default:y" json:"override-skill" xml:"override-skill,attr"`
	GroundType                              Skill3ActiveSkillGroundType `bns:"ground-type;max:0;default:ground" json:"ground-type" xml:"ground-type,attr"`
	UiShowForceInstantRecycle               bool `bns:"ui-show-force-instant-recycle;max:0;default:n" json:"ui-show-force-instant-recycle" xml:"ui-show-force-instant-recycle,attr"`
	UiShowRecycle                           bool `bns:"ui-show-recycle;max:0;default:n" json:"ui-show-recycle" xml:"ui-show-recycle,attr"`
	UiShowRecycleSimpleContextMode          bool `bns:"ui-show-recycle-simple-context-mode;max:0;default:n" json:"ui-show-recycle-simple-context-mode" xml:"ui-show-recycle-simple-context-mode,attr"`
	UiRecycleIcon                           models.Icon `bns:"ui-recycle-icon;max:32767" json:"ui-recycle-icon" xml:"ui-recycle-icon,attr"`
	UiRecycleName                           string `bns:"ui-recycle-name;max:0" json:"ui-recycle-name" xml:"ui-recycle-name,attr"`
	UiRecycleDescription                    string `bns:"ui-recycle-description;max:0" json:"ui-recycle-description" xml:"ui-recycle-description,attr"`
	UiSpHealValue                           int16 `bns:"ui-sp-heal-value;max:32767;default:0" json:"ui-sp-heal-value" xml:"ui-sp-heal-value,attr"`
	UiSpHealType                            Skill3ActiveSkillUiSpHealType `bns:"ui-sp-heal-type;max:0;default:point" json:"ui-sp-heal-type" xml:"ui-sp-heal-type,attr"`
	CastingTarget                           Skill3ActiveSkillCastingTarget `bns:"casting-target;max:0;default:none" json:"casting-target" xml:"casting-target,attr"`
	AttachBoneType                          Skill3ActiveSkillAttachBoneType `bns:"attach-bone-type;max:0;default:none" json:"attach-bone-type" xml:"attach-bone-type,attr"`
	CasterAttachBone                        string `bns:"caster-attach-bone;max:100" json:"caster-attach-bone" xml:"caster-attach-bone,attr"`
	TargetAttachBone                        string `bns:"target-attach-bone;max:100" json:"target-attach-bone" xml:"target-attach-bone,attr"`
	AttachBoneExecStep                      int8 `bns:"attach-bone-exec-step;max:5;default:0" json:"attach-bone-exec-step" xml:"attach-bone-exec-step,attr"`
	DetachBoneExecStep                      int8 `bns:"detach-bone-exec-step;max:5;default:0" json:"detach-bone-exec-step" xml:"detach-bone-exec-step,attr"`
	MeshHideExecStep                        int8 `bns:"mesh-hide-exec-step;min:-1;max:5;default:-1" json:"mesh-hide-exec-step" xml:"mesh-hide-exec-step,attr"`
	UiNextCombo                             int32 `bns:"ui-next-combo;min:1;max:200000000" json:"ui-next-combo" xml:"ui-next-combo,attr"`
	ComboStartPointFlag                     int8 `bns:"combo-start-point-flag;min:-128;max:127;default:0" json:"combo-start-point-flag" xml:"combo-start-point-flag,attr"`
	SummonedAttack                          bool `bns:"summoned-attack;max:0;default:y" json:"summoned-attack" xml:"summoned-attack,attr"`
	SummonedIsRecall                        bool `bns:"summoned-is-recall;max:0;default:n" json:"summoned-is-recall" xml:"summoned-is-recall,attr"`
	SummonedIsTargetChange                  bool `bns:"summoned-is-target-change;max:0;default:n" json:"summoned-is-target-change" xml:"summoned-is-target-change,attr"`
	SummonedIsTargetSwoon                   bool `bns:"summoned-is-target-swoon;max:0;default:n" json:"summoned-is-target-swoon" xml:"summoned-is-target-swoon,attr"`
	UiShowEffectStack                       string `bns:"ui-show-effect-stack;max:0" json:"ui-show-effect-stack" xml:"ui-show-effect-stack,attr"`
	UseSkillMessage                         bool `bns:"use-skill-message;max:0;default:false" json:"use-skill-message" xml:"use-skill-message,attr"`
	OverrideLevel                           int8 `bns:"override-level;max:127;default:0" json:"override-level" xml:"override-level,attr"`
	OverrideAvailableLevel                  int8 `bns:"override-available-level;max:127;default:0" json:"override-available-level" xml:"override-available-level,attr"`
	OverrideGroup                           []int8 `bns:"override-group;repeat:5;max:10;default:0" json:"override-group" xml:"override-group,attr"`
	OverrideGroupBitFlags                   int32 `bns:"override-group-bit-flags;default:0" json:"override-group-bit-flags" xml:"override-group-bit-flags,attr"`
	ForceHitShowPlay                        bool `bns:"force-hit-show-play;max:0;default:n" json:"force-hit-show-play" xml:"force-hit-show-play,attr"`
	BaseSkill                               bool `bns:"base-skill;max:0;default:n" json:"base-skill" xml:"base-skill,attr"`
	HideOtherEffectShow                     bool `bns:"hide-other-effect-show;max:0;default:n" json:"hide-other-effect-show" xml:"hide-other-effect-show,attr"`
}

// Skill3ActiveSkillAttribute 枚举类型定义
type Skill3ActiveSkillAttribute string

const (
	Skill3ActiveSkillAttribute_NONE Skill3ActiveSkillAttribute = "none"
	Skill3ActiveSkillAttribute_막기 Skill3ActiveSkillAttribute = "막기"
	Skill3ActiveSkillAttribute_반격 Skill3ActiveSkillAttribute = "반격"
	Skill3ActiveSkillAttribute_튕기기 Skill3ActiveSkillAttribute = "튕기기"
	Skill3ActiveSkillAttribute_방어행동 Skill3ActiveSkillAttribute = "방어행동"
	Skill3ActiveSkillAttribute_대쉬 Skill3ActiveSkillAttribute = "대쉬"
	Skill3ActiveSkillAttribute_이동 Skill3ActiveSkillAttribute = "이동"
	Skill3ActiveSkillAttribute_회피 Skill3ActiveSkillAttribute = "회피"
	Skill3ActiveSkillAttribute_다운 Skill3ActiveSkillAttribute = "다운"
	Skill3ActiveSkillAttribute_넉백 Skill3ActiveSkillAttribute = "넉백"
	Skill3ActiveSkillAttribute_기절 Skill3ActiveSkillAttribute = "기절"
	Skill3ActiveSkillAttribute_그로기 Skill3ActiveSkillAttribute = "그로기"
	Skill3ActiveSkillAttribute_공중 Skill3ActiveSkillAttribute = "공중"
	Skill3ActiveSkillAttribute_행동불가 Skill3ActiveSkillAttribute = "행동불가"
	Skill3ActiveSkillAttribute_이동불가 Skill3ActiveSkillAttribute = "이동불가"
	Skill3ActiveSkillAttribute_다운대응 Skill3ActiveSkillAttribute = "다운대응"
	Skill3ActiveSkillAttribute_막기조건 Skill3ActiveSkillAttribute = "막기조건"
	Skill3ActiveSkillAttribute_회피조건 Skill3ActiveSkillAttribute = "회피조건"
	Skill3ActiveSkillAttribute_치명타조건 Skill3ActiveSkillAttribute = "치명타조건"
	Skill3ActiveSkillAttribute_연계기 Skill3ActiveSkillAttribute = "연계기"
	Skill3ActiveSkillAttribute_스탠스 Skill3ActiveSkillAttribute = "스탠스"
	Skill3ActiveSkillAttribute_회복 Skill3ActiveSkillAttribute = "회복"
	Skill3ActiveSkillAttribute_게이지회복 Skill3ActiveSkillAttribute = "게이지회복"
	Skill3ActiveSkillAttribute_부활 Skill3ActiveSkillAttribute = "부활"
	Skill3ActiveSkillAttribute_지원 Skill3ActiveSkillAttribute = "지원"
	Skill3ActiveSkillAttribute_즉시시전 Skill3ActiveSkillAttribute = "즉시시전"
	Skill3ActiveSkillAttribute_캐스팅 Skill3ActiveSkillAttribute = "캐스팅"
	Skill3ActiveSkillAttribute_가드브레이크 Skill3ActiveSkillAttribute = "가드브레이크"
	Skill3ActiveSkillAttribute_발사체 Skill3ActiveSkillAttribute = "발사체"
	Skill3ActiveSkillAttribute_발사체2 Skill3ActiveSkillAttribute = "발사체2"
	Skill3ActiveSkillAttribute_제압 Skill3ActiveSkillAttribute = "제압"
	Skill3ActiveSkillAttribute_관절기 Skill3ActiveSkillAttribute = "관절기"
	Skill3ActiveSkillAttribute_장악 Skill3ActiveSkillAttribute = "장악"
	Skill3ActiveSkillAttribute_비인간장악 Skill3ActiveSkillAttribute = "비인간장악"
	Skill3ActiveSkillAttribute_흡공 Skill3ActiveSkillAttribute = "흡공"
	Skill3ActiveSkillAttribute_제압대응 Skill3ActiveSkillAttribute = "제압대응"
	Skill3ActiveSkillAttribute_장악대응 Skill3ActiveSkillAttribute = "장악대응"
	Skill3ActiveSkillAttribute_흡공대응 Skill3ActiveSkillAttribute = "흡공대응"
	Skill3ActiveSkillAttribute_해제 Skill3ActiveSkillAttribute = "해제"
	Skill3ActiveSkillAttribute_독 Skill3ActiveSkillAttribute = "독"
	Skill3ActiveSkillAttribute_쿨타임 Skill3ActiveSkillAttribute = "쿨타임"
	Skill3ActiveSkillAttribute_불 Skill3ActiveSkillAttribute = "불"
	Skill3ActiveSkillAttribute_얼음 Skill3ActiveSkillAttribute = "얼음"
	Skill3ActiveSkillAttribute_전기 Skill3ActiveSkillAttribute = "전기"
	Skill3ActiveSkillAttribute_기공 Skill3ActiveSkillAttribute = "기공"
	Skill3ActiveSkillAttribute_트리거 Skill3ActiveSkillAttribute = "트리거"
	Skill3ActiveSkillAttribute_워프 Skill3ActiveSkillAttribute = "워프"
	Skill3ActiveSkillAttribute_근거리 Skill3ActiveSkillAttribute = "근거리"
	Skill3ActiveSkillAttribute_원거리 Skill3ActiveSkillAttribute = "원거리"
	Skill3ActiveSkillAttribute_광역 Skill3ActiveSkillAttribute = "광역"
	Skill3ActiveSkillAttribute_이동가능 Skill3ActiveSkillAttribute = "이동가능"
	Skill3ActiveSkillAttribute_데미지존 Skill3ActiveSkillAttribute = "데미지존"
	Skill3ActiveSkillAttribute_상태면역 Skill3ActiveSkillAttribute = "상태면역"
	Skill3ActiveSkillAttribute_위치바꾸기 Skill3ActiveSkillAttribute = "위치바꾸기"
	Skill3ActiveSkillAttribute_은사 Skill3ActiveSkillAttribute = "은사"
	Skill3ActiveSkillAttribute_도발 Skill3ActiveSkillAttribute = "도발"
)

func (t *Skill3ActiveSkillAttribute) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillAttribute(string(text))
	return nil
}


// Skill3ActiveSkillCategory 枚举类型定义
type Skill3ActiveSkillCategory string

const (
	Skill3ActiveSkillCategory_MELEE_PHYSICAL Skill3ActiveSkillCategory = "melee-physical"
	Skill3ActiveSkillCategory_RANGE_PHYSICAL Skill3ActiveSkillCategory = "range-physical"
	Skill3ActiveSkillCategory_FORCE Skill3ActiveSkillCategory = "force"
)

func (t *Skill3ActiveSkillCategory) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillCategory(string(text))
	return nil
}


// Skill3ActiveSkillFlowtype 枚举类型定义
type Skill3ActiveSkillFlowtype string

const (
	Skill3ActiveSkillFlowtype_KEEP_MAINSLOT Skill3ActiveSkillFlowtype = "keep-mainslot"
	Skill3ActiveSkillFlowtype_LEAVE_CASTER Skill3ActiveSkillFlowtype = "leave-caster"
	Skill3ActiveSkillFlowtype_TRANSFER_SIMSLOT Skill3ActiveSkillFlowtype = "transfer-simslot"
	Skill3ActiveSkillFlowtype_DIRECTLY_SIMSLOT Skill3ActiveSkillFlowtype = "directly-simslot"
)

func (t *Skill3ActiveSkillFlowtype) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillFlowtype(string(text))
	return nil
}


// Skill3ActiveSkillSkillType 枚举类型定义
type Skill3ActiveSkillSkillType string

const (
	Skill3ActiveSkillSkillType_CASTER Skill3ActiveSkillSkillType = "caster"
	Skill3ActiveSkillSkillType_TARGET Skill3ActiveSkillSkillType = "target"
	Skill3ActiveSkillSkillType_GROUND Skill3ActiveSkillSkillType = "ground"
	Skill3ActiveSkillSkillType_CHAIN Skill3ActiveSkillSkillType = "chain"
	Skill3ActiveSkillSkillType_NONE_TARGET Skill3ActiveSkillSkillType = "none-target"
	Skill3ActiveSkillSkillType_SUMMON Skill3ActiveSkillSkillType = "summon"
	Skill3ActiveSkillSkillType_BOSS_RUSH Skill3ActiveSkillSkillType = "boss-rush"
	Skill3ActiveSkillSkillType_BOSS_MULTIGROUND Skill3ActiveSkillSkillType = "boss-multiground"
	Skill3ActiveSkillSkillType_BOSS_LINKLASER Skill3ActiveSkillSkillType = "boss-linklaser"
	Skill3ActiveSkillSkillType_MAKE_CAMPFIRE Skill3ActiveSkillSkillType = "make-campfire"
	Skill3ActiveSkillSkillType_SUCCESSION Skill3ActiveSkillSkillType = "succession"
	Skill3ActiveSkillSkillType_GROUND_SUCCESSION Skill3ActiveSkillSkillType = "ground-succession"
	Skill3ActiveSkillSkillType_DUEL_TAG Skill3ActiveSkillSkillType = "duel-tag"
	Skill3ActiveSkillSkillType_DUEL_INTERFERENCE Skill3ActiveSkillSkillType = "duel-interference"
)

func (t *Skill3ActiveSkillSkillType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillSkillType(string(text))
	return nil
}


// Skill3ActiveSkillHostileType 枚举类型定义
type Skill3ActiveSkillHostileType string

const (
	Skill3ActiveSkillHostileType_NONE Skill3ActiveSkillHostileType = "none"
	Skill3ActiveSkillHostileType_HOSTILE Skill3ActiveSkillHostileType = "hostile"
	Skill3ActiveSkillHostileType_SUPPORT Skill3ActiveSkillHostileType = "support"
)

func (t *Skill3ActiveSkillHostileType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillHostileType(string(text))
	return nil
}


// Skill3ActiveSkillToggle 枚举类型定义
type Skill3ActiveSkillToggle string

const (
	Skill3ActiveSkillToggle_NONE Skill3ActiveSkillToggle = "none"
	Skill3ActiveSkillToggle_ON Skill3ActiveSkillToggle = "on"
	Skill3ActiveSkillToggle_OFF Skill3ActiveSkillToggle = "off"
)

func (t *Skill3ActiveSkillToggle) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillToggle(string(text))
	return nil
}


// Skill3ActiveSkillSkillResultRule 枚举类型定义
type Skill3ActiveSkillSkillResultRule string

const (
	Skill3ActiveSkillSkillResultRule_DECIDE_EXECUTE Skill3ActiveSkillSkillResultRule = "decide-execute"
	Skill3ActiveSkillSkillResultRule_DECIDE_EXECUTE_FINISH_EACH Skill3ActiveSkillSkillResultRule = "decide-execute-finish-each"
	Skill3ActiveSkillSkillResultRule_DECIDE_EACH Skill3ActiveSkillSkillResultRule = "decide-each"
	Skill3ActiveSkillSkillResultRule_DECIDE_EACH_FINISH_EXECUTE Skill3ActiveSkillSkillResultRule = "decide-each-finish-execute"
	Skill3ActiveSkillSkillResultRule_DECIDE_EACH_FINISH_ALL_HIT Skill3ActiveSkillSkillResultRule = "decide-each-finish-all-hit"
	Skill3ActiveSkillSkillResultRule_DECIDE_EACH_FINISH_LAST_RESULT Skill3ActiveSkillSkillResultRule = "decide-each-finish-last-result"
)

func (t *Skill3ActiveSkillSkillResultRule) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillSkillResultRule(string(text))
	return nil
}


// Skill3ActiveSkillAutoSkillResult 枚举类型定义
type Skill3ActiveSkillAutoSkillResult string

const (
	Skill3ActiveSkillAutoSkillResult_NONE Skill3ActiveSkillAutoSkillResult = "none"
	Skill3ActiveSkillAutoSkillResult_HIT Skill3ActiveSkillAutoSkillResult = "hit"
	Skill3ActiveSkillAutoSkillResult_MISS Skill3ActiveSkillAutoSkillResult = "miss"
	Skill3ActiveSkillAutoSkillResult_DODGE Skill3ActiveSkillAutoSkillResult = "dodge"
	Skill3ActiveSkillAutoSkillResult_PARRY Skill3ActiveSkillAutoSkillResult = "parry"
	Skill3ActiveSkillAutoSkillResult_PERFECT_PARRY Skill3ActiveSkillAutoSkillResult = "perfect-parry"
	Skill3ActiveSkillAutoSkillResult_BOUNCE Skill3ActiveSkillAutoSkillResult = "bounce"
	Skill3ActiveSkillAutoSkillResult_COUNTER Skill3ActiveSkillAutoSkillResult = "counter"
	Skill3ActiveSkillAutoSkillResult_CRITICAL_HIT Skill3ActiveSkillAutoSkillResult = "critical-hit"
	Skill3ActiveSkillAutoSkillResult_HIT_CRITICAL_HIT Skill3ActiveSkillAutoSkillResult = "hit-critical-hit"
	Skill3ActiveSkillAutoSkillResult_BACK_HIT_CRITICAL_HIT Skill3ActiveSkillAutoSkillResult = "back-hit-critical-hit"
	Skill3ActiveSkillAutoSkillResult_NOT_HIT Skill3ActiveSkillAutoSkillResult = "not-hit"
	Skill3ActiveSkillAutoSkillResult_ALL Skill3ActiveSkillAutoSkillResult = "all"
	Skill3ActiveSkillAutoSkillResult_HIT_CRITICAL_HIT_PARRY Skill3ActiveSkillAutoSkillResult = "hit-critical-hit-parry"
	Skill3ActiveSkillAutoSkillResult_PARRY_PERFECT_PARRY Skill3ActiveSkillAutoSkillResult = "parry-perfect-parry"
	Skill3ActiveSkillAutoSkillResult_FRONT_HIT_CRITICAL_HIT Skill3ActiveSkillAutoSkillResult = "front-hit-critical-hit"
	Skill3ActiveSkillAutoSkillResult_PARRY_PERFECT_PARRY_COUNTER Skill3ActiveSkillAutoSkillResult = "parry-perfect-parry-counter"
	Skill3ActiveSkillAutoSkillResult_PARRY_PERFECT_PARRY_DODGE Skill3ActiveSkillAutoSkillResult = "parry-perfect-parry-dodge"
	Skill3ActiveSkillAutoSkillResult_PARRY_DODGE Skill3ActiveSkillAutoSkillResult = "parry-dodge"
)

func (t *Skill3ActiveSkillAutoSkillResult) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillAutoSkillResult(string(text))
	return nil
}


// Skill3ActiveSkillCancelByOverrideSkill 枚举类型定义
type Skill3ActiveSkillCancelByOverrideSkill string

const (
	Skill3ActiveSkillCancelByOverrideSkill_NONE Skill3ActiveSkillCancelByOverrideSkill = "none"
	Skill3ActiveSkillCancelByOverrideSkill_OVERRIDE_SKILL Skill3ActiveSkillCancelByOverrideSkill = "override-skill"
	Skill3ActiveSkillCancelByOverrideSkill_ALL_SKILL Skill3ActiveSkillCancelByOverrideSkill = "all-skill"
)

func (t *Skill3ActiveSkillCancelByOverrideSkill) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillCancelByOverrideSkill(string(text))
	return nil
}


// Skill3ActiveSkillRecycleGroup 枚举类型定义
type Skill3ActiveSkillRecycleGroup string

const (
	Skill3ActiveSkillRecycleGroup_NONE Skill3ActiveSkillRecycleGroup = "none"
	Skill3ActiveSkillRecycleGroup_CLASS Skill3ActiveSkillRecycleGroup = "class"
	Skill3ActiveSkillRecycleGroup_ITEM_1 Skill3ActiveSkillRecycleGroup = "item-1"
	Skill3ActiveSkillRecycleGroup_ITEM_2 Skill3ActiveSkillRecycleGroup = "item-2"
	Skill3ActiveSkillRecycleGroup_CLASS_2 Skill3ActiveSkillRecycleGroup = "class-2"
	Skill3ActiveSkillRecycleGroup_DB Skill3ActiveSkillRecycleGroup = "db"
	Skill3ActiveSkillRecycleGroup_GADGET Skill3ActiveSkillRecycleGroup = "gadget"
)

func (t *Skill3ActiveSkillRecycleGroup) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillRecycleGroup(string(text))
	return nil
}


// Skill3ActiveSkillBoundRecycleGroup 枚举类型定义
type Skill3ActiveSkillBoundRecycleGroup string

const (
	Skill3ActiveSkillBoundRecycleGroup_NONE Skill3ActiveSkillBoundRecycleGroup = "none"
	Skill3ActiveSkillBoundRecycleGroup_CLASS Skill3ActiveSkillBoundRecycleGroup = "class"
	Skill3ActiveSkillBoundRecycleGroup_ITEM_1 Skill3ActiveSkillBoundRecycleGroup = "item-1"
	Skill3ActiveSkillBoundRecycleGroup_ITEM_2 Skill3ActiveSkillBoundRecycleGroup = "item-2"
	Skill3ActiveSkillBoundRecycleGroup_CLASS_2 Skill3ActiveSkillBoundRecycleGroup = "class-2"
	Skill3ActiveSkillBoundRecycleGroup_DB Skill3ActiveSkillBoundRecycleGroup = "db"
	Skill3ActiveSkillBoundRecycleGroup_GADGET Skill3ActiveSkillBoundRecycleGroup = "gadget"
)

func (t *Skill3ActiveSkillBoundRecycleGroup) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillBoundRecycleGroup(string(text))
	return nil
}


// Skill3ActiveSkillConsumeHpType 枚举类型定义
type Skill3ActiveSkillConsumeHpType string

const (
	Skill3ActiveSkillConsumeHpType_POINT Skill3ActiveSkillConsumeHpType = "point"
	Skill3ActiveSkillConsumeHpType_POINT_BELOW Skill3ActiveSkillConsumeHpType = "point-below"
	Skill3ActiveSkillConsumeHpType_POINT_ABOVE Skill3ActiveSkillConsumeHpType = "point-above"
	Skill3ActiveSkillConsumeHpType_BASE_MAX_PERCENT Skill3ActiveSkillConsumeHpType = "base-max-percent"
	Skill3ActiveSkillConsumeHpType_TOTAL_MAX_PERCENT Skill3ActiveSkillConsumeHpType = "total-max-percent"
	Skill3ActiveSkillConsumeHpType_CURRENT_PERCENT Skill3ActiveSkillConsumeHpType = "current-percent"
)

func (t *Skill3ActiveSkillConsumeHpType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillConsumeHpType(string(text))
	return nil
}


// Skill3ActiveSkillConsumeSpType 枚举类型定义
type Skill3ActiveSkillConsumeSpType string

const (
	Skill3ActiveSkillConsumeSpType_POINT Skill3ActiveSkillConsumeSpType = "point"
	Skill3ActiveSkillConsumeSpType_POINT_BELOW Skill3ActiveSkillConsumeSpType = "point-below"
	Skill3ActiveSkillConsumeSpType_POINT_ABOVE Skill3ActiveSkillConsumeSpType = "point-above"
	Skill3ActiveSkillConsumeSpType_BASE_MAX_PERCENT Skill3ActiveSkillConsumeSpType = "base-max-percent"
	Skill3ActiveSkillConsumeSpType_TOTAL_MAX_PERCENT Skill3ActiveSkillConsumeSpType = "total-max-percent"
	Skill3ActiveSkillConsumeSpType_CURRENT_PERCENT Skill3ActiveSkillConsumeSpType = "current-percent"
)

func (t *Skill3ActiveSkillConsumeSpType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillConsumeSpType(string(text))
	return nil
}


// Skill3ActiveSkillConsumeSummonedHpType 枚举类型定义
type Skill3ActiveSkillConsumeSummonedHpType string

const (
	Skill3ActiveSkillConsumeSummonedHpType_POINT Skill3ActiveSkillConsumeSummonedHpType = "point"
	Skill3ActiveSkillConsumeSummonedHpType_POINT_BELOW Skill3ActiveSkillConsumeSummonedHpType = "point-below"
	Skill3ActiveSkillConsumeSummonedHpType_POINT_ABOVE Skill3ActiveSkillConsumeSummonedHpType = "point-above"
	Skill3ActiveSkillConsumeSummonedHpType_BASE_MAX_PERCENT Skill3ActiveSkillConsumeSummonedHpType = "base-max-percent"
	Skill3ActiveSkillConsumeSummonedHpType_TOTAL_MAX_PERCENT Skill3ActiveSkillConsumeSummonedHpType = "total-max-percent"
	Skill3ActiveSkillConsumeSummonedHpType_CURRENT_PERCENT Skill3ActiveSkillConsumeSummonedHpType = "current-percent"
)

func (t *Skill3ActiveSkillConsumeSummonedHpType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillConsumeSummonedHpType(string(text))
	return nil
}


// Skill3ActiveSkillReplaceTarget 枚举类型定义
type Skill3ActiveSkillReplaceTarget string

const (
	Skill3ActiveSkillReplaceTarget_NONE Skill3ActiveSkillReplaceTarget = "none"
	Skill3ActiveSkillReplaceTarget_TARGETS_TARGET Skill3ActiveSkillReplaceTarget = "targets-target"
	Skill3ActiveSkillReplaceTarget_MY_SUMMONED Skill3ActiveSkillReplaceTarget = "my-summoned"
	Skill3ActiveSkillReplaceTarget_MY_SUMMONEDS_TARGET Skill3ActiveSkillReplaceTarget = "my-summoneds-target"
	Skill3ActiveSkillReplaceTarget_LINK_TARGET Skill3ActiveSkillReplaceTarget = "link-target"
	Skill3ActiveSkillReplaceTarget_MY_MASTER Skill3ActiveSkillReplaceTarget = "my-master"
	Skill3ActiveSkillReplaceTarget_MY_MASTERS_LINK_TARGET Skill3ActiveSkillReplaceTarget = "my-masters-link-target"
)

func (t *Skill3ActiveSkillReplaceTarget) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillReplaceTarget(string(text))
	return nil
}


// Skill3ActiveSkillExecCasterEffectSkillResult1 枚举类型定义
type Skill3ActiveSkillExecCasterEffectSkillResult1 string

const (
	Skill3ActiveSkillExecCasterEffectSkillResult1_NONE Skill3ActiveSkillExecCasterEffectSkillResult1 = "none"
	Skill3ActiveSkillExecCasterEffectSkillResult1_HIT Skill3ActiveSkillExecCasterEffectSkillResult1 = "hit"
	Skill3ActiveSkillExecCasterEffectSkillResult1_MISS Skill3ActiveSkillExecCasterEffectSkillResult1 = "miss"
	Skill3ActiveSkillExecCasterEffectSkillResult1_DODGE Skill3ActiveSkillExecCasterEffectSkillResult1 = "dodge"
	Skill3ActiveSkillExecCasterEffectSkillResult1_PARRY Skill3ActiveSkillExecCasterEffectSkillResult1 = "parry"
	Skill3ActiveSkillExecCasterEffectSkillResult1_PERFECT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult1 = "perfect-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult1_BOUNCE Skill3ActiveSkillExecCasterEffectSkillResult1 = "bounce"
	Skill3ActiveSkillExecCasterEffectSkillResult1_COUNTER Skill3ActiveSkillExecCasterEffectSkillResult1 = "counter"
	Skill3ActiveSkillExecCasterEffectSkillResult1_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult1 = "critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult1_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult1 = "hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult1_BACK_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult1 = "back-hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult1_NOT_HIT Skill3ActiveSkillExecCasterEffectSkillResult1 = "not-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult1_ALL Skill3ActiveSkillExecCasterEffectSkillResult1 = "all"
	Skill3ActiveSkillExecCasterEffectSkillResult1_HIT_CRITICAL_HIT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult1 = "hit-critical-hit-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult1_PARRY_PERFECT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult1 = "parry-perfect-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult1_FRONT_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult1 = "front-hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult1_PARRY_PERFECT_PARRY_COUNTER Skill3ActiveSkillExecCasterEffectSkillResult1 = "parry-perfect-parry-counter"
	Skill3ActiveSkillExecCasterEffectSkillResult1_PARRY_PERFECT_PARRY_DODGE Skill3ActiveSkillExecCasterEffectSkillResult1 = "parry-perfect-parry-dodge"
	Skill3ActiveSkillExecCasterEffectSkillResult1_PARRY_DODGE Skill3ActiveSkillExecCasterEffectSkillResult1 = "parry-dodge"
)

func (t *Skill3ActiveSkillExecCasterEffectSkillResult1) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillExecCasterEffectSkillResult1(string(text))
	return nil
}


// Skill3ActiveSkillExecCasterEffectSkillResult2 枚举类型定义
type Skill3ActiveSkillExecCasterEffectSkillResult2 string

const (
	Skill3ActiveSkillExecCasterEffectSkillResult2_NONE Skill3ActiveSkillExecCasterEffectSkillResult2 = "none"
	Skill3ActiveSkillExecCasterEffectSkillResult2_HIT Skill3ActiveSkillExecCasterEffectSkillResult2 = "hit"
	Skill3ActiveSkillExecCasterEffectSkillResult2_MISS Skill3ActiveSkillExecCasterEffectSkillResult2 = "miss"
	Skill3ActiveSkillExecCasterEffectSkillResult2_DODGE Skill3ActiveSkillExecCasterEffectSkillResult2 = "dodge"
	Skill3ActiveSkillExecCasterEffectSkillResult2_PARRY Skill3ActiveSkillExecCasterEffectSkillResult2 = "parry"
	Skill3ActiveSkillExecCasterEffectSkillResult2_PERFECT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult2 = "perfect-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult2_BOUNCE Skill3ActiveSkillExecCasterEffectSkillResult2 = "bounce"
	Skill3ActiveSkillExecCasterEffectSkillResult2_COUNTER Skill3ActiveSkillExecCasterEffectSkillResult2 = "counter"
	Skill3ActiveSkillExecCasterEffectSkillResult2_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult2 = "critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult2_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult2 = "hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult2_BACK_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult2 = "back-hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult2_NOT_HIT Skill3ActiveSkillExecCasterEffectSkillResult2 = "not-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult2_ALL Skill3ActiveSkillExecCasterEffectSkillResult2 = "all"
	Skill3ActiveSkillExecCasterEffectSkillResult2_HIT_CRITICAL_HIT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult2 = "hit-critical-hit-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult2_PARRY_PERFECT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult2 = "parry-perfect-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult2_FRONT_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult2 = "front-hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult2_PARRY_PERFECT_PARRY_COUNTER Skill3ActiveSkillExecCasterEffectSkillResult2 = "parry-perfect-parry-counter"
	Skill3ActiveSkillExecCasterEffectSkillResult2_PARRY_PERFECT_PARRY_DODGE Skill3ActiveSkillExecCasterEffectSkillResult2 = "parry-perfect-parry-dodge"
	Skill3ActiveSkillExecCasterEffectSkillResult2_PARRY_DODGE Skill3ActiveSkillExecCasterEffectSkillResult2 = "parry-dodge"
)

func (t *Skill3ActiveSkillExecCasterEffectSkillResult2) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillExecCasterEffectSkillResult2(string(text))
	return nil
}


// Skill3ActiveSkillExecCasterEffectSkillResult3 枚举类型定义
type Skill3ActiveSkillExecCasterEffectSkillResult3 string

const (
	Skill3ActiveSkillExecCasterEffectSkillResult3_NONE Skill3ActiveSkillExecCasterEffectSkillResult3 = "none"
	Skill3ActiveSkillExecCasterEffectSkillResult3_HIT Skill3ActiveSkillExecCasterEffectSkillResult3 = "hit"
	Skill3ActiveSkillExecCasterEffectSkillResult3_MISS Skill3ActiveSkillExecCasterEffectSkillResult3 = "miss"
	Skill3ActiveSkillExecCasterEffectSkillResult3_DODGE Skill3ActiveSkillExecCasterEffectSkillResult3 = "dodge"
	Skill3ActiveSkillExecCasterEffectSkillResult3_PARRY Skill3ActiveSkillExecCasterEffectSkillResult3 = "parry"
	Skill3ActiveSkillExecCasterEffectSkillResult3_PERFECT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult3 = "perfect-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult3_BOUNCE Skill3ActiveSkillExecCasterEffectSkillResult3 = "bounce"
	Skill3ActiveSkillExecCasterEffectSkillResult3_COUNTER Skill3ActiveSkillExecCasterEffectSkillResult3 = "counter"
	Skill3ActiveSkillExecCasterEffectSkillResult3_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult3 = "critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult3_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult3 = "hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult3_BACK_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult3 = "back-hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult3_NOT_HIT Skill3ActiveSkillExecCasterEffectSkillResult3 = "not-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult3_ALL Skill3ActiveSkillExecCasterEffectSkillResult3 = "all"
	Skill3ActiveSkillExecCasterEffectSkillResult3_HIT_CRITICAL_HIT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult3 = "hit-critical-hit-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult3_PARRY_PERFECT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult3 = "parry-perfect-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult3_FRONT_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult3 = "front-hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult3_PARRY_PERFECT_PARRY_COUNTER Skill3ActiveSkillExecCasterEffectSkillResult3 = "parry-perfect-parry-counter"
	Skill3ActiveSkillExecCasterEffectSkillResult3_PARRY_PERFECT_PARRY_DODGE Skill3ActiveSkillExecCasterEffectSkillResult3 = "parry-perfect-parry-dodge"
	Skill3ActiveSkillExecCasterEffectSkillResult3_PARRY_DODGE Skill3ActiveSkillExecCasterEffectSkillResult3 = "parry-dodge"
)

func (t *Skill3ActiveSkillExecCasterEffectSkillResult3) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillExecCasterEffectSkillResult3(string(text))
	return nil
}


// Skill3ActiveSkillExecCasterEffectSkillResult4 枚举类型定义
type Skill3ActiveSkillExecCasterEffectSkillResult4 string

const (
	Skill3ActiveSkillExecCasterEffectSkillResult4_NONE Skill3ActiveSkillExecCasterEffectSkillResult4 = "none"
	Skill3ActiveSkillExecCasterEffectSkillResult4_HIT Skill3ActiveSkillExecCasterEffectSkillResult4 = "hit"
	Skill3ActiveSkillExecCasterEffectSkillResult4_MISS Skill3ActiveSkillExecCasterEffectSkillResult4 = "miss"
	Skill3ActiveSkillExecCasterEffectSkillResult4_DODGE Skill3ActiveSkillExecCasterEffectSkillResult4 = "dodge"
	Skill3ActiveSkillExecCasterEffectSkillResult4_PARRY Skill3ActiveSkillExecCasterEffectSkillResult4 = "parry"
	Skill3ActiveSkillExecCasterEffectSkillResult4_PERFECT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult4 = "perfect-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult4_BOUNCE Skill3ActiveSkillExecCasterEffectSkillResult4 = "bounce"
	Skill3ActiveSkillExecCasterEffectSkillResult4_COUNTER Skill3ActiveSkillExecCasterEffectSkillResult4 = "counter"
	Skill3ActiveSkillExecCasterEffectSkillResult4_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult4 = "critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult4_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult4 = "hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult4_BACK_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult4 = "back-hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult4_NOT_HIT Skill3ActiveSkillExecCasterEffectSkillResult4 = "not-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult4_ALL Skill3ActiveSkillExecCasterEffectSkillResult4 = "all"
	Skill3ActiveSkillExecCasterEffectSkillResult4_HIT_CRITICAL_HIT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult4 = "hit-critical-hit-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult4_PARRY_PERFECT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult4 = "parry-perfect-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult4_FRONT_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult4 = "front-hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult4_PARRY_PERFECT_PARRY_COUNTER Skill3ActiveSkillExecCasterEffectSkillResult4 = "parry-perfect-parry-counter"
	Skill3ActiveSkillExecCasterEffectSkillResult4_PARRY_PERFECT_PARRY_DODGE Skill3ActiveSkillExecCasterEffectSkillResult4 = "parry-perfect-parry-dodge"
	Skill3ActiveSkillExecCasterEffectSkillResult4_PARRY_DODGE Skill3ActiveSkillExecCasterEffectSkillResult4 = "parry-dodge"
)

func (t *Skill3ActiveSkillExecCasterEffectSkillResult4) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillExecCasterEffectSkillResult4(string(text))
	return nil
}


// Skill3ActiveSkillExecCasterEffectSkillResult5 枚举类型定义
type Skill3ActiveSkillExecCasterEffectSkillResult5 string

const (
	Skill3ActiveSkillExecCasterEffectSkillResult5_NONE Skill3ActiveSkillExecCasterEffectSkillResult5 = "none"
	Skill3ActiveSkillExecCasterEffectSkillResult5_HIT Skill3ActiveSkillExecCasterEffectSkillResult5 = "hit"
	Skill3ActiveSkillExecCasterEffectSkillResult5_MISS Skill3ActiveSkillExecCasterEffectSkillResult5 = "miss"
	Skill3ActiveSkillExecCasterEffectSkillResult5_DODGE Skill3ActiveSkillExecCasterEffectSkillResult5 = "dodge"
	Skill3ActiveSkillExecCasterEffectSkillResult5_PARRY Skill3ActiveSkillExecCasterEffectSkillResult5 = "parry"
	Skill3ActiveSkillExecCasterEffectSkillResult5_PERFECT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult5 = "perfect-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult5_BOUNCE Skill3ActiveSkillExecCasterEffectSkillResult5 = "bounce"
	Skill3ActiveSkillExecCasterEffectSkillResult5_COUNTER Skill3ActiveSkillExecCasterEffectSkillResult5 = "counter"
	Skill3ActiveSkillExecCasterEffectSkillResult5_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult5 = "critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult5_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult5 = "hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult5_BACK_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult5 = "back-hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult5_NOT_HIT Skill3ActiveSkillExecCasterEffectSkillResult5 = "not-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult5_ALL Skill3ActiveSkillExecCasterEffectSkillResult5 = "all"
	Skill3ActiveSkillExecCasterEffectSkillResult5_HIT_CRITICAL_HIT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult5 = "hit-critical-hit-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult5_PARRY_PERFECT_PARRY Skill3ActiveSkillExecCasterEffectSkillResult5 = "parry-perfect-parry"
	Skill3ActiveSkillExecCasterEffectSkillResult5_FRONT_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResult5 = "front-hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResult5_PARRY_PERFECT_PARRY_COUNTER Skill3ActiveSkillExecCasterEffectSkillResult5 = "parry-perfect-parry-counter"
	Skill3ActiveSkillExecCasterEffectSkillResult5_PARRY_PERFECT_PARRY_DODGE Skill3ActiveSkillExecCasterEffectSkillResult5 = "parry-perfect-parry-dodge"
	Skill3ActiveSkillExecCasterEffectSkillResult5_PARRY_DODGE Skill3ActiveSkillExecCasterEffectSkillResult5 = "parry-dodge"
)

func (t *Skill3ActiveSkillExecCasterEffectSkillResult5) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillExecCasterEffectSkillResult5(string(text))
	return nil
}


// Skill3ActiveSkillExecCasterEffectSkillResultTrigger 枚举类型定义
type Skill3ActiveSkillExecCasterEffectSkillResultTrigger string

const (
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_NONE Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "none"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_HIT Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "hit"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_MISS Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "miss"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_DODGE Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "dodge"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_PARRY Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "parry"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_PERFECT_PARRY Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "perfect-parry"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_BOUNCE Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "bounce"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_COUNTER Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "counter"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_BACK_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "back-hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_NOT_HIT Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "not-hit"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_ALL Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "all"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_HIT_CRITICAL_HIT_PARRY Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "hit-critical-hit-parry"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_PARRY_PERFECT_PARRY Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "parry-perfect-parry"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_FRONT_HIT_CRITICAL_HIT Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "front-hit-critical-hit"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_PARRY_PERFECT_PARRY_COUNTER Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "parry-perfect-parry-counter"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_PARRY_PERFECT_PARRY_DODGE Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "parry-perfect-parry-dodge"
	Skill3ActiveSkillExecCasterEffectSkillResultTrigger_PARRY_DODGE Skill3ActiveSkillExecCasterEffectSkillResultTrigger = "parry-dodge"
)

func (t *Skill3ActiveSkillExecCasterEffectSkillResultTrigger) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillExecCasterEffectSkillResultTrigger(string(text))
	return nil
}


// Skill3ActiveSkillPerfectDodge 枚举类型定义
type Skill3ActiveSkillPerfectDodge string

const (
	Skill3ActiveSkillPerfectDodge_NONE Skill3ActiveSkillPerfectDodge = "none"
	Skill3ActiveSkillPerfectDodge_ATTACK Skill3ActiveSkillPerfectDodge = "attack"
	Skill3ActiveSkillPerfectDodge_DODGE Skill3ActiveSkillPerfectDodge = "dodge"
)

func (t *Skill3ActiveSkillPerfectDodge) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillPerfectDodge(string(text))
	return nil
}


// Skill3ActiveSkillExecGatherType1 枚举类型定义
type Skill3ActiveSkillExecGatherType1 string

const (
	Skill3ActiveSkillExecGatherType1_TARGET Skill3ActiveSkillExecGatherType1 = "target"
	Skill3ActiveSkillExecGatherType1_TARGET_360 Skill3ActiveSkillExecGatherType1 = "target-360"
	Skill3ActiveSkillExecGatherType1_TARGET_FRONT_180 Skill3ActiveSkillExecGatherType1 = "target-front-180"
	Skill3ActiveSkillExecGatherType1_TARGET_BACK_180 Skill3ActiveSkillExecGatherType1 = "target-back-180"
	Skill3ActiveSkillExecGatherType1_TARGET_FRONT_90 Skill3ActiveSkillExecGatherType1 = "target-front-90"
	Skill3ActiveSkillExecGatherType1_TARGET_BACK_90 Skill3ActiveSkillExecGatherType1 = "target-back-90"
	Skill3ActiveSkillExecGatherType1_TARGET_FRONT_15 Skill3ActiveSkillExecGatherType1 = "target-front-15"
	Skill3ActiveSkillExecGatherType1_TARGET_FRONT_30 Skill3ActiveSkillExecGatherType1 = "target-front-30"
	Skill3ActiveSkillExecGatherType1_TARGET_FRONT_45 Skill3ActiveSkillExecGatherType1 = "target-front-45"
	Skill3ActiveSkillExecGatherType1_TARGET_FRONT_60 Skill3ActiveSkillExecGatherType1 = "target-front-60"
	Skill3ActiveSkillExecGatherType1_TARGET_FRONT_120 Skill3ActiveSkillExecGatherType1 = "target-front-120"
	Skill3ActiveSkillExecGatherType1_TARGET_FRONT_270 Skill3ActiveSkillExecGatherType1 = "target-front-270"
	Skill3ActiveSkillExecGatherType1_LASER Skill3ActiveSkillExecGatherType1 = "laser"
	Skill3ActiveSkillExecGatherType1_TARGET_AND_LINK_TARGET Skill3ActiveSkillExecGatherType1 = "target-and-link-target"
	Skill3ActiveSkillExecGatherType1_SHIFTING_LASER Skill3ActiveSkillExecGatherType1 = "shifting-laser"
)

func (t *Skill3ActiveSkillExecGatherType1) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillExecGatherType1(string(text))
	return nil
}


// Skill3ActiveSkillExecGatherType2 枚举类型定义
type Skill3ActiveSkillExecGatherType2 string

const (
	Skill3ActiveSkillExecGatherType2_TARGET Skill3ActiveSkillExecGatherType2 = "target"
	Skill3ActiveSkillExecGatherType2_TARGET_360 Skill3ActiveSkillExecGatherType2 = "target-360"
	Skill3ActiveSkillExecGatherType2_TARGET_FRONT_180 Skill3ActiveSkillExecGatherType2 = "target-front-180"
	Skill3ActiveSkillExecGatherType2_TARGET_BACK_180 Skill3ActiveSkillExecGatherType2 = "target-back-180"
	Skill3ActiveSkillExecGatherType2_TARGET_FRONT_90 Skill3ActiveSkillExecGatherType2 = "target-front-90"
	Skill3ActiveSkillExecGatherType2_TARGET_BACK_90 Skill3ActiveSkillExecGatherType2 = "target-back-90"
	Skill3ActiveSkillExecGatherType2_TARGET_FRONT_15 Skill3ActiveSkillExecGatherType2 = "target-front-15"
	Skill3ActiveSkillExecGatherType2_TARGET_FRONT_30 Skill3ActiveSkillExecGatherType2 = "target-front-30"
	Skill3ActiveSkillExecGatherType2_TARGET_FRONT_45 Skill3ActiveSkillExecGatherType2 = "target-front-45"
	Skill3ActiveSkillExecGatherType2_TARGET_FRONT_60 Skill3ActiveSkillExecGatherType2 = "target-front-60"
	Skill3ActiveSkillExecGatherType2_TARGET_FRONT_120 Skill3ActiveSkillExecGatherType2 = "target-front-120"
	Skill3ActiveSkillExecGatherType2_TARGET_FRONT_270 Skill3ActiveSkillExecGatherType2 = "target-front-270"
	Skill3ActiveSkillExecGatherType2_LASER Skill3ActiveSkillExecGatherType2 = "laser"
	Skill3ActiveSkillExecGatherType2_TARGET_AND_LINK_TARGET Skill3ActiveSkillExecGatherType2 = "target-and-link-target"
	Skill3ActiveSkillExecGatherType2_SHIFTING_LASER Skill3ActiveSkillExecGatherType2 = "shifting-laser"
)

func (t *Skill3ActiveSkillExecGatherType2) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillExecGatherType2(string(text))
	return nil
}


// Skill3ActiveSkillExecGatherType3 枚举类型定义
type Skill3ActiveSkillExecGatherType3 string

const (
	Skill3ActiveSkillExecGatherType3_TARGET Skill3ActiveSkillExecGatherType3 = "target"
	Skill3ActiveSkillExecGatherType3_TARGET_360 Skill3ActiveSkillExecGatherType3 = "target-360"
	Skill3ActiveSkillExecGatherType3_TARGET_FRONT_180 Skill3ActiveSkillExecGatherType3 = "target-front-180"
	Skill3ActiveSkillExecGatherType3_TARGET_BACK_180 Skill3ActiveSkillExecGatherType3 = "target-back-180"
	Skill3ActiveSkillExecGatherType3_TARGET_FRONT_90 Skill3ActiveSkillExecGatherType3 = "target-front-90"
	Skill3ActiveSkillExecGatherType3_TARGET_BACK_90 Skill3ActiveSkillExecGatherType3 = "target-back-90"
	Skill3ActiveSkillExecGatherType3_TARGET_FRONT_15 Skill3ActiveSkillExecGatherType3 = "target-front-15"
	Skill3ActiveSkillExecGatherType3_TARGET_FRONT_30 Skill3ActiveSkillExecGatherType3 = "target-front-30"
	Skill3ActiveSkillExecGatherType3_TARGET_FRONT_45 Skill3ActiveSkillExecGatherType3 = "target-front-45"
	Skill3ActiveSkillExecGatherType3_TARGET_FRONT_60 Skill3ActiveSkillExecGatherType3 = "target-front-60"
	Skill3ActiveSkillExecGatherType3_TARGET_FRONT_120 Skill3ActiveSkillExecGatherType3 = "target-front-120"
	Skill3ActiveSkillExecGatherType3_TARGET_FRONT_270 Skill3ActiveSkillExecGatherType3 = "target-front-270"
	Skill3ActiveSkillExecGatherType3_LASER Skill3ActiveSkillExecGatherType3 = "laser"
	Skill3ActiveSkillExecGatherType3_TARGET_AND_LINK_TARGET Skill3ActiveSkillExecGatherType3 = "target-and-link-target"
	Skill3ActiveSkillExecGatherType3_SHIFTING_LASER Skill3ActiveSkillExecGatherType3 = "shifting-laser"
)

func (t *Skill3ActiveSkillExecGatherType3) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillExecGatherType3(string(text))
	return nil
}


// Skill3ActiveSkillExecGatherType4 枚举类型定义
type Skill3ActiveSkillExecGatherType4 string

const (
	Skill3ActiveSkillExecGatherType4_TARGET Skill3ActiveSkillExecGatherType4 = "target"
	Skill3ActiveSkillExecGatherType4_TARGET_360 Skill3ActiveSkillExecGatherType4 = "target-360"
	Skill3ActiveSkillExecGatherType4_TARGET_FRONT_180 Skill3ActiveSkillExecGatherType4 = "target-front-180"
	Skill3ActiveSkillExecGatherType4_TARGET_BACK_180 Skill3ActiveSkillExecGatherType4 = "target-back-180"
	Skill3ActiveSkillExecGatherType4_TARGET_FRONT_90 Skill3ActiveSkillExecGatherType4 = "target-front-90"
	Skill3ActiveSkillExecGatherType4_TARGET_BACK_90 Skill3ActiveSkillExecGatherType4 = "target-back-90"
	Skill3ActiveSkillExecGatherType4_TARGET_FRONT_15 Skill3ActiveSkillExecGatherType4 = "target-front-15"
	Skill3ActiveSkillExecGatherType4_TARGET_FRONT_30 Skill3ActiveSkillExecGatherType4 = "target-front-30"
	Skill3ActiveSkillExecGatherType4_TARGET_FRONT_45 Skill3ActiveSkillExecGatherType4 = "target-front-45"
	Skill3ActiveSkillExecGatherType4_TARGET_FRONT_60 Skill3ActiveSkillExecGatherType4 = "target-front-60"
	Skill3ActiveSkillExecGatherType4_TARGET_FRONT_120 Skill3ActiveSkillExecGatherType4 = "target-front-120"
	Skill3ActiveSkillExecGatherType4_TARGET_FRONT_270 Skill3ActiveSkillExecGatherType4 = "target-front-270"
	Skill3ActiveSkillExecGatherType4_LASER Skill3ActiveSkillExecGatherType4 = "laser"
	Skill3ActiveSkillExecGatherType4_TARGET_AND_LINK_TARGET Skill3ActiveSkillExecGatherType4 = "target-and-link-target"
	Skill3ActiveSkillExecGatherType4_SHIFTING_LASER Skill3ActiveSkillExecGatherType4 = "shifting-laser"
)

func (t *Skill3ActiveSkillExecGatherType4) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillExecGatherType4(string(text))
	return nil
}


// Skill3ActiveSkillExecGatherType5 枚举类型定义
type Skill3ActiveSkillExecGatherType5 string

const (
	Skill3ActiveSkillExecGatherType5_TARGET Skill3ActiveSkillExecGatherType5 = "target"
	Skill3ActiveSkillExecGatherType5_TARGET_360 Skill3ActiveSkillExecGatherType5 = "target-360"
	Skill3ActiveSkillExecGatherType5_TARGET_FRONT_180 Skill3ActiveSkillExecGatherType5 = "target-front-180"
	Skill3ActiveSkillExecGatherType5_TARGET_BACK_180 Skill3ActiveSkillExecGatherType5 = "target-back-180"
	Skill3ActiveSkillExecGatherType5_TARGET_FRONT_90 Skill3ActiveSkillExecGatherType5 = "target-front-90"
	Skill3ActiveSkillExecGatherType5_TARGET_BACK_90 Skill3ActiveSkillExecGatherType5 = "target-back-90"
	Skill3ActiveSkillExecGatherType5_TARGET_FRONT_15 Skill3ActiveSkillExecGatherType5 = "target-front-15"
	Skill3ActiveSkillExecGatherType5_TARGET_FRONT_30 Skill3ActiveSkillExecGatherType5 = "target-front-30"
	Skill3ActiveSkillExecGatherType5_TARGET_FRONT_45 Skill3ActiveSkillExecGatherType5 = "target-front-45"
	Skill3ActiveSkillExecGatherType5_TARGET_FRONT_60 Skill3ActiveSkillExecGatherType5 = "target-front-60"
	Skill3ActiveSkillExecGatherType5_TARGET_FRONT_120 Skill3ActiveSkillExecGatherType5 = "target-front-120"
	Skill3ActiveSkillExecGatherType5_TARGET_FRONT_270 Skill3ActiveSkillExecGatherType5 = "target-front-270"
	Skill3ActiveSkillExecGatherType5_LASER Skill3ActiveSkillExecGatherType5 = "laser"
	Skill3ActiveSkillExecGatherType5_TARGET_AND_LINK_TARGET Skill3ActiveSkillExecGatherType5 = "target-and-link-target"
	Skill3ActiveSkillExecGatherType5_SHIFTING_LASER Skill3ActiveSkillExecGatherType5 = "shifting-laser"
)

func (t *Skill3ActiveSkillExecGatherType5) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillExecGatherType5(string(text))
	return nil
}


// Skill3ActiveSkillTriggerGatherType 枚举类型定义
type Skill3ActiveSkillTriggerGatherType string

const (
	Skill3ActiveSkillTriggerGatherType_TARGET Skill3ActiveSkillTriggerGatherType = "target"
	Skill3ActiveSkillTriggerGatherType_TARGET_360 Skill3ActiveSkillTriggerGatherType = "target-360"
	Skill3ActiveSkillTriggerGatherType_TARGET_FRONT_180 Skill3ActiveSkillTriggerGatherType = "target-front-180"
	Skill3ActiveSkillTriggerGatherType_TARGET_BACK_180 Skill3ActiveSkillTriggerGatherType = "target-back-180"
	Skill3ActiveSkillTriggerGatherType_TARGET_FRONT_90 Skill3ActiveSkillTriggerGatherType = "target-front-90"
	Skill3ActiveSkillTriggerGatherType_TARGET_BACK_90 Skill3ActiveSkillTriggerGatherType = "target-back-90"
	Skill3ActiveSkillTriggerGatherType_TARGET_FRONT_15 Skill3ActiveSkillTriggerGatherType = "target-front-15"
	Skill3ActiveSkillTriggerGatherType_TARGET_FRONT_30 Skill3ActiveSkillTriggerGatherType = "target-front-30"
	Skill3ActiveSkillTriggerGatherType_TARGET_FRONT_45 Skill3ActiveSkillTriggerGatherType = "target-front-45"
	Skill3ActiveSkillTriggerGatherType_TARGET_FRONT_60 Skill3ActiveSkillTriggerGatherType = "target-front-60"
	Skill3ActiveSkillTriggerGatherType_TARGET_FRONT_120 Skill3ActiveSkillTriggerGatherType = "target-front-120"
	Skill3ActiveSkillTriggerGatherType_TARGET_FRONT_270 Skill3ActiveSkillTriggerGatherType = "target-front-270"
	Skill3ActiveSkillTriggerGatherType_LASER Skill3ActiveSkillTriggerGatherType = "laser"
	Skill3ActiveSkillTriggerGatherType_TARGET_AND_LINK_TARGET Skill3ActiveSkillTriggerGatherType = "target-and-link-target"
	Skill3ActiveSkillTriggerGatherType_SHIFTING_LASER Skill3ActiveSkillTriggerGatherType = "shifting-laser"
)

func (t *Skill3ActiveSkillTriggerGatherType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillTriggerGatherType(string(text))
	return nil
}


// Skill3ActiveSkillSimultaneousGroup 枚举类型定义
type Skill3ActiveSkillSimultaneousGroup string

const (
	Skill3ActiveSkillSimultaneousGroup_NONE Skill3ActiveSkillSimultaneousGroup = "none"
	Skill3ActiveSkillSimultaneousGroup_PHANTOM Skill3ActiveSkillSimultaneousGroup = "phantom"
)

func (t *Skill3ActiveSkillSimultaneousGroup) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillSimultaneousGroup(string(text))
	return nil
}


// Skill3ActiveSkillBossResistibleSkillType 枚举类型定义
type Skill3ActiveSkillBossResistibleSkillType string

const (
	Skill3ActiveSkillBossResistibleSkillType_NONE Skill3ActiveSkillBossResistibleSkillType = "none"
	Skill3ActiveSkillBossResistibleSkillType_IMMUNE_PARTY_ALL Skill3ActiveSkillBossResistibleSkillType = "immune-party-all"
	Skill3ActiveSkillBossResistibleSkillType_IMMUNE_PARTY_PROJECTILE Skill3ActiveSkillBossResistibleSkillType = "immune-party-projectile"
	Skill3ActiveSkillBossResistibleSkillType_IMMUNE_CASTER_TARGET_LONG Skill3ActiveSkillBossResistibleSkillType = "immune-caster-target-long"
	Skill3ActiveSkillBossResistibleSkillType_IMMUNE_CASTER_TARGET_SHORT Skill3ActiveSkillBossResistibleSkillType = "immune-caster-target-short"
	Skill3ActiveSkillBossResistibleSkillType_IMMUNE_CASTER_NONTARGET_MOVE Skill3ActiveSkillBossResistibleSkillType = "immune-caster-nontarget-move"
)

func (t *Skill3ActiveSkillBossResistibleSkillType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillBossResistibleSkillType(string(text))
	return nil
}


// Skill3ActiveSkillBossResistanceSkillCast 枚举类型定义
type Skill3ActiveSkillBossResistanceSkillCast string

const (
	Skill3ActiveSkillBossResistanceSkillCast_NONE Skill3ActiveSkillBossResistanceSkillCast = "none"
	Skill3ActiveSkillBossResistanceSkillCast_CAST Skill3ActiveSkillBossResistanceSkillCast = "cast"
	Skill3ActiveSkillBossResistanceSkillCast_FIRE_1 Skill3ActiveSkillBossResistanceSkillCast = "fire-1"
	Skill3ActiveSkillBossResistanceSkillCast_EXEC_1 Skill3ActiveSkillBossResistanceSkillCast = "exec-1"
	Skill3ActiveSkillBossResistanceSkillCast_FIRE_2 Skill3ActiveSkillBossResistanceSkillCast = "fire-2"
	Skill3ActiveSkillBossResistanceSkillCast_EXEC_2 Skill3ActiveSkillBossResistanceSkillCast = "exec-2"
	Skill3ActiveSkillBossResistanceSkillCast_FIRE_3 Skill3ActiveSkillBossResistanceSkillCast = "fire-3"
	Skill3ActiveSkillBossResistanceSkillCast_EXEC_3 Skill3ActiveSkillBossResistanceSkillCast = "exec-3"
	Skill3ActiveSkillBossResistanceSkillCast_FIRE_4 Skill3ActiveSkillBossResistanceSkillCast = "fire-4"
	Skill3ActiveSkillBossResistanceSkillCast_EXEC_4 Skill3ActiveSkillBossResistanceSkillCast = "exec-4"
	Skill3ActiveSkillBossResistanceSkillCast_FIRE_5 Skill3ActiveSkillBossResistanceSkillCast = "fire-5"
	Skill3ActiveSkillBossResistanceSkillCast_EXEC_5 Skill3ActiveSkillBossResistanceSkillCast = "exec-5"
	Skill3ActiveSkillBossResistanceSkillCast_FINISH Skill3ActiveSkillBossResistanceSkillCast = "finish"
)

func (t *Skill3ActiveSkillBossResistanceSkillCast) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillBossResistanceSkillCast(string(text))
	return nil
}


// Skill3ActiveSkillBossResistanceSkillExec 枚举类型定义
type Skill3ActiveSkillBossResistanceSkillExec string

const (
	Skill3ActiveSkillBossResistanceSkillExec_NONE Skill3ActiveSkillBossResistanceSkillExec = "none"
	Skill3ActiveSkillBossResistanceSkillExec_CAST Skill3ActiveSkillBossResistanceSkillExec = "cast"
	Skill3ActiveSkillBossResistanceSkillExec_FIRE_1 Skill3ActiveSkillBossResistanceSkillExec = "fire-1"
	Skill3ActiveSkillBossResistanceSkillExec_EXEC_1 Skill3ActiveSkillBossResistanceSkillExec = "exec-1"
	Skill3ActiveSkillBossResistanceSkillExec_FIRE_2 Skill3ActiveSkillBossResistanceSkillExec = "fire-2"
	Skill3ActiveSkillBossResistanceSkillExec_EXEC_2 Skill3ActiveSkillBossResistanceSkillExec = "exec-2"
	Skill3ActiveSkillBossResistanceSkillExec_FIRE_3 Skill3ActiveSkillBossResistanceSkillExec = "fire-3"
	Skill3ActiveSkillBossResistanceSkillExec_EXEC_3 Skill3ActiveSkillBossResistanceSkillExec = "exec-3"
	Skill3ActiveSkillBossResistanceSkillExec_FIRE_4 Skill3ActiveSkillBossResistanceSkillExec = "fire-4"
	Skill3ActiveSkillBossResistanceSkillExec_EXEC_4 Skill3ActiveSkillBossResistanceSkillExec = "exec-4"
	Skill3ActiveSkillBossResistanceSkillExec_FIRE_5 Skill3ActiveSkillBossResistanceSkillExec = "fire-5"
	Skill3ActiveSkillBossResistanceSkillExec_EXEC_5 Skill3ActiveSkillBossResistanceSkillExec = "exec-5"
	Skill3ActiveSkillBossResistanceSkillExec_FINISH Skill3ActiveSkillBossResistanceSkillExec = "finish"
)

func (t *Skill3ActiveSkillBossResistanceSkillExec) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillBossResistanceSkillExec(string(text))
	return nil
}


// Skill3ActiveSkillBossResistanceSkillFinish 枚举类型定义
type Skill3ActiveSkillBossResistanceSkillFinish string

const (
	Skill3ActiveSkillBossResistanceSkillFinish_NONE Skill3ActiveSkillBossResistanceSkillFinish = "none"
	Skill3ActiveSkillBossResistanceSkillFinish_CAST Skill3ActiveSkillBossResistanceSkillFinish = "cast"
	Skill3ActiveSkillBossResistanceSkillFinish_FIRE_1 Skill3ActiveSkillBossResistanceSkillFinish = "fire-1"
	Skill3ActiveSkillBossResistanceSkillFinish_EXEC_1 Skill3ActiveSkillBossResistanceSkillFinish = "exec-1"
	Skill3ActiveSkillBossResistanceSkillFinish_FIRE_2 Skill3ActiveSkillBossResistanceSkillFinish = "fire-2"
	Skill3ActiveSkillBossResistanceSkillFinish_EXEC_2 Skill3ActiveSkillBossResistanceSkillFinish = "exec-2"
	Skill3ActiveSkillBossResistanceSkillFinish_FIRE_3 Skill3ActiveSkillBossResistanceSkillFinish = "fire-3"
	Skill3ActiveSkillBossResistanceSkillFinish_EXEC_3 Skill3ActiveSkillBossResistanceSkillFinish = "exec-3"
	Skill3ActiveSkillBossResistanceSkillFinish_FIRE_4 Skill3ActiveSkillBossResistanceSkillFinish = "fire-4"
	Skill3ActiveSkillBossResistanceSkillFinish_EXEC_4 Skill3ActiveSkillBossResistanceSkillFinish = "exec-4"
	Skill3ActiveSkillBossResistanceSkillFinish_FIRE_5 Skill3ActiveSkillBossResistanceSkillFinish = "fire-5"
	Skill3ActiveSkillBossResistanceSkillFinish_EXEC_5 Skill3ActiveSkillBossResistanceSkillFinish = "exec-5"
	Skill3ActiveSkillBossResistanceSkillFinish_FINISH Skill3ActiveSkillBossResistanceSkillFinish = "finish"
)

func (t *Skill3ActiveSkillBossResistanceSkillFinish) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillBossResistanceSkillFinish(string(text))
	return nil
}


// Skill3ActiveSkillResistanceSkillType 枚举类型定义
type Skill3ActiveSkillResistanceSkillType string

const (
	Skill3ActiveSkillResistanceSkillType_NONE Skill3ActiveSkillResistanceSkillType = "none"
	Skill3ActiveSkillResistanceSkillType_IMMUNE_PARTY_ALL Skill3ActiveSkillResistanceSkillType = "immune-party-all"
	Skill3ActiveSkillResistanceSkillType_IMMUNE_PARTY_PROJECTILE Skill3ActiveSkillResistanceSkillType = "immune-party-projectile"
	Skill3ActiveSkillResistanceSkillType_IMMUNE_CASTER_TARGET_LONG Skill3ActiveSkillResistanceSkillType = "immune-caster-target-long"
	Skill3ActiveSkillResistanceSkillType_IMMUNE_CASTER_TARGET_SHORT Skill3ActiveSkillResistanceSkillType = "immune-caster-target-short"
	Skill3ActiveSkillResistanceSkillType_IMMUNE_CASTER_NONTARGET_MOVE Skill3ActiveSkillResistanceSkillType = "immune-caster-nontarget-move"
)

func (t *Skill3ActiveSkillResistanceSkillType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillResistanceSkillType(string(text))
	return nil
}


// Skill3ActiveSkillAutoCombatNpcResistibleSkillType 枚举类型定义
type Skill3ActiveSkillAutoCombatNpcResistibleSkillType string

const (
	Skill3ActiveSkillAutoCombatNpcResistibleSkillType_NONE Skill3ActiveSkillAutoCombatNpcResistibleSkillType = "none"
	Skill3ActiveSkillAutoCombatNpcResistibleSkillType_PARRY_COUNTER Skill3ActiveSkillAutoCombatNpcResistibleSkillType = "parry-counter"
	Skill3ActiveSkillAutoCombatNpcResistibleSkillType_MOVE Skill3ActiveSkillAutoCombatNpcResistibleSkillType = "move"
	Skill3ActiveSkillAutoCombatNpcResistibleSkillType_IMMUNE_TYPE_1 Skill3ActiveSkillAutoCombatNpcResistibleSkillType = "immune-type-1"
	Skill3ActiveSkillAutoCombatNpcResistibleSkillType_IMMUNE_TYPE_2 Skill3ActiveSkillAutoCombatNpcResistibleSkillType = "immune-type-2"
	Skill3ActiveSkillAutoCombatNpcResistibleSkillType_IMMUNE_TYPE_3 Skill3ActiveSkillAutoCombatNpcResistibleSkillType = "immune-type-3"
)

func (t *Skill3ActiveSkillAutoCombatNpcResistibleSkillType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillAutoCombatNpcResistibleSkillType(string(text))
	return nil
}


// Skill3ActiveSkillAutoCombatNpcResistanceSkillExec 枚举类型定义
type Skill3ActiveSkillAutoCombatNpcResistanceSkillExec string

const (
	Skill3ActiveSkillAutoCombatNpcResistanceSkillExec_NONE Skill3ActiveSkillAutoCombatNpcResistanceSkillExec = "none"
	Skill3ActiveSkillAutoCombatNpcResistanceSkillExec_CAST Skill3ActiveSkillAutoCombatNpcResistanceSkillExec = "cast"
	Skill3ActiveSkillAutoCombatNpcResistanceSkillExec_FIRE_1 Skill3ActiveSkillAutoCombatNpcResistanceSkillExec = "fire-1"
	Skill3ActiveSkillAutoCombatNpcResistanceSkillExec_EXEC_1 Skill3ActiveSkillAutoCombatNpcResistanceSkillExec = "exec-1"
	Skill3ActiveSkillAutoCombatNpcResistanceSkillExec_FIRE_2 Skill3ActiveSkillAutoCombatNpcResistanceSkillExec = "fire-2"
	Skill3ActiveSkillAutoCombatNpcResistanceSkillExec_EXEC_2 Skill3ActiveSkillAutoCombatNpcResistanceSkillExec = "exec-2"
	Skill3ActiveSkillAutoCombatNpcResistanceSkillExec_FIRE_3 Skill3ActiveSkillAutoCombatNpcResistanceSkillExec = "fire-3"
	Skill3ActiveSkillAutoCombatNpcResistanceSkillExec_EXEC_3 Skill3ActiveSkillAutoCombatNpcResistanceSkillExec = "exec-3"
	Skill3ActiveSkillAutoCombatNpcResistanceSkillExec_FIRE_4 Skill3ActiveSkillAutoCombatNpcResistanceSkillExec = "fire-4"
	Skill3ActiveSkillAutoCombatNpcResistanceSkillExec_EXEC_4 Skill3ActiveSkillAutoCombatNpcResistanceSkillExec = "exec-4"
	Skill3ActiveSkillAutoCombatNpcResistanceSkillExec_FIRE_5 Skill3ActiveSkillAutoCombatNpcResistanceSkillExec = "fire-5"
	Skill3ActiveSkillAutoCombatNpcResistanceSkillExec_EXEC_5 Skill3ActiveSkillAutoCombatNpcResistanceSkillExec = "exec-5"
	Skill3ActiveSkillAutoCombatNpcResistanceSkillExec_FINISH Skill3ActiveSkillAutoCombatNpcResistanceSkillExec = "finish"
)

func (t *Skill3ActiveSkillAutoCombatNpcResistanceSkillExec) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillAutoCombatNpcResistanceSkillExec(string(text))
	return nil
}


// Skill3ActiveSkillAutoCombatResistanceSkillType 枚举类型定义
type Skill3ActiveSkillAutoCombatResistanceSkillType string

const (
	Skill3ActiveSkillAutoCombatResistanceSkillType_NONE Skill3ActiveSkillAutoCombatResistanceSkillType = "none"
	Skill3ActiveSkillAutoCombatResistanceSkillType_PARRY_COUNTER Skill3ActiveSkillAutoCombatResistanceSkillType = "parry-counter"
	Skill3ActiveSkillAutoCombatResistanceSkillType_MOVE Skill3ActiveSkillAutoCombatResistanceSkillType = "move"
	Skill3ActiveSkillAutoCombatResistanceSkillType_IMMUNE_TYPE_1 Skill3ActiveSkillAutoCombatResistanceSkillType = "immune-type-1"
	Skill3ActiveSkillAutoCombatResistanceSkillType_IMMUNE_TYPE_2 Skill3ActiveSkillAutoCombatResistanceSkillType = "immune-type-2"
	Skill3ActiveSkillAutoCombatResistanceSkillType_IMMUNE_TYPE_3 Skill3ActiveSkillAutoCombatResistanceSkillType = "immune-type-3"
)

func (t *Skill3ActiveSkillAutoCombatResistanceSkillType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillAutoCombatResistanceSkillType(string(text))
	return nil
}


// Skill3ActiveSkillPhantomEndType 枚举类型定义
type Skill3ActiveSkillPhantomEndType string

const (
	Skill3ActiveSkillPhantomEndType_NONE Skill3ActiveSkillPhantomEndType = "none"
	Skill3ActiveSkillPhantomEndType_EXEC_END Skill3ActiveSkillPhantomEndType = "exec-end"
	Skill3ActiveSkillPhantomEndType_FINISH_END Skill3ActiveSkillPhantomEndType = "finish-end"
)

func (t *Skill3ActiveSkillPhantomEndType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillPhantomEndType(string(text))
	return nil
}


// Skill3ActiveSkillSummonedWeaponType 枚举类型定义
type Skill3ActiveSkillSummonedWeaponType string

const (
	Skill3ActiveSkillSummonedWeaponType_SUMMONED_NONE Skill3ActiveSkillSummonedWeaponType = "summoned-none"
	Skill3ActiveSkillSummonedWeaponType_SUMMONED_SWORD Skill3ActiveSkillSummonedWeaponType = "summoned-sword"
	Skill3ActiveSkillSummonedWeaponType_SUMMONED_GLOVE Skill3ActiveSkillSummonedWeaponType = "summoned-glove"
	Skill3ActiveSkillSummonedWeaponType_SUMMONED_HAMMER Skill3ActiveSkillSummonedWeaponType = "summoned-hammer"
	Skill3ActiveSkillSummonedWeaponType_SUMMONED_GUN Skill3ActiveSkillSummonedWeaponType = "summoned-gun"
)

func (t *Skill3ActiveSkillSummonedWeaponType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillSummonedWeaponType(string(text))
	return nil
}


// Skill3ActiveSkillGroundType 枚举类型定义
type Skill3ActiveSkillGroundType string

const (
	Skill3ActiveSkillGroundType_GROUND Skill3ActiveSkillGroundType = "ground"
	Skill3ActiveSkillGroundType_TARGET Skill3ActiveSkillGroundType = "target"
)

func (t *Skill3ActiveSkillGroundType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillGroundType(string(text))
	return nil
}


// Skill3ActiveSkillUiSpHealType 枚举类型定义
type Skill3ActiveSkillUiSpHealType string

const (
	Skill3ActiveSkillUiSpHealType_POINT Skill3ActiveSkillUiSpHealType = "point"
	Skill3ActiveSkillUiSpHealType_POINT_BELOW Skill3ActiveSkillUiSpHealType = "point-below"
	Skill3ActiveSkillUiSpHealType_POINT_ABOVE Skill3ActiveSkillUiSpHealType = "point-above"
	Skill3ActiveSkillUiSpHealType_BASE_MAX_PERCENT Skill3ActiveSkillUiSpHealType = "base-max-percent"
	Skill3ActiveSkillUiSpHealType_TOTAL_MAX_PERCENT Skill3ActiveSkillUiSpHealType = "total-max-percent"
	Skill3ActiveSkillUiSpHealType_CURRENT_PERCENT Skill3ActiveSkillUiSpHealType = "current-percent"
)

func (t *Skill3ActiveSkillUiSpHealType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillUiSpHealType(string(text))
	return nil
}


// Skill3ActiveSkillCastingTarget 枚举类型定义
type Skill3ActiveSkillCastingTarget string

const (
	Skill3ActiveSkillCastingTarget_NONE Skill3ActiveSkillCastingTarget = "none"
	Skill3ActiveSkillCastingTarget_SELF Skill3ActiveSkillCastingTarget = "self"
	Skill3ActiveSkillCastingTarget_TARGET Skill3ActiveSkillCastingTarget = "target"
	Skill3ActiveSkillCastingTarget_WIDE Skill3ActiveSkillCastingTarget = "wide"
	Skill3ActiveSkillCastingTarget_WIDE_LASER Skill3ActiveSkillCastingTarget = "wide-laser"
	Skill3ActiveSkillCastingTarget_GROUND Skill3ActiveSkillCastingTarget = "ground"
	Skill3ActiveSkillCastingTarget_GROUND_TARGET Skill3ActiveSkillCastingTarget = "ground-target"
	Skill3ActiveSkillCastingTarget_MOUNT Skill3ActiveSkillCastingTarget = "mount"
	Skill3ActiveSkillCastingTarget_CATCH Skill3ActiveSkillCastingTarget = "catch"
	Skill3ActiveSkillCastingTarget_INHALATION Skill3ActiveSkillCastingTarget = "inhalation"
	Skill3ActiveSkillCastingTarget_SILVERSTRING Skill3ActiveSkillCastingTarget = "silverstring"
)

func (t *Skill3ActiveSkillCastingTarget) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillCastingTarget(string(text))
	return nil
}


// Skill3ActiveSkillAttachBoneType 枚举类型定义
type Skill3ActiveSkillAttachBoneType string

const (
	Skill3ActiveSkillAttachBoneType_NONE Skill3ActiveSkillAttachBoneType = "none"
	Skill3ActiveSkillAttachBoneType_TO_CASTER Skill3ActiveSkillAttachBoneType = "to-caster"
	Skill3ActiveSkillAttachBoneType_MOUNT Skill3ActiveSkillAttachBoneType = "mount"
	Skill3ActiveSkillAttachBoneType_TO_TARGET Skill3ActiveSkillAttachBoneType = "to-target"
	Skill3ActiveSkillAttachBoneType_TO_CASTER_POS_ONLY Skill3ActiveSkillAttachBoneType = "to-caster-pos-only"
	Skill3ActiveSkillAttachBoneType_TO_TARGET_POS_ONLY Skill3ActiveSkillAttachBoneType = "to-target-pos-only"
)

func (t *Skill3ActiveSkillAttachBoneType) UnmarshalText(text []byte) error {
	*t = Skill3ActiveSkillAttachBoneType(string(text))
	return nil
}


// Skill3PassiveSkill 子结构
type Skill3PassiveSkill struct {
	PassiveEffect    []string `bns:"passive-effect;repeat:8;max:0" json:"passive-effect" xml:"passive-effect,attr"`
	SummonedJob      models.JobSeq `bns:"summoned-job;max:0;default:job-none" json:"summoned-job" xml:"summoned-job,attr"`
	SummonedUseOnly  bool `bns:"summoned-use-only;max:0;default:n" json:"summoned-use-only" xml:"summoned-use-only,attr"`
}

// Skill3Action 子结构
type Skill3Action struct {
	ActionType               Skill3ActionActionType `bns:"action-type;required:true;max:0" json:"action-type" xml:"action-type,attr"`
	MaxHyperEnergyPoint      int32 `bns:"max-hyper-energy-point;max:60000;default:0" json:"max-hyper-energy-point" xml:"max-hyper-energy-point,attr"`
	ConsumeHyperEnergyPoint  int16 `bns:"consume-hyper-energy-point;required:true;max:100" json:"consume-hyper-energy-point" xml:"consume-hyper-energy-point,attr"`
}

// Skill3ActionActionType 枚举类型定义
type Skill3ActionActionType string

const (
	Skill3ActionActionType_AIRDASH Skill3ActionActionType = "airdash"
	Skill3ActionActionType_PICKUP_DEADBODY Skill3ActionActionType = "pickup-deadbody"
	Skill3ActionActionType_PUTDOWN_DEADBODY Skill3ActionActionType = "putdown-deadbody"
	Skill3ActionActionType_SPRINT Skill3ActionActionType = "sprint"
	Skill3ActionActionType_DRIFT Skill3ActionActionType = "drift"
	Skill3ActionActionType_BOOST Skill3ActionActionType = "boost"
	Skill3ActionActionType_DIVE Skill3ActionActionType = "dive"
	Skill3ActionActionType_WALL_MOVE Skill3ActionActionType = "wall-move"
	Skill3ActionActionType_GLIDE Skill3ActionActionType = "glide"
	Skill3ActionActionType_EVENT_JUMP Skill3ActionActionType = "event-jump"
	Skill3ActionActionType_ROCKET_START Skill3ActionActionType = "rocket-start"
	Skill3ActionActionType_HYPER_MOVE Skill3ActionActionType = "hyper-move"
)

func (t *Skill3ActionActionType) UnmarshalText(text []byte) error {
	*t = Skill3ActionActionType(string(text))
	return nil
}

