const { createApp, ref, reactive, computed, onMounted } = Vue;

const rewardTypeLabels = {
    'personal': '个人掉落',
    'common': '队伍掉落',
    'difficulty-1-personal': '简单模式个人掉落',
    'difficulty-1-common': '简单模式队伍掉落',
    'difficulty-2-personal': '普通模式个人掉落',
    'difficulty-2-common': '普通模式队伍掉落',
    'difficulty-3-personal': '熟练模式个人掉落',
    'difficulty-3-common': '熟练模式队伍掉落',
};

function getRewardLabel(type) {
    return rewardTypeLabels[type] || type;
}

function isPersonalType(type) {
    return type === 'personal' || type.endsWith('-personal');
}

createApp({
    setup() {
        const dungeons = ref([]);
        const loading = ref(false);
        const searchQuery = ref('');
        const showPersonal = ref(true);
        const showCommon = ref(true);
        const expandedGroups = reactive({});
        let searchTimer = null;
        let rewardIdCounter = 0;

        const filteredDungeons = computed(() => {
            if (!searchQuery.value.trim()) return dungeons.value;
            const q = searchQuery.value.toLowerCase();
            return dungeons.value.filter(d => {
                if (d.Name.toLowerCase().includes(q)) return true;
                return d.Npcs.some(n => n.Name.toLowerCase().includes(q) || n.Label.toLowerCase().includes(q));
            });
        });

        function isGroupExpanded(key) {
            return !!expandedGroups[key];
        }

        function toggleGroup(key) {
            expandedGroups[key] = !expandedGroups[key];
        }

        async function loadData() {
            loading.value = true;
            try {
                const params = new URLSearchParams();
                if (searchQuery.value.trim()) params.set('search', searchQuery.value.trim());
                const res = await fetch('/api/dungeon/rewards?' + params);
                const json = await res.json();
                if (json.success) {
                    dungeons.value = json.data.map(d => ({
                        ...d,
                        Npcs: d.Npcs.map(npc => ({
                            ...npc,
                            parsedRewards: (npc.Rewards || [])
                                .filter(r => (isPersonalType(r.Type) && showPersonal.value) || (!isPersonalType(r.Type) && showCommon.value))
                                .map(r => ({
                                        ...r,
                                        id: ++rewardIdCounter,
                                        label: getRewardLabel(r.Type),
                                        groups: parseRewardData(r.Data),
                                    }
                                ))
                        }))
                    }));
                }
            } catch (err) {
                console.error('加载奖励数据失败:', err);
            } finally {
                loading.value = false;
            }
        }

        function onSearchInput() {
            clearTimeout(searchTimer);
            searchTimer = setTimeout(loadData, 300);
        }

        function onFilterChange() {
            loadData();
        }

        function parseRewardData(data) {
            if (!data) return [];
            const groups = [];

            parseFixedItems(data, groups);
            parseGroup12(data, groups);
            parseGroup3(data, groups);
            parseGroup4(data, groups, 4);
            parseGroup4(data, groups, 5);
            parseRareItems(data, groups);
            parseSelectedItems(data, groups);
            parseSmartGroups(data, groups);

            return groups;
        }

        function parseFixedItems(data, groups) {
            const items = [];
            for (let i = 1; ; i++) {
                const item = data[`fixed-item-${i}`];
                if (!item) break;
                items.push({
                    ...toItem(item),
                    min: data[`fixed-item-min-${i}`] ?? 1,
                    max: data[`fixed-item-max-${i}`] ?? 1,
                });
            }
            if (items.length > 0) groups.push({ name: '固定奖励', items });
        }

        function parseGroup12(data, groups) {
            const prob = data['group-1-2-probability'];
            if (!prob || prob <= 0) return;
            const totalWeight = data['group-1-2-total-prob-weight'] || 100;
            const ratio = prob / totalWeight;

            const g1 = collectIndexedItems(data, 'group-1-item-');
            if (g1.length > 0) {
                const p = data['group-1-prob-weight'] * ratio;
                groups.push({
                    name: `分组1 (${fmtPct(p)})`,
                    items: g1,
                    obtainableCount: data['group-1-assured-count'],
                });
            }

            const g2 = collectIndexedItems(data, 'group-2-item-');
            if (g2.length > 0) {
                const p = data['group-2-prob-weight'] * ratio;
                groups.push({
                    name: `分组2 (${fmtPct(p)})`,
                    items: g2,
                    obtainableCount: data['group-2-assured-count'],
                });
            }
        }

        function parseGroup3(data, groups) {
            if (!data['group-3-item-total-count'] || data['group-3-item-total-count'] <= 0) return;
            const items = [];
            for (let i = 1; ; i++) {
                const item = data[`group-3-item-${i}`];
                if (!item) break;
                items.push({
                    ...toItem(item),
                    probWeight: data[`group-3-item-prob-weight-${i}`],
                    probTotal: data['group-3-item-total-prob-weight'],
                });
            }
            groups.push({ name: `分组3 (${data['group-3-probability']}%)`, items });
        }

        function parseGroup4(data, groups, n) {
            const prefix = `group-${n}`;
            if (!data[`${prefix}-item-total-count`] || data[`${prefix}-item-total-count`] <= 0) return;
            const items = [];
            for (let i = 1; ; i++) {
                const item = data[`${prefix}-item-${i}`];
                if (!item) break;
                const rawMin = data[`${prefix}-item-min-${i}`] ?? 100;
                const rawMax = data[`${prefix}-item-max-${i}`] ?? 100;
                items.push({
                    ...toItem(item),
                    min: Math.floor(rawMin * 0.01),
                    max: Math.ceil(rawMax * 0.01),
                    probWeight: Math.min(100, rawMin),
                    probTotal: data[`${prefix}-item-total-count`],
                });
            }
            groups.push({
                name: `分组${n} (${data[`${prefix}-probability`]}%)`,
                items,
                obtainableCount: data[`${prefix}-selected-count`],
            });
        }

        function parseRareItems(data, groups) {
            if (!data['rare-item-total-count'] || data['rare-item-total-count'] <= 0) return;
            const probType = data['rare-item-prob-weight-type'] || 0;
            const items = [];
            for (let i = 1; ; i++) {
                const item = data[`rare-item-${i}`];
                if (!item) break;
                items.push({
                    ...toItem(item),
                    min: data[`rare-item-min-${i}`] ?? 1,
                    max: data[`rare-item-max-${i}`] ?? 1,
                    probWeight: data[`rare-item-prob-weight-${i}`],
                    probTotal: probType,
                });
            }
            groups.push({ name: '稀有奖励', items });
        }

        function parseSelectedItems(data, groups) {
            if (!data['selected-item-assured-count'] || data['selected-item-assured-count'] <= 0) return;
            const items = [];
            for (let i = 1; ; i++) {
                const item = data[`selected-item-${i}`];
                if (!item) break;
                const count = data[`selected-item-count-${i}`] ?? 1;
                items.push({ ...toItem(item), min: count, max: count });
            }
            groups.push({ name: '自选奖励', items });
        }

        function parseSmartGroups(data, groups) {
            parseSmartFixed(data, groups);
            parseSmartGroup12(data, groups);
            parseSmartGroup3(data, groups);
            parseSmartGroup4(data, groups, 4);
            parseSmartGroup4(data, groups, 5);
            parseSmartRare(data, groups);
        }

        function parseSmartFixed(data, groups) {
            const items = [];
            for (let i = 1; ; i++) {
                const reward = data[`smart-fixed-reward-${i}`];
                if (!reward) break;
                items.push(...collectSmartItems(reward));
            }
            if (items.length > 0) groups.push({ name: '智能固定奖励', items, isSmart: true });
        }

        function parseSmartGroup12(data, groups) {
            const prob = data['smart-group-1-2-probability'];
            if (!prob || prob <= 0) return;
            const totalWeight = data['smart-group-1-2-total-prob-weight'] || 100;
            const ratio = prob / totalWeight;

            const sg1 = [];
            for (let i = 1; ; i++) {
                const reward = data[`smart-group-1-reward-${i}`];
                if (!reward) break;
                const dropRate = reward['personal-pouch-drop-rate'] || reward['common-pouch-drop-rate'] || 100;
                sg1.push(...collectSmartItems(reward).map(it => ({
                    ...it,
                    probWeight: data['smart-group-1-prob-weight'] * ratio * dropRate,
                    probTotal: 10000,
                })));
            }
            if (sg1.length > 0) {
                groups.push({
                    name: `智能分组1 (${fmtPct(data['smart-group-1-prob-weight'] * ratio)})`,
                    items: sg1,
                    obtainableCount: data['smart-group-1-assured-count'],
                    isSmart: true,
                });
            }

            const sg2 = [];
            for (let i = 1; ; i++) {
                const reward = data[`smart-group-2-reward-${i}`];
                if (!reward) break;
                const dropRate = reward['personal-pouch-drop-rate'] || reward['common-pouch-drop-rate'] || 100;
                sg2.push(...collectSmartItems(reward).map(it => ({
                    ...it,
                    probWeight: data['smart-group-2-prob-weight'] * ratio * dropRate,
                    probTotal: 10000,
                })));
            }
            if (sg2.length > 0) {
                groups.push({
                    name: `智能分组2 (${fmtPct(data['smart-group-2-prob-weight'] * ratio)})`,
                    items: sg2,
                    obtainableCount: data['smart-group-2-assured-count'],
                    isSmart: true,
                });
            }
        }

        function parseSmartGroup3(data, groups) {
            if (!data['smart-group-3-reward-total-count'] || data['smart-group-3-reward-total-count'] <= 0) return;
            const items = [];
            for (let i = 1; ; i++) {
                const reward = data[`smart-group-3-reward-${i}`];
                if (!reward) break;
                const dropRate = reward['personal-pouch-drop-rate'] || reward['common-pouch-drop-rate'] || 100;
                items.push(...collectSmartItems(reward).map(it => ({
                    ...it,
                    probWeight: data['smart-group-3-probability'] * dropRate,
                    probTotal: 10000,
                })));
            }
            if (items.length > 0) {
                groups.push({ name: `智能分组3 (${data['smart-group-3-probability']}%)`, items, isSmart: true });
            }
        }

        function parseSmartGroup4(data, groups, n) {
            const prefix = `smart-group-${n}`;
            if (!data[`${prefix}-reward-total-count`] || data[`${prefix}-reward-total-count`] <= 0) return;
            const items = [];
            for (let i = 1; ; i++) {
                const reward = data[`${prefix}-reward-${i}`];
                if (!reward) break;
                const dropRate = reward['personal-pouch-drop-rate'] || reward['common-pouch-drop-rate'] || 100;
                items.push(...collectSmartItems(reward).map(it => ({
                    ...it,
                    probWeight: data[`${prefix}-probability`] * dropRate,
                    probTotal: 10000,
                })));
            }
            if (items.length > 0) {
                groups.push({
                    name: `智能分组${n} (${data[`${prefix}-probability`]}%)`,
                    items,
                    obtainableCount: data[`${prefix}-selected-count`],
                    isSmart: true,
                });
            }
        }

        function parseSmartRare(data, groups) {
            if (!data['smart-rare-reward-total-count'] || data['smart-rare-reward-total-count'] <= 0) return;
            const probType = data['smart-rare-reward-prob-weight-type'] || 0;
            const items = [];
            for (let i = 1; ; i++) {
                const reward = data[`smart-rare-reward-${i}`];
                if (!reward) break;
                const dropRate = reward['personal-pouch-drop-rate'] || reward['common-pouch-drop-rate'] || 100;
                items.push(...collectSmartItems(reward).map(it => ({
                    ...it,
                    probWeight: dropRate * (data[`smart-rare-reward-prob-weight-${i}`] || 1),
                    probTotal: 100 * (probType || 1),
                })));
            }
            if (items.length > 0) groups.push({ name: '智能稀有奖励', items, isSmart: true });
        }

        function collectIndexedItems(data, prefix) {
            const items = [];
            for (let i = 1; ; i++) {
                const item = data[`${prefix}${i}`];
                if (!item) break;
                items.push(toItem(item));
            }
            return items;
        }

        function collectSmartItems(reward) {
            const items = [];
            for (let i = 1; ; i++) {
                const item = reward[`item-${i}`];
                if (!item) break;
                items.push(toItem(item));
            }
            return items;
        }

        function toItem(val) {
            if (typeof val === 'string') return { id: 0, name: val, grade: 0 };
            return { id: val.id || 0, name: val.name || String(val), grade: val.grade || 0 };
        }

        function fmtPct(val) {
            if (val == null || val === 0) return '';
            if (val >= 100) return '100%';
            if (val >= 1) return val.toFixed(1) + '%';
            if (val >= 0.01) return val.toFixed(2) + '%';
            return val.toFixed(4) + '%';
        }

        function formatItemProb(item) {
            if (item.probWeight == null || item.probWeight === 0) return '';
            if (!item.probTotal) return fmtPct(item.probWeight);
            const pct = (item.probWeight / item.probTotal) * 100;
            return fmtPct(pct);
        }

        function onItemEnter(e, itemId) {
            if (!itemId) return;
            showItemTooltip(itemId, 1, e.currentTarget);
        }

        function onItemLeave() {
            hideItemTooltip();
        }

        onMounted(loadData);

        return {
            dungeons, loading, searchQuery, showPersonal, showCommon,
            filteredDungeons, onSearchInput, onFilterChange,
            isGroupExpanded, toggleGroup,
            fmtPct, formatItemProb, getIcon,
            onItemEnter, onItemLeave,
        };
    }
}).mount('#app');
