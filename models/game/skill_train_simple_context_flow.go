package game

import (
	"bnszs-data/models"
)

// SkillTrainSimpleContextFlow 模型
type SkillTrainSimpleContextFlow struct {
	models.Record
	Job                      models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	JobStyle                 SkillTrainSimpleContextFlowJobStyle `bns:"job-style;key:true;required:true;max:0" json:"job-style" xml:"job-style,attr"`
	KeyCommand               SkillTrainSimpleContextFlowKeyCommand `bns:"key-command;key:true;required:true;max:0" json:"key-command" xml:"key-command,attr"`
	FunctionId               int8 `bns:"function-id;key:true;required:true;max:255" json:"function-id" xml:"function-id,attr"`
	KeyIndex                 int8 `bns:"key-index;key:true;required:true;max:255" json:"key-index" xml:"key-index,attr"`
	EquipItemRune1           string `bns:"equip-item-rune-1;max:0;default:none" json:"equip-item-rune-1" xml:"equip-item-rune-1,attr"`
	EquipItemRune2           string `bns:"equip-item-rune-2;max:0;default:none" json:"equip-item-rune-2" xml:"equip-item-rune-2,attr"`
	EquipItemBracelet        string `bns:"equip-item-bracelet;max:0;default:none" json:"equip-item-bracelet" xml:"equip-item-bracelet,attr"`
	KeyText                  string `bns:"key-text;max:0" json:"key-text" xml:"key-text,attr"`
	FunctionName             string `bns:"function-name;max:0" json:"function-name" xml:"function-name,attr"`
	SkillId                  []int32 `bns:"skill-id;repeat:30;min:-2147483647;default:0" json:"skill-id" xml:"skill-id,attr"`
	VariationId              []int8 `bns:"variation-id;repeat:30;min:-128;max:127;default:0" json:"variation-id" xml:"variation-id,attr"`
	ConditionIconNormalText  []string `bns:"condition-icon-normal-text;repeat:30;max:0" json:"condition-icon-normal-text" xml:"condition-icon-normal-text,attr"`
	ConditionIconOverText    []string `bns:"condition-icon-over-text;repeat:30;max:0" json:"condition-icon-over-text" xml:"condition-icon-over-text,attr"`
	ConditionTooltipText     []string `bns:"condition-tooltip-text;repeat:30;max:0" json:"condition-tooltip-text" xml:"condition-tooltip-text,attr"`
}

// 指定表名
func (SkillTrainSimpleContextFlow) TableName() string {
	return "SkillTrainSimpleContextFlowData.xml"
}

// 指定版本
func (SkillTrainSimpleContextFlow) TableVersion() string {
	return "0.5"
}


// SkillTrainSimpleContextFlowJobStyle 枚举类型定义
type SkillTrainSimpleContextFlowJobStyle string

const (
	SkillTrainSimpleContextFlowJobStyle_BASE_1 SkillTrainSimpleContextFlowJobStyle = "base-1"
	SkillTrainSimpleContextFlowJobStyle_BASE_2 SkillTrainSimpleContextFlowJobStyle = "base-2"
	SkillTrainSimpleContextFlowJobStyle_BASE_3 SkillTrainSimpleContextFlowJobStyle = "base-3"
	SkillTrainSimpleContextFlowJobStyle_BASE_4 SkillTrainSimpleContextFlowJobStyle = "base-4"
	SkillTrainSimpleContextFlowJobStyle_BASE_5 SkillTrainSimpleContextFlowJobStyle = "base-5"
	SkillTrainSimpleContextFlowJobStyle_ADVANCED_1 SkillTrainSimpleContextFlowJobStyle = "advanced-1"
	SkillTrainSimpleContextFlowJobStyle_ADVANCED_2 SkillTrainSimpleContextFlowJobStyle = "advanced-2"
	SkillTrainSimpleContextFlowJobStyle_ADVANCED_3 SkillTrainSimpleContextFlowJobStyle = "advanced-3"
	SkillTrainSimpleContextFlowJobStyle_ADVANCED_4 SkillTrainSimpleContextFlowJobStyle = "advanced-4"
	SkillTrainSimpleContextFlowJobStyle_ADVANCED_5 SkillTrainSimpleContextFlowJobStyle = "advanced-5"
)

func (t *SkillTrainSimpleContextFlowJobStyle) UnmarshalText(text []byte) error {
	*t = SkillTrainSimpleContextFlowJobStyle(string(text))
	return nil
}


// SkillTrainSimpleContextFlowKeyCommand 枚举类型定义
type SkillTrainSimpleContextFlowKeyCommand string

const (
	SkillTrainSimpleContextFlowKeyCommand_NONE SkillTrainSimpleContextFlowKeyCommand = "none"
	SkillTrainSimpleContextFlowKeyCommand_ACTION1 SkillTrainSimpleContextFlowKeyCommand = "action1"
	SkillTrainSimpleContextFlowKeyCommand_ACTION2 SkillTrainSimpleContextFlowKeyCommand = "action2"
	SkillTrainSimpleContextFlowKeyCommand_ACTION3 SkillTrainSimpleContextFlowKeyCommand = "action3"
	SkillTrainSimpleContextFlowKeyCommand_CLASSIC_ACTION1 SkillTrainSimpleContextFlowKeyCommand = "classic-action1"
	SkillTrainSimpleContextFlowKeyCommand_CLASSIC_ACTION2 SkillTrainSimpleContextFlowKeyCommand = "classic-action2"
	SkillTrainSimpleContextFlowKeyCommand_CLASSIC_ACTION3 SkillTrainSimpleContextFlowKeyCommand = "classic-action3"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_RECOMMEND SkillTrainSimpleContextFlowKeyCommand = "skill-recommend"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_STANCE SkillTrainSimpleContextFlowKeyCommand = "skill-stance"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_SLOT1 SkillTrainSimpleContextFlowKeyCommand = "skill-slot1"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_SLOT2 SkillTrainSimpleContextFlowKeyCommand = "skill-slot2"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_SLOT3 SkillTrainSimpleContextFlowKeyCommand = "skill-slot3"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_SLOT4 SkillTrainSimpleContextFlowKeyCommand = "skill-slot4"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_SLOT5 SkillTrainSimpleContextFlowKeyCommand = "skill-slot5"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_SLOT6 SkillTrainSimpleContextFlowKeyCommand = "skill-slot6"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_SLOT7 SkillTrainSimpleContextFlowKeyCommand = "skill-slot7"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_SLOT8 SkillTrainSimpleContextFlowKeyCommand = "skill-slot8"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_SLOT9 SkillTrainSimpleContextFlowKeyCommand = "skill-slot9"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_SLOT10 SkillTrainSimpleContextFlowKeyCommand = "skill-slot10"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_SLOT11 SkillTrainSimpleContextFlowKeyCommand = "skill-slot11"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_SLOT12 SkillTrainSimpleContextFlowKeyCommand = "skill-slot12"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_Q SkillTrainSimpleContextFlowKeyCommand = "skill-q"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_E SkillTrainSimpleContextFlowKeyCommand = "skill-e"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_SPECIAL_1 SkillTrainSimpleContextFlowKeyCommand = "skill-special-1"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_SPECIAL_2 SkillTrainSimpleContextFlowKeyCommand = "skill-special-2"
	SkillTrainSimpleContextFlowKeyCommand_ITEM_SLOT1 SkillTrainSimpleContextFlowKeyCommand = "item-slot1"
	SkillTrainSimpleContextFlowKeyCommand_ITEM_SLOT2 SkillTrainSimpleContextFlowKeyCommand = "item-slot2"
	SkillTrainSimpleContextFlowKeyCommand_ITEM_SLOT3 SkillTrainSimpleContextFlowKeyCommand = "item-slot3"
	SkillTrainSimpleContextFlowKeyCommand_ITEM_SLOT4 SkillTrainSimpleContextFlowKeyCommand = "item-slot4"
	SkillTrainSimpleContextFlowKeyCommand_EXTRA_SKILL_SLOT5 SkillTrainSimpleContextFlowKeyCommand = "extra-skill-slot5"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_DUEL_TAG SkillTrainSimpleContextFlowKeyCommand = "skill-duel-tag"
	SkillTrainSimpleContextFlowKeyCommand_SKILL_DUEL_NPC_CHALLENGE SkillTrainSimpleContextFlowKeyCommand = "skill-duel-npc-challenge"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_HELP SkillTrainSimpleContextFlowKeyCommand = "toggle-help"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_DUNGEON_GUIDE SkillTrainSimpleContextFlowKeyCommand = "toggle-dungeon-guide"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_INVENTORY SkillTrainSimpleContextFlowKeyCommand = "toggle-inventory"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_GEM SkillTrainSimpleContextFlowKeyCommand = "toggle-gem"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_EQUIPPED SkillTrainSimpleContextFlowKeyCommand = "toggle-equipped"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_SKILL_BOOK SkillTrainSimpleContextFlowKeyCommand = "toggle-skill-book"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_QUEST_JOURNAL SkillTrainSimpleContextFlowKeyCommand = "toggle-quest-journal"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_MINIMAP_SCALE SkillTrainSimpleContextFlowKeyCommand = "toggle-minimap-scale"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_MINIMAP_VISIBLE SkillTrainSimpleContextFlowKeyCommand = "toggle-minimap-visible"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_QUEST_QUICK_SLOT SkillTrainSimpleContextFlowKeyCommand = "toggle-quest-quick-slot"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_COLLECT_MANUFACTURE SkillTrainSimpleContextFlowKeyCommand = "toggle-collect-manufacture"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_PETITION SkillTrainSimpleContextFlowKeyCommand = "toggle-petition"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_OPTION SkillTrainSimpleContextFlowKeyCommand = "toggle-option"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_MINIMAP_ALPHA SkillTrainSimpleContextFlowKeyCommand = "toggle-minimap-alpha"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_PARTY_PANEL SkillTrainSimpleContextFlowKeyCommand = "toggle-party-panel"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_PARTY_MARK SkillTrainSimpleContextFlowKeyCommand = "toggle-party-mark"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_PARTY_SEARCH SkillTrainSimpleContextFlowKeyCommand = "toggle-party-search"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_HUD_CUSTOMIZE SkillTrainSimpleContextFlowKeyCommand = "toggle-hud-customize"
	SkillTrainSimpleContextFlowKeyCommand_PARTY_MATCH SkillTrainSimpleContextFlowKeyCommand = "party-match"
	SkillTrainSimpleContextFlowKeyCommand_MANUAL_TARGETING SkillTrainSimpleContextFlowKeyCommand = "manual-targeting"
	SkillTrainSimpleContextFlowKeyCommand_STRAFE_LEFT SkillTrainSimpleContextFlowKeyCommand = "strafe-left"
	SkillTrainSimpleContextFlowKeyCommand_STRAFE_RIGHT SkillTrainSimpleContextFlowKeyCommand = "strafe-right"
	SkillTrainSimpleContextFlowKeyCommand_DASH_FORWARD SkillTrainSimpleContextFlowKeyCommand = "dash-forward"
	SkillTrainSimpleContextFlowKeyCommand_MOVE_FORWARD SkillTrainSimpleContextFlowKeyCommand = "move-forward"
	SkillTrainSimpleContextFlowKeyCommand_MOVE_BACKWARD SkillTrainSimpleContextFlowKeyCommand = "move-backward"
	SkillTrainSimpleContextFlowKeyCommand_TURN_LEFT SkillTrainSimpleContextFlowKeyCommand = "turn-left"
	SkillTrainSimpleContextFlowKeyCommand_TURN_RIGHT SkillTrainSimpleContextFlowKeyCommand = "turn-right"
	SkillTrainSimpleContextFlowKeyCommand_JUMP_UP SkillTrainSimpleContextFlowKeyCommand = "jump-up"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_WALK_RUN SkillTrainSimpleContextFlowKeyCommand = "toggle-walk-run"
	SkillTrainSimpleContextFlowKeyCommand_SOCIAL_ACTION1 SkillTrainSimpleContextFlowKeyCommand = "social-action1"
	SkillTrainSimpleContextFlowKeyCommand_SOCIAL_ACTION2 SkillTrainSimpleContextFlowKeyCommand = "social-action2"
	SkillTrainSimpleContextFlowKeyCommand_SOCIAL_ACTION3 SkillTrainSimpleContextFlowKeyCommand = "social-action3"
	SkillTrainSimpleContextFlowKeyCommand_SOCIAL_ACTION4 SkillTrainSimpleContextFlowKeyCommand = "social-action4"
	SkillTrainSimpleContextFlowKeyCommand_SOCIAL_ACTION5 SkillTrainSimpleContextFlowKeyCommand = "social-action5"
	SkillTrainSimpleContextFlowKeyCommand_SOCIAL_ACTION6 SkillTrainSimpleContextFlowKeyCommand = "social-action6"
	SkillTrainSimpleContextFlowKeyCommand_SOCIAL_ACTION7 SkillTrainSimpleContextFlowKeyCommand = "social-action7"
	SkillTrainSimpleContextFlowKeyCommand_SOCIAL_ACTION8 SkillTrainSimpleContextFlowKeyCommand = "social-action8"
	SkillTrainSimpleContextFlowKeyCommand_SOCIAL_ACTION9 SkillTrainSimpleContextFlowKeyCommand = "social-action9"
	SkillTrainSimpleContextFlowKeyCommand_SOCIAL_ACTION10 SkillTrainSimpleContextFlowKeyCommand = "social-action10"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_AUTO_MOVE_FORWARD SkillTrainSimpleContextFlowKeyCommand = "toggle-auto-move-forward"
	SkillTrainSimpleContextFlowKeyCommand_ENTER_SLASH_CHATTING SkillTrainSimpleContextFlowKeyCommand = "enter-slash-chatting"
	SkillTrainSimpleContextFlowKeyCommand_ENTER_NORMAL_CHATTING SkillTrainSimpleContextFlowKeyCommand = "enter-normal-chatting"
	SkillTrainSimpleContextFlowKeyCommand_ENTER_PARTY_CHATTING SkillTrainSimpleContextFlowKeyCommand = "enter-party-chatting"
	SkillTrainSimpleContextFlowKeyCommand_ENTER_LOCAL_CHATTING SkillTrainSimpleContextFlowKeyCommand = "enter-local-chatting"
	SkillTrainSimpleContextFlowKeyCommand_ENTER_PRIVATE_CHATTING SkillTrainSimpleContextFlowKeyCommand = "enter-private-chatting"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_HUD SkillTrainSimpleContextFlowKeyCommand = "toggle-hud"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_LIGHT_HUD_MODE SkillTrainSimpleContextFlowKeyCommand = "toggle-light-hud-mode"
	SkillTrainSimpleContextFlowKeyCommand_CAMERA_UP SkillTrainSimpleContextFlowKeyCommand = "camera-up"
	SkillTrainSimpleContextFlowKeyCommand_CAMERA_DOWN SkillTrainSimpleContextFlowKeyCommand = "camera-down"
	SkillTrainSimpleContextFlowKeyCommand_CAMERA_ZOOMIN SkillTrainSimpleContextFlowKeyCommand = "camera-zoomin"
	SkillTrainSimpleContextFlowKeyCommand_CAMERA_ZOOMOUT SkillTrainSimpleContextFlowKeyCommand = "camera-zoomout"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_VOICE_CHAT_OPTION SkillTrainSimpleContextFlowKeyCommand = "toggle-voice-chat-option"
	SkillTrainSimpleContextFlowKeyCommand_MARK1 SkillTrainSimpleContextFlowKeyCommand = "mark1"
	SkillTrainSimpleContextFlowKeyCommand_MARK2 SkillTrainSimpleContextFlowKeyCommand = "mark2"
	SkillTrainSimpleContextFlowKeyCommand_MARK3 SkillTrainSimpleContextFlowKeyCommand = "mark3"
	SkillTrainSimpleContextFlowKeyCommand_MARK4 SkillTrainSimpleContextFlowKeyCommand = "mark4"
	SkillTrainSimpleContextFlowKeyCommand_MARK5 SkillTrainSimpleContextFlowKeyCommand = "mark5"
	SkillTrainSimpleContextFlowKeyCommand_MARK6 SkillTrainSimpleContextFlowKeyCommand = "mark6"
	SkillTrainSimpleContextFlowKeyCommand_MARK7 SkillTrainSimpleContextFlowKeyCommand = "mark7"
	SkillTrainSimpleContextFlowKeyCommand_MARK8 SkillTrainSimpleContextFlowKeyCommand = "mark8"
	SkillTrainSimpleContextFlowKeyCommand_MARK_TIMER SkillTrainSimpleContextFlowKeyCommand = "mark-timer"
	SkillTrainSimpleContextFlowKeyCommand_MARK_TIMER_IMMUNE_BREAK_DOWN SkillTrainSimpleContextFlowKeyCommand = "mark-timer-immune-break-down"
	SkillTrainSimpleContextFlowKeyCommand_MARK_TIMER_IMMUNE_BREAK_KNEEL SkillTrainSimpleContextFlowKeyCommand = "mark-timer-immune-break-kneel"
	SkillTrainSimpleContextFlowKeyCommand_MARK_TIMER_IMMUNE_BREAK_STUN SkillTrainSimpleContextFlowKeyCommand = "mark-timer-immune-break-stun"
	SkillTrainSimpleContextFlowKeyCommand_MARK_TIMER_IMMUNE_BREAK_KNOCKBACK SkillTrainSimpleContextFlowKeyCommand = "mark-timer-immune-break-knockback"
	SkillTrainSimpleContextFlowKeyCommand_UNMARK SkillTrainSimpleContextFlowKeyCommand = "unmark"
	SkillTrainSimpleContextFlowKeyCommand_HEADLINE_START_TIMER SkillTrainSimpleContextFlowKeyCommand = "headline-start-timer"
	SkillTrainSimpleContextFlowKeyCommand_MINIMAP_DEPTH_PLUS SkillTrainSimpleContextFlowKeyCommand = "minimap-depth-plus"
	SkillTrainSimpleContextFlowKeyCommand_MINIMAP_DEPTH_MINUS SkillTrainSimpleContextFlowKeyCommand = "minimap-depth-minus"
	SkillTrainSimpleContextFlowKeyCommand_ROTATE_CAMERA SkillTrainSimpleContextFlowKeyCommand = "rotate-camera"
	SkillTrainSimpleContextFlowKeyCommand_ROTATE_PLAYER SkillTrainSimpleContextFlowKeyCommand = "rotate-player"
	SkillTrainSimpleContextFlowKeyCommand_RESET_CAMERA SkillTrainSimpleContextFlowKeyCommand = "reset-camera"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_BNS SkillTrainSimpleContextFlowKeyCommand = "toggle-bns"
	SkillTrainSimpleContextFlowKeyCommand_NOTIFICATION_ACCEPT SkillTrainSimpleContextFlowKeyCommand = "notification-accept"
	SkillTrainSimpleContextFlowKeyCommand_NOTIFICATION_DECLINE SkillTrainSimpleContextFlowKeyCommand = "notification-decline"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_JOYPAD_UI_MODE SkillTrainSimpleContextFlowKeyCommand = "toggle-joypad-ui-mode"
	SkillTrainSimpleContextFlowKeyCommand_CLOSE_FLOATING_PANELS SkillTrainSimpleContextFlowKeyCommand = "close-floating-panels"
	SkillTrainSimpleContextFlowKeyCommand_JOYPAD_ESC SkillTrainSimpleContextFlowKeyCommand = "joypad-esc"
	SkillTrainSimpleContextFlowKeyCommand_JOYPAD_SET_MOUSE_POSITION SkillTrainSimpleContextFlowKeyCommand = "joypad-set-mouse-position"
	SkillTrainSimpleContextFlowKeyCommand_JOYPAD_TOGGLE_ROTATE_TYPE SkillTrainSimpleContextFlowKeyCommand = "joypad-toggle-rotate-type"
	SkillTrainSimpleContextFlowKeyCommand_TURN_ON_SOCIAL_MODE SkillTrainSimpleContextFlowKeyCommand = "turn-on-social-mode"
	SkillTrainSimpleContextFlowKeyCommand_ENTER_PARTY_SEARCH_CHANNEL_IN_PARTY_MATCH SkillTrainSimpleContextFlowKeyCommand = "enter-party-search-channel-in-party-match"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_SNS SkillTrainSimpleContextFlowKeyCommand = "toggle-sns"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_POWERBOOK SkillTrainSimpleContextFlowKeyCommand = "toggle-powerbook"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_SKILL_POWERBOOK SkillTrainSimpleContextFlowKeyCommand = "toggle-skill-powerbook"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_NSHOP SkillTrainSimpleContextFlowKeyCommand = "toggle-nshop"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_CHARACTER_INFO SkillTrainSimpleContextFlowKeyCommand = "toggle-character-info"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_MARKET SkillTrainSimpleContextFlowKeyCommand = "toggle-market"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_MONEY_MARKET SkillTrainSimpleContextFlowKeyCommand = "toggle-money-market"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_POSTBOX SkillTrainSimpleContextFlowKeyCommand = "toggle-postbox"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_TENCENT_IN_GAME_SHOP SkillTrainSimpleContextFlowKeyCommand = "toggle-tencent-in-game-shop"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_TENCENT_CROSS SkillTrainSimpleContextFlowKeyCommand = "toggle-tencent-cross"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_SECOND_PASSWORD SkillTrainSimpleContextFlowKeyCommand = "toggle-second-password"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_ACHIEVEMENT SkillTrainSimpleContextFlowKeyCommand = "toggle-achievement"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_PC_FILTER_HIDDEN SkillTrainSimpleContextFlowKeyCommand = "toggle-pc-filter-hidden"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_GUILD2 SkillTrainSimpleContextFlowKeyCommand = "toggle-guild2"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_ECONOMY_COMMUNICATION SkillTrainSimpleContextFlowKeyCommand = "toggle-economy-communication"
	SkillTrainSimpleContextFlowKeyCommand_CANCEL_ORDER SkillTrainSimpleContextFlowKeyCommand = "cancel-order"
	SkillTrainSimpleContextFlowKeyCommand_INVITE_PARTY SkillTrainSimpleContextFlowKeyCommand = "invite-party"
	SkillTrainSimpleContextFlowKeyCommand_DUEL_START SkillTrainSimpleContextFlowKeyCommand = "duel-start"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_FRIEND SkillTrainSimpleContextFlowKeyCommand = "toggle-friend"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_WARDROBE SkillTrainSimpleContextFlowKeyCommand = "toggle-wardrobe"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_DRAGON_JADE_SHOP SkillTrainSimpleContextFlowKeyCommand = "toggle-dragon-jade-shop"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_RANKING SkillTrainSimpleContextFlowKeyCommand = "toggle-ranking"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_INGAME_NOTICE SkillTrainSimpleContextFlowKeyCommand = "toggle-ingame-notice"
	SkillTrainSimpleContextFlowKeyCommand_CHANGE_ITEM_BAR_PAGE SkillTrainSimpleContextFlowKeyCommand = "change-item-bar-page"
	SkillTrainSimpleContextFlowKeyCommand_DUEL_TAG_ORDER_FIRST SkillTrainSimpleContextFlowKeyCommand = "duel-tag-order-first"
	SkillTrainSimpleContextFlowKeyCommand_DUEL_TAG_ORDER_RANDOM SkillTrainSimpleContextFlowKeyCommand = "duel-tag-order-random"
	SkillTrainSimpleContextFlowKeyCommand_LEAVE_ARENA_SQUARE SkillTrainSimpleContextFlowKeyCommand = "leave-arena-square"
	SkillTrainSimpleContextFlowKeyCommand_QUICK_TURN SkillTrainSimpleContextFlowKeyCommand = "quick-turn"
	SkillTrainSimpleContextFlowKeyCommand_JOYPAD_SPECIAL_FUNCTION1 SkillTrainSimpleContextFlowKeyCommand = "joypad-special-function1"
	SkillTrainSimpleContextFlowKeyCommand_JOYPAD_SPECIAL_FUNCTION2 SkillTrainSimpleContextFlowKeyCommand = "joypad-special-function2"
	SkillTrainSimpleContextFlowKeyCommand_ACCELERATE_MOUSE_CURSOR_SPEED SkillTrainSimpleContextFlowKeyCommand = "accelerate-mouse-cursor-speed"
	SkillTrainSimpleContextFlowKeyCommand_JOYPAD_MOUSE_LEFT_BUTTON SkillTrainSimpleContextFlowKeyCommand = "joypad-mouse-left-button"
	SkillTrainSimpleContextFlowKeyCommand_JOYPAD_MOUSE_RIGHT_BUTTON SkillTrainSimpleContextFlowKeyCommand = "joypad-mouse-right-button"
	SkillTrainSimpleContextFlowKeyCommand_CHANGE_PET_FILTER_HIDDEN SkillTrainSimpleContextFlowKeyCommand = "change-pet-filter-hidden"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_DAMAGE_METER SkillTrainSimpleContextFlowKeyCommand = "toggle-damage-meter"
	SkillTrainSimpleContextFlowKeyCommand_DUEL_CAMERA_FITPAWN_NEW SkillTrainSimpleContextFlowKeyCommand = "duel-camera-fitpawn-new"
	SkillTrainSimpleContextFlowKeyCommand_DUEL_CAMERA_FREE_NEW SkillTrainSimpleContextFlowKeyCommand = "duel-camera-free-new"
	SkillTrainSimpleContextFlowKeyCommand_DUEL_CAMERA_QUATER_NEW SkillTrainSimpleContextFlowKeyCommand = "duel-camera-quater-new"
	SkillTrainSimpleContextFlowKeyCommand_DUEL_CAMERA_ALPHA_NEW SkillTrainSimpleContextFlowKeyCommand = "duel-camera-alpha-new"
	SkillTrainSimpleContextFlowKeyCommand_DUEL_CAMERA_BETA_NEW SkillTrainSimpleContextFlowKeyCommand = "duel-camera-beta-new"
	SkillTrainSimpleContextFlowKeyCommand_DUEL_CAMERA_FREE_UP_NEW SkillTrainSimpleContextFlowKeyCommand = "duel-camera-free-up-new"
	SkillTrainSimpleContextFlowKeyCommand_DUEL_CAMERA_FREE_DOWN_NEW SkillTrainSimpleContextFlowKeyCommand = "duel-camera-free-down-new"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_GOODS_STORE SkillTrainSimpleContextFlowKeyCommand = "toggle-goods-store"
	SkillTrainSimpleContextFlowKeyCommand_ENTER_SKILL_TRAINING_ROOM SkillTrainSimpleContextFlowKeyCommand = "enter-skill-training-room"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_ARENA_ENTRANCE SkillTrainSimpleContextFlowKeyCommand = "toggle-arena-entrance"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_APPEARANCE_PICTORIAL SkillTrainSimpleContextFlowKeyCommand = "toggle-appearance-pictorial"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_HYBRID_MODE SkillTrainSimpleContextFlowKeyCommand = "toggle-hybrid-mode"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_PERSONAL_CUSTOMIZE SkillTrainSimpleContextFlowKeyCommand = "toggle-personal-customize"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_CONTEXT_SIMPLE_MODE SkillTrainSimpleContextFlowKeyCommand = "toggle-context-simple-mode"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_MENTORING SkillTrainSimpleContextFlowKeyCommand = "toggle-mentoring"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_PVP_ENABLE SkillTrainSimpleContextFlowKeyCommand = "toggle-pvp-enable"
	SkillTrainSimpleContextFlowKeyCommand_NOVA_EQUIP_SKILL_QUICK_SLOT SkillTrainSimpleContextFlowKeyCommand = "nova-equip-skill-quick-slot"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_ACCOUNT_CONTENTS SkillTrainSimpleContextFlowKeyCommand = "toggle-account-contents"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_CONTENTS_JOURNAL_2 SkillTrainSimpleContextFlowKeyCommand = "toggle-contents-journal-2"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_FISH_COLLECTING SkillTrainSimpleContextFlowKeyCommand = "toggle-fish-collecting"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_SLATE SkillTrainSimpleContextFlowKeyCommand = "toggle-slate"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_AUTO_MODE SkillTrainSimpleContextFlowKeyCommand = "toggle-auto-mode"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_AUTO_MODE_OPTION SkillTrainSimpleContextFlowKeyCommand = "toggle-auto-mode-option"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_AUTO_MODE_ENABLE_ITEM_SUPPORT SkillTrainSimpleContextFlowKeyCommand = "toggle-auto-mode-enable-item-support"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_PVP_DATA SkillTrainSimpleContextFlowKeyCommand = "toggle-pvp-data"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_RIDE_VEHICLE SkillTrainSimpleContextFlowKeyCommand = "toggle-ride-vehicle"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_MUSEUM SkillTrainSimpleContextFlowKeyCommand = "toggle-museum"
	SkillTrainSimpleContextFlowKeyCommand_EQUIP_SPARE_ITEM SkillTrainSimpleContextFlowKeyCommand = "equip-spare-item"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_CHAT_MINIMIZE SkillTrainSimpleContextFlowKeyCommand = "toggle-chat-minimize"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_RANKING2 SkillTrainSimpleContextFlowKeyCommand = "toggle-ranking2"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_GLYPH_INVENTORY SkillTrainSimpleContextFlowKeyCommand = "toggle-glyph-inventory"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_CONSTELLATION SkillTrainSimpleContextFlowKeyCommand = "toggle-constellation"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_SEALED_SCROLL SkillTrainSimpleContextFlowKeyCommand = "toggle-sealed-scroll"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_INTER_BATTLE_FIELD SkillTrainSimpleContextFlowKeyCommand = "toggle-inter-battle-field"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_WANTED_MISSION SkillTrainSimpleContextFlowKeyCommand = "toggle-wanted-mission"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_EXPEDITION SkillTrainSimpleContextFlowKeyCommand = "toggle-expedition"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_GAME_INFORMATION SkillTrainSimpleContextFlowKeyCommand = "toggle-game-information"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_MARK_MODE SkillTrainSimpleContextFlowKeyCommand = "toggle-mark-mode"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_RELIC_INVENTORY SkillTrainSimpleContextFlowKeyCommand = "toggle-relic-inventory"
	SkillTrainSimpleContextFlowKeyCommand_ZONE_EXIT SkillTrainSimpleContextFlowKeyCommand = "zone-exit"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_NEOPASS SkillTrainSimpleContextFlowKeyCommand = "toggle-neopass"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_NOTIFICATION_CENTER SkillTrainSimpleContextFlowKeyCommand = "toggle-notification-center"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_JOYPAD_LOCK_ON SkillTrainSimpleContextFlowKeyCommand = "toggle-joypad-lock-on"
	SkillTrainSimpleContextFlowKeyCommand_JOYPAD_DASH_BACKWARD SkillTrainSimpleContextFlowKeyCommand = "joypad-dash-backward"
	SkillTrainSimpleContextFlowKeyCommand_CLASSIC_CONTROL_MODE_LOCK_ON SkillTrainSimpleContextFlowKeyCommand = "classic-control-mode-lock-on"
	SkillTrainSimpleContextFlowKeyCommand_TOGGLE_VOICE_CHAT_MUTE SkillTrainSimpleContextFlowKeyCommand = "toggle-voice-chat-mute"
)

func (t *SkillTrainSimpleContextFlowKeyCommand) UnmarshalText(text []byte) error {
	*t = SkillTrainSimpleContextFlowKeyCommand(string(text))
	return nil
}

