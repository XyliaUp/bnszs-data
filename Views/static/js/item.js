const ABILITY_NAMES = {
    'attack-power-equip': '攻击力',
    'defend-power-creature-value': '防御力',
    'attack-hit-base-percent': '命中率',
    'attack-hit-value': '命中',
    'attack-critical-base-percent': '暴击率',
    'attack-critical-value': '暴击',
    'defend-critical-base-percent': '暴击防御率',
    'defend-critical-value': '暴击防御',
    'defend-dodge-base-percent': '闪避率',
    'defend-dodge-value': '闪避',
    'defend-parry-base-percent': '格挡率',
    'defend-parry-value': '格挡',
    'attack-stiff-duration-base-percent': '攻击硬直率',
    'attack-stiff-duration-value': '攻击硬直',
    'defend-stiff-duration-base-percent': '防御硬直率',
    'defend-stiff-duration-value': '防御硬直',
    'cast-duration-base-percent': '施法时间率',
    'cast-duration-value': '施法时间',
    'defend-physical-damage-reduce-percent': '物理伤害减免',
    'defend-force-damage-reduce-percent': '内功伤害减免',
    'attack-damage-modify-percent': '攻击伤害修正率',
    'attack-damage-modify-diff': '攻击伤害修正',
    'defend-damage-modify-percent': '防御伤害修正率',
    'defend-damage-modify-diff': '防御伤害修正',
    'max-hp': '最大生命',
    'hp-regen': '生命恢复',
    'hp-regen-combat': '战斗生命恢复',
    'attack-pierce-value': '穿刺',
    'attack-concentrate-value': '集中',
    'defend-perfect-parry-reduce-percent': '完美格挡减伤',
    'defend-counter-reduce-percent': '反击减伤',
    'attack-critical-damage-percent': '暴击伤害率',
    'boss-attack-power-equip': '首领攻击力',
    'boss-defend-power-equip': '首领防御力',
    'pc-attack-power-equip': 'PvP攻击力',
    'pc-defend-power-equip': 'PvP防御力',
    'attack-critical-damage-value': '暴击伤害',
    'max-guard-gauge': '最大格挡值',
    'attack-attribute-value': '属性攻击',
    'attack-attribute-base-percent': '属性攻击率',
    'defend-difficulty-type-damage-reduce-percent': '难度伤害减免',
    'attack-attribute-value-equip': '属性攻击(装备)',
    'abnormal-attack-power-value-equip': '异常攻击力(装备)',
    'abnormal-defend-power-value': '异常防御力',
    'heal-power-value': '治疗力',
    'attack-critical-damage-value-equip': '暴击伤害(装备)',
    'attack-pierce-base-percent': '穿刺率',
    'abnormal-attack-base-percent': '异常攻击率',
    'abnormal-attack-power-value': '异常攻击力',
    'abnormal-defend-base-percent': '异常防御率',
    'heal-power-base-percent': '治疗率',
    'race-type-1-attack-damage-modify-percent_name': '种族1攻击伤害修正',
    'race-type-2-attack-damage-modify-percent_name': '种族2攻击伤害修正',
    'race-type-3-attack-damage-modify-percent_name': '种族3攻击伤害修正',
    'race-type-4-attack-damage-modify-percent_name': '种族4攻击伤害修正',
    'race-type-5-attack-damage-modify-percent_name': '种族5攻击伤害修正',
    'race-type-6-attack-damage-modify-percent_name': '种族6攻击伤害修正',
    'race-type-7-attack-damage-modify-percent_name': '种族7攻击伤害修正',
    'race-type-1-defend-damage-modify-percent_name': '种族1防御伤害修正',
    'race-type-2-defend-damage-modify-percent_name': '种族2防御伤害修正',
    'race-type-3-defend-damage-modify-percent_name': '种族3防御伤害修正',
    'race-type-4-defend-damage-modify-percent_name': '种族4防御伤害修正',
    'race-type-5-defend-damage-modify-percent_name': '种族5防御伤害修正',
    'race-type-6-defend-damage-modify-percent_name': '种族6防御伤害修正',
    'race-type-7-defend-damage-modify-percent_name': '种族7防御伤害修正',
    'attribute-type-1-attack-damage-modify-percent_name': '属性1攻击伤害修正',
    'attribute-type-2-attack-damage-modify-percent_name': '属性2攻击伤害修正',
    'attribute-type-3-attack-damage-modify-percent_name': '属性3攻击伤害修正',
    'attribute-type-4-attack-damage-modify-percent_name': '属性4攻击伤害修正',
    'attribute-type-5-attack-damage-modify-percent_name': '属性5攻击伤害修正',
    'attribute-type-6-attack-damage-modify-percent_name': '属性6攻击伤害修正',
    'attribute-type-7-attack-damage-modify-percent_name': '属性7攻击伤害修正',
    'attribute-type-8-attack-damage-modify-percent_name': '属性8攻击伤害修正',
    'attribute-type-9-attack-damage-modify-percent_name': '属性9攻击伤害修正',
    'attribute-type-10-attack-damage-modify-percent_name': '属性10攻击伤害修正',
    'attribute-type-11-attack-damage-modify-percent_name': '属性11攻击伤害修正',
    'attribute-type-12-attack-damage-modify-percent_name': '属性12攻击伤害修正',
    'attribute-type-1-defend-damage-modify-percent_name': '属性1防御伤害修正',
    'attribute-type-2-defend-damage-modify-percent_name': '属性2防御伤害修正',
    'attribute-type-3-defend-damage-modify-percent_name': '属性3防御伤害修正',
    'attribute-type-4-defend-damage-modify-percent_name': '属性4防御伤害修正',
    'attribute-type-5-defend-damage-modify-percent_name': '属性5防御伤害修正',
    'attribute-type-6-defend-damage-modify-percent_name': '属性6防御伤害修正',
    'attribute-type-7-defend-damage-modify-percent_name': '属性7防御伤害修正',
    'attribute-type-8-defend-damage-modify-percent_name': '属性8防御伤害修正',
    'attribute-type-9-defend-damage-modify-percent_name': '属性9防御伤害修正',
    'attribute-type-10-defend-damage-modify-percent_name': '属性10防御伤害修正',
    'attribute-type-11-defend-damage-modify-percent_name': '属性11防御伤害修正',
    'attribute-type-12-defend-damage-modify-percent_name': '属性12防御伤害修正',
    'defend-critical-damage-value': '防御暴击伤害',
    'defend-critical-damage-value-equip': '防御暴击伤害(装备)',
    'attack-parry-pierce-percent': '格挡穿透率',
    'defend-critical-damage-percent': '防御暴击伤害率',
    'job-ability-1': '职业能力1',
    'job-ability-2': '职业能力2',
    'heal-power-diff': '治疗力差值',
    'aoe-defend-base-percent': '范围防御率',
    'aoe-defend-power-value': '范围防御力',
    'hate-power-equip-value': '仇恨力',
    'attack-abnormal-hit-equip-value': '异常命中(装备)',
    'defend-abnormal-resistance-equip-value': '异常抵抗(装备)',
    'attack-abnormal-hit-value': '异常命中',
    'defend-abnormal-resistance-value': '异常抵抗',
};

function getAbilityName(key) {
    return ABILITY_NAMES[key] || key;
}

function formatAbility(ability) {
    const name = getAbilityName(ability.name);
    let text;
    if (ability.percentRate > 0) {
        const raw = ability.value * ability.percentRate / 1000;
        const pct = raw % 1 === 0 ? raw : raw.toFixed(1);
        text = name + ' +' + pct + '%';
    } else {
        text = name + ' +' + ability.value;
    }
    if (ability.activatePointRange) {
        text += '(≥' + ability.activatePointRange + 'pt)';
    }
    return text;
}

function formatEffect(effect) {
    const desc = effect.desc || effect.name;
    let text = desc;
    if (effect.activatePointRange) {
        text += '(≥' + effect.activatePointRange + 'pt)';
    }
    return text;
}

function getIcon(id) {
    return 'https://game.gtimg.cn/images/bns/iconneo/' + id + '.png';
}

const ITEM_TOOLTIP_CATEGORIES = [
    { key: 'weapon', name: '武器' },
    { key: 'ring', name: '戒指' },
    { key: 'earring', name: '耳环' },
    { key: 'necklace', name: '项链' },
    { key: 'belt', name: '腰带' },
    { key: 'bracelet', name: '手镯' },
    { key: 'gloves', name: '手套' },
    { key: 'rune-1', name: '神功牌' },
    { key: 'rune-2', name: '秘功牌' }
];

// 初始化物品提示应用
(function initTooltipApp() {
    const container = document.createElement('div');
    container.id = 'tooltip-app-root';
    document.body.appendChild(container);

    const app = Vue.createApp({
        setup() {
            const visible = Vue.ref(false);
            const isHover = Vue.ref(false);
            const loading = Vue.ref(false);
            const error = Vue.ref(null);
            const item = Vue.ref(null);
            const position = Vue.ref({ left: 0, top: 0 });

            let hoverTimer = null;
            let showTimer = null;
            let anchorEl = null;

            function getCategoryName(equipType) {
                if (!equipType) return '未知';
                const cat = ITEM_TOOLTIP_CATEGORIES.find(c => c.key === equipType);
                return cat ? cat.name : equipType;
            }

            function getJobNames(jobs) {
                if (!jobs || jobs.length === 0) return '全职业';
                return jobs.join(', ');
            }

            function getSexName(sex) {
                switch (sex) {
                    case 'Male': return '男性';
                    case 'Female': return '女性';
                    default: return '不限';
                }
            }

            function updatePosition() {
                if (!anchorEl || !isHover.value) return;
                const el = document.getElementById('vue-tooltip-el');
                if (!el) return;
                const rect = anchorEl.getBoundingClientRect();
                const ttRect = el.getBoundingClientRect();
                const gap = 8;
                const vw = window.innerWidth;
                const vh = window.innerHeight;

                let left = rect.right + gap;
                let top = rect.top;

                if (left + ttRect.width > vw - 12) {
                    left = rect.left - ttRect.width - gap;
                }
                if (left < 12) left = 12;

                if (top + ttRect.height > vh - 12) {
                    top = vh - ttRect.height - 12;
                }
                if (top < 12) top = 12;

                position.value = { left, top };
            }

            function show(id, level, anchor) {
                hide();
                anchorEl = anchor || null;
                isHover.value = !!anchorEl;
                visible.value = true;
                loading.value = true;
                error.value = null;
                item.value = null;

                if (isHover.value) {
                    position.value = { left: -9999, top: -9999 };
                }

                let url = `/api/item/item?id=${id}`;
                if (level > 1) url += `&level=${level}`;

                fetch(url)
                    .then(res => res.json())
                    .then(data => {
                        if (!visible.value) return;
                        loading.value = false;
                        if (data.success) {
                            item.value = data.data;
                            if (isHover.value) {
                                Vue.nextTick(updatePosition);
                            }
                        } else {
                            error.value = data.error || '未知错误';
                        }
                    })
                    .catch(err => {
                        if (!visible.value) return;
                        loading.value = false;
                        error.value = err.message || '网络错误';
                    });
            }

            function hide() {
                visible.value = false;
                isHover.value = false;
                loading.value = false;
                error.value = null;
                item.value = null;
                anchorEl = null;
                clearTimeout(hoverTimer);
                clearTimeout(showTimer);
            }

            function onOverlayClick() {
                hide();
            }

            function onTooltipEnter() {
                clearTimeout(hoverTimer);
            }

            function onTooltipLeave() {
                hoverTimer = setTimeout(hide, 200);
            }

            window.showItemTooltip = function (id, level, anchor) {
                clearTimeout(hoverTimer);
                clearTimeout(showTimer);

                if (anchor) {
                    showTimer = setTimeout(() => {
                        showTimer = null;
                        show(id, level || 1, anchor);
                    }, 300);
                } else {
                    show(id, level || 1, null);
                }
            };

            window.hideItemTooltip = function () {
                clearTimeout(hoverTimer);
                clearTimeout(showTimer);
                hide();
            };

            document.addEventListener('keydown', (e) => {
                if (e.key === 'Escape' && visible.value) hide();
            });

            return {
                visible, isHover, loading, error, item, position,
                getCategoryName, getJobNames, getSexName,
                onOverlayClick, onTooltipEnter, onTooltipLeave,
            };
        },
        template: `
<teleport to="body">
    <div v-if="visible && !isHover" class="bns-tooltip-overlay" v-on:click="onOverlayClick">
        <div id="vue-tooltip-el" class="bns-tooltip" :class="'tooltip-grade-' + (item?.itemGrade || 0)">
            <button class="tooltip-close" v-on:click="onOverlayClick">✕</button>
            <div v-if="loading" class="tooltip-loading"><div class="spinner"></div><span>加载详情...</span></div>
            <div v-else-if="error" class="tooltip-error"><p>加载失败</p><p class="tooltip-error-msg">{{ error }}</p></div>
            <template v-else-if="item">
                <div class="tooltip-header">
                    <div class="tooltip-icon" :class="'grade-' + item.itemGrade">
                        <img :src="'https://game.gtimg.cn/images/bns/iconneo/' + item.id + '.png'" alt="" v-on:error="$event.target.style.display='none'" />
                    </div>
                    <div class="tooltip-title-area">
                        <div class="tooltip-name" :class="'grade-' + item.itemGrade">{{ item.name2 || '未知' }}</div>
                        <div class="tooltip-subtitle">{{ getCategoryName(item.equipType) }}</div>
                    </div>
                </div>
                <div class="tooltip-divider"></div>
                <div v-if="item.description2" class="tooltip-section">
                    <div class="tooltip-desc" v-html="item.description2"></div>
                </div>
                <div class="tooltip-section"><div class="tooltip-props-grid">
                    <div v-if="item.equipJobs && item.equipJobs.length > 0" class="tooltip-prop">
                        <span class="tooltip-prop-label">装备职业</span>
                        <span class="tooltip-prop-value">{{ getJobNames(item.equipJobs) }}</span>
                    </div>
                    <div v-if="item.equipSex && item.equipSex !== 'All'" class="tooltip-prop">
                        <span class="tooltip-prop-label">性别限制</span>
                        <span class="tooltip-prop-value">{{ getSexName(item.equipSex) }}</span>
                    </div>
                    <div v-if="item.improveLevel > 0" class="tooltip-prop">
                        <span class="tooltip-prop-label">强化等级</span>
                        <span class="tooltip-prop-value grade-6">+{{ item.improveLevel }}</span>
                    </div>
                </div></div>
                <div v-if="item.acquireRoute" class="tooltip-section">
                    <div class="tooltip-section-title"><span class="tooltip-section-icon">📍</span> 获取途径</div>
                    <div class="tooltip-acquire" v-html="item.acquireRoute"></div>
                </div>
                <div class="tooltip-divider"></div>
                <div class="tooltip-section"><div class="tooltip-tags">
                    <span v-if="item.cannotTrade" class="tooltip-tag tag-red">无法交易</span>
                    <span v-if="item.cannotSell" class="tooltip-tag tag-red">无法出售</span>
                    <span v-if="item.auctionable" class="tooltip-tag tag-green">可拍卖</span>
                    <span v-if="item.accountUsed" class="tooltip-tag tag-yellow">账号绑定</span>
                    <span v-if="!item.cannotTrade && !item.cannotSell" class="tooltip-tag tag-green">可交易</span>
                </div></div>
            </template>
        </div>
    </div>
    <div v-if="visible && isHover"
         id="vue-tooltip-el"
         class="bns-tooltip tooltip-hover"
         :class="'tooltip-grade-' + (item?.itemGrade || 0)"
         :style="{ position: 'fixed', left: position.left + 'px', top: position.top + 'px', zIndex: 1100 }"
         v-on:mouseenter="onTooltipEnter"
         v-on:mouseleave="onTooltipLeave">
        <div v-if="loading" class="tooltip-loading"><div class="spinner"></div><span>加载详情...</span></div>
        <div v-else-if="error" class="tooltip-error"><p>加载失败</p><p class="tooltip-error-msg">{{ error }}</p></div>
        <template v-else-if="item">
            <div class="tooltip-header">
                <div class="tooltip-icon" :class="'grade-' + item.itemGrade">
                    <img :src="'https://game.gtimg.cn/images/bns/iconneo/' + item.id + '.png'" alt="" v-on:error="$event.target.style.display='none'" />
                </div>
                <div class="tooltip-title-area">
                    <div class="tooltip-name" :class="'grade-' + item.itemGrade">{{ item.name2 || '未知' }}</div>
                    <div class="tooltip-subtitle">{{ getCategoryName(item.equipType) }}</div>
                </div>
            </div>
            <div class="tooltip-divider"></div>
            <div v-if="item.description2" class="tooltip-section">
                <div class="tooltip-desc" v-html="item.description2"></div>
            </div>
            <div class="tooltip-section"><div class="tooltip-props-grid">
                <div v-if="item.equipJobs && item.equipJobs.length > 0" class="tooltip-prop">
                    <span class="tooltip-prop-label">装备职业</span>
                    <span class="tooltip-prop-value">{{ getJobNames(item.equipJobs) }}</span>
                </div>
                <div v-if="item.equipSex && item.equipSex !== 'All'" class="tooltip-prop">
                    <span class="tooltip-prop-label">性别限制</span>
                    <span class="tooltip-prop-value">{{ getSexName(item.equipSex) }}</span>
                </div>
                <div v-if="item.improveLevel > 0" class="tooltip-prop">
                    <span class="tooltip-prop-label">强化等级</span>
                    <span class="tooltip-prop-value grade-6">+{{ item.improveLevel }}</span>
                </div>
            </div></div>
            <div v-if="item.acquireRoute" class="tooltip-section">
                <div class="tooltip-section-title"><span class="tooltip-section-icon">📍</span> 获取途径</div>
                <div class="tooltip-acquire" v-html="item.acquireRoute"></div>
            </div>
            <div class="tooltip-divider"></div>
            <div class="tooltip-section"><div class="tooltip-tags">
                <span v-if="item.cannotTrade" class="tooltip-tag tag-red">无法交易</span>
                <span v-if="item.cannotSell" class="tooltip-tag tag-red">无法出售</span>
                <span v-if="item.auctionable" class="tooltip-tag tag-green">可拍卖</span>
                <span v-if="item.accountUsed" class="tooltip-tag tag-yellow">账号绑定</span>
                <span v-if="!item.cannotTrade && !item.cannotSell" class="tooltip-tag tag-green">可交易</span>
            </div></div>
        </template>
    </div>
</teleport>
`
    });

    app.mount(container);
})();
