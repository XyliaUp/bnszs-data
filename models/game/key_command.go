package game

import (
	"bnszs-data/models"
)

// KeyCommand 模型
type KeyCommand struct {
	models.Record
	Command                         KeyCommandCommand `bns:"command;key:true;required:true;max:0" json:"command" xml:"command,attr"`
	PcJob                           models.JobSeq `bns:"pc-job;key:true;required:true;max:0" json:"pc-job" xml:"pc-job,attr"`
	Category                        KeyCommandCategory `bns:"category;required:true;max:0" json:"category" xml:"category,attr"`
	JoypadCategory                  KeyCommandJoypadCategory `bns:"joypad-category;max:0;default:none" json:"joypad-category" xml:"joypad-category,attr"`
	Name                            string `bns:"name;max:0" json:"name" xml:"name,attr"`
	DefaultKeycap                   string `bns:"default-keycap;max:100" json:"default-keycap" xml:"default-keycap,attr"`
	ModifierEnabled                 bool `bns:"modifier-enabled;max:0;default:n" json:"modifier-enabled" xml:"modifier-enabled,attr"`
	SortNo                          int8 `bns:"sort-no;min:-128;max:127;default:0" json:"sort-no" xml:"sort-no,attr"`
	Layer                           int8 `bns:"layer;min:-128;max:127;default:0" json:"layer" xml:"layer,attr"`
	OptionSortNo                    int16 `bns:"option-sort-no;min:-32768;max:32767;default:0" json:"option-sort-no" xml:"option-sort-no,attr"`
	UsableJoypadMode                KeyCommandUsableJoypadMode `bns:"usable-joypad-mode;max:0;default:none" json:"usable-joypad-mode" xml:"usable-joypad-mode,attr"`
	JoypadCustomizeEnabled          bool `bns:"joypad-customize-enabled;max:0;default:n" json:"joypad-customize-enabled" xml:"joypad-customize-enabled,attr"`
	JoypadOverlappedBindingEnabled  bool `bns:"joypad-overlapped-binding-enabled;max:0;default:n" json:"joypad-overlapped-binding-enabled" xml:"joypad-overlapped-binding-enabled,attr"`
}

// 指定表名
func (KeyCommand) TableName() string {
	return "KeyCommandData.xml"
}

// 指定版本
func (KeyCommand) TableVersion() string {
	return "1.3"
}


// KeyCommandCommand 枚举类型定义
type KeyCommandCommand string

const (
	KeyCommandCommand_NONE KeyCommandCommand = "none"
	KeyCommandCommand_ACTION1 KeyCommandCommand = "action1"
	KeyCommandCommand_ACTION2 KeyCommandCommand = "action2"
	KeyCommandCommand_ACTION3 KeyCommandCommand = "action3"
	KeyCommandCommand_CLASSIC_ACTION1 KeyCommandCommand = "classic-action1"
	KeyCommandCommand_CLASSIC_ACTION2 KeyCommandCommand = "classic-action2"
	KeyCommandCommand_CLASSIC_ACTION3 KeyCommandCommand = "classic-action3"
	KeyCommandCommand_SKILL_RECOMMEND KeyCommandCommand = "skill-recommend"
	KeyCommandCommand_SKILL_STANCE KeyCommandCommand = "skill-stance"
	KeyCommandCommand_SKILL_SLOT1 KeyCommandCommand = "skill-slot1"
	KeyCommandCommand_SKILL_SLOT2 KeyCommandCommand = "skill-slot2"
	KeyCommandCommand_SKILL_SLOT3 KeyCommandCommand = "skill-slot3"
	KeyCommandCommand_SKILL_SLOT4 KeyCommandCommand = "skill-slot4"
	KeyCommandCommand_SKILL_SLOT5 KeyCommandCommand = "skill-slot5"
	KeyCommandCommand_SKILL_SLOT6 KeyCommandCommand = "skill-slot6"
	KeyCommandCommand_SKILL_SLOT7 KeyCommandCommand = "skill-slot7"
	KeyCommandCommand_SKILL_SLOT8 KeyCommandCommand = "skill-slot8"
	KeyCommandCommand_SKILL_SLOT9 KeyCommandCommand = "skill-slot9"
	KeyCommandCommand_SKILL_SLOT10 KeyCommandCommand = "skill-slot10"
	KeyCommandCommand_SKILL_SLOT11 KeyCommandCommand = "skill-slot11"
	KeyCommandCommand_SKILL_SLOT12 KeyCommandCommand = "skill-slot12"
	KeyCommandCommand_SKILL_Q KeyCommandCommand = "skill-q"
	KeyCommandCommand_SKILL_E KeyCommandCommand = "skill-e"
	KeyCommandCommand_SKILL_SPECIAL_1 KeyCommandCommand = "skill-special-1"
	KeyCommandCommand_SKILL_SPECIAL_2 KeyCommandCommand = "skill-special-2"
	KeyCommandCommand_ITEM_SLOT1 KeyCommandCommand = "item-slot1"
	KeyCommandCommand_ITEM_SLOT2 KeyCommandCommand = "item-slot2"
	KeyCommandCommand_ITEM_SLOT3 KeyCommandCommand = "item-slot3"
	KeyCommandCommand_ITEM_SLOT4 KeyCommandCommand = "item-slot4"
	KeyCommandCommand_EXTRA_SKILL_SLOT5 KeyCommandCommand = "extra-skill-slot5"
	KeyCommandCommand_SKILL_DUEL_TAG KeyCommandCommand = "skill-duel-tag"
	KeyCommandCommand_SKILL_DUEL_NPC_CHALLENGE KeyCommandCommand = "skill-duel-npc-challenge"
	KeyCommandCommand_TOGGLE_HELP KeyCommandCommand = "toggle-help"
	KeyCommandCommand_TOGGLE_DUNGEON_GUIDE KeyCommandCommand = "toggle-dungeon-guide"
	KeyCommandCommand_TOGGLE_INVENTORY KeyCommandCommand = "toggle-inventory"
	KeyCommandCommand_TOGGLE_GEM KeyCommandCommand = "toggle-gem"
	KeyCommandCommand_TOGGLE_EQUIPPED KeyCommandCommand = "toggle-equipped"
	KeyCommandCommand_TOGGLE_SKILL_BOOK KeyCommandCommand = "toggle-skill-book"
	KeyCommandCommand_TOGGLE_QUEST_JOURNAL KeyCommandCommand = "toggle-quest-journal"
	KeyCommandCommand_TOGGLE_MINIMAP_SCALE KeyCommandCommand = "toggle-minimap-scale"
	KeyCommandCommand_TOGGLE_MINIMAP_VISIBLE KeyCommandCommand = "toggle-minimap-visible"
	KeyCommandCommand_TOGGLE_QUEST_QUICK_SLOT KeyCommandCommand = "toggle-quest-quick-slot"
	KeyCommandCommand_TOGGLE_COLLECT_MANUFACTURE KeyCommandCommand = "toggle-collect-manufacture"
	KeyCommandCommand_TOGGLE_PETITION KeyCommandCommand = "toggle-petition"
	KeyCommandCommand_TOGGLE_OPTION KeyCommandCommand = "toggle-option"
	KeyCommandCommand_TOGGLE_MINIMAP_ALPHA KeyCommandCommand = "toggle-minimap-alpha"
	KeyCommandCommand_TOGGLE_PARTY_PANEL KeyCommandCommand = "toggle-party-panel"
	KeyCommandCommand_TOGGLE_PARTY_MARK KeyCommandCommand = "toggle-party-mark"
	KeyCommandCommand_TOGGLE_PARTY_SEARCH KeyCommandCommand = "toggle-party-search"
	KeyCommandCommand_TOGGLE_HUD_CUSTOMIZE KeyCommandCommand = "toggle-hud-customize"
	KeyCommandCommand_PARTY_MATCH KeyCommandCommand = "party-match"
	KeyCommandCommand_MANUAL_TARGETING KeyCommandCommand = "manual-targeting"
	KeyCommandCommand_STRAFE_LEFT KeyCommandCommand = "strafe-left"
	KeyCommandCommand_STRAFE_RIGHT KeyCommandCommand = "strafe-right"
	KeyCommandCommand_DASH_FORWARD KeyCommandCommand = "dash-forward"
	KeyCommandCommand_MOVE_FORWARD KeyCommandCommand = "move-forward"
	KeyCommandCommand_MOVE_BACKWARD KeyCommandCommand = "move-backward"
	KeyCommandCommand_TURN_LEFT KeyCommandCommand = "turn-left"
	KeyCommandCommand_TURN_RIGHT KeyCommandCommand = "turn-right"
	KeyCommandCommand_JUMP_UP KeyCommandCommand = "jump-up"
	KeyCommandCommand_TOGGLE_WALK_RUN KeyCommandCommand = "toggle-walk-run"
	KeyCommandCommand_SOCIAL_ACTION1 KeyCommandCommand = "social-action1"
	KeyCommandCommand_SOCIAL_ACTION2 KeyCommandCommand = "social-action2"
	KeyCommandCommand_SOCIAL_ACTION3 KeyCommandCommand = "social-action3"
	KeyCommandCommand_SOCIAL_ACTION4 KeyCommandCommand = "social-action4"
	KeyCommandCommand_SOCIAL_ACTION5 KeyCommandCommand = "social-action5"
	KeyCommandCommand_SOCIAL_ACTION6 KeyCommandCommand = "social-action6"
	KeyCommandCommand_SOCIAL_ACTION7 KeyCommandCommand = "social-action7"
	KeyCommandCommand_SOCIAL_ACTION8 KeyCommandCommand = "social-action8"
	KeyCommandCommand_SOCIAL_ACTION9 KeyCommandCommand = "social-action9"
	KeyCommandCommand_SOCIAL_ACTION10 KeyCommandCommand = "social-action10"
	KeyCommandCommand_TOGGLE_AUTO_MOVE_FORWARD KeyCommandCommand = "toggle-auto-move-forward"
	KeyCommandCommand_ENTER_SLASH_CHATTING KeyCommandCommand = "enter-slash-chatting"
	KeyCommandCommand_ENTER_NORMAL_CHATTING KeyCommandCommand = "enter-normal-chatting"
	KeyCommandCommand_ENTER_PARTY_CHATTING KeyCommandCommand = "enter-party-chatting"
	KeyCommandCommand_ENTER_LOCAL_CHATTING KeyCommandCommand = "enter-local-chatting"
	KeyCommandCommand_ENTER_PRIVATE_CHATTING KeyCommandCommand = "enter-private-chatting"
	KeyCommandCommand_TOGGLE_HUD KeyCommandCommand = "toggle-hud"
	KeyCommandCommand_TOGGLE_LIGHT_HUD_MODE KeyCommandCommand = "toggle-light-hud-mode"
	KeyCommandCommand_CAMERA_UP KeyCommandCommand = "camera-up"
	KeyCommandCommand_CAMERA_DOWN KeyCommandCommand = "camera-down"
	KeyCommandCommand_CAMERA_ZOOMIN KeyCommandCommand = "camera-zoomin"
	KeyCommandCommand_CAMERA_ZOOMOUT KeyCommandCommand = "camera-zoomout"
	KeyCommandCommand_TOGGLE_VOICE_CHAT_OPTION KeyCommandCommand = "toggle-voice-chat-option"
	KeyCommandCommand_MARK1 KeyCommandCommand = "mark1"
	KeyCommandCommand_MARK2 KeyCommandCommand = "mark2"
	KeyCommandCommand_MARK3 KeyCommandCommand = "mark3"
	KeyCommandCommand_MARK4 KeyCommandCommand = "mark4"
	KeyCommandCommand_MARK5 KeyCommandCommand = "mark5"
	KeyCommandCommand_MARK6 KeyCommandCommand = "mark6"
	KeyCommandCommand_MARK7 KeyCommandCommand = "mark7"
	KeyCommandCommand_MARK8 KeyCommandCommand = "mark8"
	KeyCommandCommand_MARK_TIMER KeyCommandCommand = "mark-timer"
	KeyCommandCommand_MARK_TIMER_IMMUNE_BREAK_DOWN KeyCommandCommand = "mark-timer-immune-break-down"
	KeyCommandCommand_MARK_TIMER_IMMUNE_BREAK_KNEEL KeyCommandCommand = "mark-timer-immune-break-kneel"
	KeyCommandCommand_MARK_TIMER_IMMUNE_BREAK_STUN KeyCommandCommand = "mark-timer-immune-break-stun"
	KeyCommandCommand_MARK_TIMER_IMMUNE_BREAK_KNOCKBACK KeyCommandCommand = "mark-timer-immune-break-knockback"
	KeyCommandCommand_UNMARK KeyCommandCommand = "unmark"
	KeyCommandCommand_HEADLINE_START_TIMER KeyCommandCommand = "headline-start-timer"
	KeyCommandCommand_MINIMAP_DEPTH_PLUS KeyCommandCommand = "minimap-depth-plus"
	KeyCommandCommand_MINIMAP_DEPTH_MINUS KeyCommandCommand = "minimap-depth-minus"
	KeyCommandCommand_ROTATE_CAMERA KeyCommandCommand = "rotate-camera"
	KeyCommandCommand_ROTATE_PLAYER KeyCommandCommand = "rotate-player"
	KeyCommandCommand_RESET_CAMERA KeyCommandCommand = "reset-camera"
	KeyCommandCommand_TOGGLE_BNS KeyCommandCommand = "toggle-bns"
	KeyCommandCommand_NOTIFICATION_ACCEPT KeyCommandCommand = "notification-accept"
	KeyCommandCommand_NOTIFICATION_DECLINE KeyCommandCommand = "notification-decline"
	KeyCommandCommand_TOGGLE_JOYPAD_UI_MODE KeyCommandCommand = "toggle-joypad-ui-mode"
	KeyCommandCommand_CLOSE_FLOATING_PANELS KeyCommandCommand = "close-floating-panels"
	KeyCommandCommand_JOYPAD_ESC KeyCommandCommand = "joypad-esc"
	KeyCommandCommand_JOYPAD_SET_MOUSE_POSITION KeyCommandCommand = "joypad-set-mouse-position"
	KeyCommandCommand_JOYPAD_TOGGLE_ROTATE_TYPE KeyCommandCommand = "joypad-toggle-rotate-type"
	KeyCommandCommand_TURN_ON_SOCIAL_MODE KeyCommandCommand = "turn-on-social-mode"
	KeyCommandCommand_ENTER_PARTY_SEARCH_CHANNEL_IN_PARTY_MATCH KeyCommandCommand = "enter-party-search-channel-in-party-match"
	KeyCommandCommand_TOGGLE_SNS KeyCommandCommand = "toggle-sns"
	KeyCommandCommand_TOGGLE_POWERBOOK KeyCommandCommand = "toggle-powerbook"
	KeyCommandCommand_TOGGLE_SKILL_POWERBOOK KeyCommandCommand = "toggle-skill-powerbook"
	KeyCommandCommand_TOGGLE_NSHOP KeyCommandCommand = "toggle-nshop"
	KeyCommandCommand_TOGGLE_CHARACTER_INFO KeyCommandCommand = "toggle-character-info"
	KeyCommandCommand_TOGGLE_MARKET KeyCommandCommand = "toggle-market"
	KeyCommandCommand_TOGGLE_MONEY_MARKET KeyCommandCommand = "toggle-money-market"
	KeyCommandCommand_TOGGLE_POSTBOX KeyCommandCommand = "toggle-postbox"
	KeyCommandCommand_TOGGLE_TENCENT_IN_GAME_SHOP KeyCommandCommand = "toggle-tencent-in-game-shop"
	KeyCommandCommand_TOGGLE_TENCENT_CROSS KeyCommandCommand = "toggle-tencent-cross"
	KeyCommandCommand_TOGGLE_SECOND_PASSWORD KeyCommandCommand = "toggle-second-password"
	KeyCommandCommand_TOGGLE_ACHIEVEMENT KeyCommandCommand = "toggle-achievement"
	KeyCommandCommand_TOGGLE_PC_FILTER_HIDDEN KeyCommandCommand = "toggle-pc-filter-hidden"
	KeyCommandCommand_TOGGLE_GUILD2 KeyCommandCommand = "toggle-guild2"
	KeyCommandCommand_TOGGLE_ECONOMY_COMMUNICATION KeyCommandCommand = "toggle-economy-communication"
	KeyCommandCommand_CANCEL_ORDER KeyCommandCommand = "cancel-order"
	KeyCommandCommand_INVITE_PARTY KeyCommandCommand = "invite-party"
	KeyCommandCommand_DUEL_START KeyCommandCommand = "duel-start"
	KeyCommandCommand_TOGGLE_FRIEND KeyCommandCommand = "toggle-friend"
	KeyCommandCommand_TOGGLE_WARDROBE KeyCommandCommand = "toggle-wardrobe"
	KeyCommandCommand_TOGGLE_DRAGON_JADE_SHOP KeyCommandCommand = "toggle-dragon-jade-shop"
	KeyCommandCommand_TOGGLE_RANKING KeyCommandCommand = "toggle-ranking"
	KeyCommandCommand_TOGGLE_INGAME_NOTICE KeyCommandCommand = "toggle-ingame-notice"
	KeyCommandCommand_CHANGE_ITEM_BAR_PAGE KeyCommandCommand = "change-item-bar-page"
	KeyCommandCommand_DUEL_TAG_ORDER_FIRST KeyCommandCommand = "duel-tag-order-first"
	KeyCommandCommand_DUEL_TAG_ORDER_RANDOM KeyCommandCommand = "duel-tag-order-random"
	KeyCommandCommand_LEAVE_ARENA_SQUARE KeyCommandCommand = "leave-arena-square"
	KeyCommandCommand_QUICK_TURN KeyCommandCommand = "quick-turn"
	KeyCommandCommand_JOYPAD_SPECIAL_FUNCTION1 KeyCommandCommand = "joypad-special-function1"
	KeyCommandCommand_JOYPAD_SPECIAL_FUNCTION2 KeyCommandCommand = "joypad-special-function2"
	KeyCommandCommand_ACCELERATE_MOUSE_CURSOR_SPEED KeyCommandCommand = "accelerate-mouse-cursor-speed"
	KeyCommandCommand_JOYPAD_MOUSE_LEFT_BUTTON KeyCommandCommand = "joypad-mouse-left-button"
	KeyCommandCommand_JOYPAD_MOUSE_RIGHT_BUTTON KeyCommandCommand = "joypad-mouse-right-button"
	KeyCommandCommand_CHANGE_PET_FILTER_HIDDEN KeyCommandCommand = "change-pet-filter-hidden"
	KeyCommandCommand_TOGGLE_DAMAGE_METER KeyCommandCommand = "toggle-damage-meter"
	KeyCommandCommand_DUEL_CAMERA_FITPAWN_NEW KeyCommandCommand = "duel-camera-fitpawn-new"
	KeyCommandCommand_DUEL_CAMERA_FREE_NEW KeyCommandCommand = "duel-camera-free-new"
	KeyCommandCommand_DUEL_CAMERA_QUATER_NEW KeyCommandCommand = "duel-camera-quater-new"
	KeyCommandCommand_DUEL_CAMERA_ALPHA_NEW KeyCommandCommand = "duel-camera-alpha-new"
	KeyCommandCommand_DUEL_CAMERA_BETA_NEW KeyCommandCommand = "duel-camera-beta-new"
	KeyCommandCommand_DUEL_CAMERA_FREE_UP_NEW KeyCommandCommand = "duel-camera-free-up-new"
	KeyCommandCommand_DUEL_CAMERA_FREE_DOWN_NEW KeyCommandCommand = "duel-camera-free-down-new"
	KeyCommandCommand_TOGGLE_GOODS_STORE KeyCommandCommand = "toggle-goods-store"
	KeyCommandCommand_ENTER_SKILL_TRAINING_ROOM KeyCommandCommand = "enter-skill-training-room"
	KeyCommandCommand_TOGGLE_ARENA_ENTRANCE KeyCommandCommand = "toggle-arena-entrance"
	KeyCommandCommand_TOGGLE_APPEARANCE_PICTORIAL KeyCommandCommand = "toggle-appearance-pictorial"
	KeyCommandCommand_TOGGLE_HYBRID_MODE KeyCommandCommand = "toggle-hybrid-mode"
	KeyCommandCommand_TOGGLE_PERSONAL_CUSTOMIZE KeyCommandCommand = "toggle-personal-customize"
	KeyCommandCommand_TOGGLE_CONTEXT_SIMPLE_MODE KeyCommandCommand = "toggle-context-simple-mode"
	KeyCommandCommand_TOGGLE_MENTORING KeyCommandCommand = "toggle-mentoring"
	KeyCommandCommand_TOGGLE_PVP_ENABLE KeyCommandCommand = "toggle-pvp-enable"
	KeyCommandCommand_NOVA_EQUIP_SKILL_QUICK_SLOT KeyCommandCommand = "nova-equip-skill-quick-slot"
	KeyCommandCommand_TOGGLE_ACCOUNT_CONTENTS KeyCommandCommand = "toggle-account-contents"
	KeyCommandCommand_TOGGLE_CONTENTS_JOURNAL_2 KeyCommandCommand = "toggle-contents-journal-2"
	KeyCommandCommand_TOGGLE_FISH_COLLECTING KeyCommandCommand = "toggle-fish-collecting"
	KeyCommandCommand_TOGGLE_SLATE KeyCommandCommand = "toggle-slate"
	KeyCommandCommand_TOGGLE_AUTO_MODE KeyCommandCommand = "toggle-auto-mode"
	KeyCommandCommand_TOGGLE_AUTO_MODE_OPTION KeyCommandCommand = "toggle-auto-mode-option"
	KeyCommandCommand_TOGGLE_AUTO_MODE_ENABLE_ITEM_SUPPORT KeyCommandCommand = "toggle-auto-mode-enable-item-support"
	KeyCommandCommand_TOGGLE_PVP_DATA KeyCommandCommand = "toggle-pvp-data"
	KeyCommandCommand_TOGGLE_RIDE_VEHICLE KeyCommandCommand = "toggle-ride-vehicle"
	KeyCommandCommand_TOGGLE_MUSEUM KeyCommandCommand = "toggle-museum"
	KeyCommandCommand_EQUIP_SPARE_ITEM KeyCommandCommand = "equip-spare-item"
	KeyCommandCommand_TOGGLE_CHAT_MINIMIZE KeyCommandCommand = "toggle-chat-minimize"
	KeyCommandCommand_TOGGLE_RANKING2 KeyCommandCommand = "toggle-ranking2"
	KeyCommandCommand_TOGGLE_GLYPH_INVENTORY KeyCommandCommand = "toggle-glyph-inventory"
	KeyCommandCommand_TOGGLE_CONSTELLATION KeyCommandCommand = "toggle-constellation"
	KeyCommandCommand_TOGGLE_SEALED_SCROLL KeyCommandCommand = "toggle-sealed-scroll"
	KeyCommandCommand_TOGGLE_INTER_BATTLE_FIELD KeyCommandCommand = "toggle-inter-battle-field"
	KeyCommandCommand_TOGGLE_WANTED_MISSION KeyCommandCommand = "toggle-wanted-mission"
	KeyCommandCommand_TOGGLE_EXPEDITION KeyCommandCommand = "toggle-expedition"
	KeyCommandCommand_TOGGLE_GAME_INFORMATION KeyCommandCommand = "toggle-game-information"
	KeyCommandCommand_TOGGLE_MARK_MODE KeyCommandCommand = "toggle-mark-mode"
	KeyCommandCommand_TOGGLE_RELIC_INVENTORY KeyCommandCommand = "toggle-relic-inventory"
	KeyCommandCommand_ZONE_EXIT KeyCommandCommand = "zone-exit"
	KeyCommandCommand_TOGGLE_NEOPASS KeyCommandCommand = "toggle-neopass"
	KeyCommandCommand_TOGGLE_NOTIFICATION_CENTER KeyCommandCommand = "toggle-notification-center"
	KeyCommandCommand_TOGGLE_JOYPAD_LOCK_ON KeyCommandCommand = "toggle-joypad-lock-on"
	KeyCommandCommand_JOYPAD_DASH_BACKWARD KeyCommandCommand = "joypad-dash-backward"
	KeyCommandCommand_CLASSIC_CONTROL_MODE_LOCK_ON KeyCommandCommand = "classic-control-mode-lock-on"
	KeyCommandCommand_TOGGLE_VOICE_CHAT_MUTE KeyCommandCommand = "toggle-voice-chat-mute"
)

func (t *KeyCommandCommand) UnmarshalText(text []byte) error {
	*t = KeyCommandCommand(string(text))
	return nil
}


// KeyCommandCategory 枚举类型定义
type KeyCommandCategory string

const (
	KeyCommandCategory_NONE KeyCommandCategory = "none"
	KeyCommandCategory_MOVEMENT KeyCommandCategory = "movement"
	KeyCommandCategory_PANEL KeyCommandCategory = "panel"
	KeyCommandCategory_FUNCTION KeyCommandCategory = "function"
	KeyCommandCategory_SKILL KeyCommandCategory = "skill"
	KeyCommandCategory_SOCIAL KeyCommandCategory = "social"
	KeyCommandCategory_MARK KeyCommandCategory = "mark"
	KeyCommandCategory_BNS_MODE KeyCommandCategory = "bns-mode"
	KeyCommandCategory_JOYPAD KeyCommandCategory = "joypad"
	KeyCommandCategory_SPECTATE KeyCommandCategory = "spectate"
)

func (t *KeyCommandCategory) UnmarshalText(text []byte) error {
	*t = KeyCommandCategory(string(text))
	return nil
}


// KeyCommandJoypadCategory 枚举类型定义
type KeyCommandJoypadCategory string

const (
	KeyCommandJoypadCategory_NONE KeyCommandJoypadCategory = "none"
	KeyCommandJoypadCategory_JOYPAD_MOVEMENT KeyCommandJoypadCategory = "joypad-movement"
	KeyCommandJoypadCategory_JOYPAD_SKILL KeyCommandJoypadCategory = "joypad-skill"
	KeyCommandJoypadCategory_JOYPAD_PANEL_AND_FUNCTION KeyCommandJoypadCategory = "joypad-panel-and-function"
	KeyCommandJoypadCategory_JOYPAD_SOCIAL KeyCommandJoypadCategory = "joypad-social"
	KeyCommandJoypadCategory_JOYPAD_MARK KeyCommandJoypadCategory = "joypad-mark"
	KeyCommandJoypadCategory_JOYPAD_SPECIAL_FUNCTION KeyCommandJoypadCategory = "joypad-special-function"
	KeyCommandJoypadCategory_JOYPAD_SPECTATE KeyCommandJoypadCategory = "joypad-spectate"
)

func (t *KeyCommandJoypadCategory) UnmarshalText(text []byte) error {
	*t = KeyCommandJoypadCategory(string(text))
	return nil
}


// KeyCommandUsableJoypadMode 枚举类型定义
type KeyCommandUsableJoypadMode string

const (
	KeyCommandUsableJoypadMode_NONE KeyCommandUsableJoypadMode = "none"
	KeyCommandUsableJoypadMode_ANY KeyCommandUsableJoypadMode = "any"
	KeyCommandUsableJoypadMode_UI KeyCommandUsableJoypadMode = "ui"
	KeyCommandUsableJoypadMode_ACTION KeyCommandUsableJoypadMode = "action"
)

func (t *KeyCommandUsableJoypadMode) UnmarshalText(text []byte) error {
	*t = KeyCommandUsableJoypadMode(string(text))
	return nil
}

