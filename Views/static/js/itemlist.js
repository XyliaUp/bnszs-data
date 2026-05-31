const { createApp, ref, computed, onMounted, onUnmounted } = Vue;

const ITEM_ICON_BASE = 'https://game.gtimg.cn/images/bns/icon/';

const CLASS_MAP = {
    blademaster: '剑士',
    kungfufighter: '拳师',
    forcemaster: '气功师',
    destroyer: '力士',
    assassin: '刺客',
    summoner: '召唤师',
    bladedancer: '灵剑士',
    warlock: '咒术师',
    soulfighter: '气宗师',
    shooter: '枪手',
    warroir: '斗士',
    archer: '弓手',
    spearmaster: '魔气师',
    thunderer: '星术师',
    dualblader: '双剑士',
    bard: '乐师'
};

const CATEGORIES = [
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

const app = createApp({
    setup() {
        const classes = Object.entries(CLASS_MAP).map(([key, name]) => ({
            key,
            name,
            iconUrl: `https://lean.bns.tools/bns/icons/2.2/${key}.png`
        }));

        const currentClass = ref(null);
        const currentCategory = ref(null);
        const searchQuery = ref('');
        const currentPage = ref(1);
        const totalItems = ref(0);
        const itemsPerPage = 50;
        const items = ref([]);
        const loading = ref(false);

        let searchTimer = null;

        const totalPages = computed(() => Math.ceil(totalItems.value / itemsPerPage));

        const visiblePages = computed(() => {
            const total = totalPages.value;
            if (total <= 1) return [];
            let start = Math.max(1, currentPage.value - 2);
            let end = Math.min(total, start + 4);
            if (end - start < 4) start = Math.max(1, end - 4);
            const pages = [];
            for (let i = start; i <= end; i++) pages.push(i);
            return pages;
        });

        function getItemIconUrl(id) {
            return `${ITEM_ICON_BASE}${id}.png`;
        }

        function getCategoryName(equipType) {
            if (!equipType) return '未知';
            const cat = CATEGORIES.find(c => c.key === equipType);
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

        async function loadItems() {
            loading.value = true;
            try {
                let url = `/api/item/items?page=${currentPage.value}&limit=${itemsPerPage}`;
                if (currentClass.value) url += `&job=${currentClass.value}`;
                if (currentCategory.value) url += `&category=${currentCategory.value}`;
                const search = searchQuery.value.trim();
                if (search) url += `&search=${encodeURIComponent(search)}`;

                const res = await fetch(url);
                const data = await res.json();
                if (data.success) {
                    items.value = data.data || [];
                    totalItems.value = data.total || 0;
                } else {
                    items.value = [];
                    totalItems.value = 0;
                }
            } catch (err) {
                console.error('加载物品失败:', err);
                items.value = [];
                totalItems.value = 0;
            } finally {
                loading.value = false;
            }
        }

        function selectClass(key) {
            currentClass.value = key;
            currentPage.value = 1;
            loadItems();
        }

        function selectCategory(key) {
            currentCategory.value = key;
            currentPage.value = 1;
            loadItems();
        }

        function onSearchInput() {
            clearTimeout(searchTimer);
            searchTimer = setTimeout(() => {
                currentPage.value = 1;
                loadItems();
            }, 300);
        }

        function goToPage(page) {
            if (page < 1 || page > totalPages.value) return;
            currentPage.value = page;
            loadItems();
            window.scrollTo({ top: 0, behavior: 'smooth' });
        }

        onMounted(() => {
            loadItems();
        });

        onUnmounted(() => {
            clearTimeout(searchTimer);
        });

        return {
            classes,
            categories: CATEGORIES,
            currentClass,
            currentCategory,
            searchQuery,
            currentPage,
            totalItems,
            items,
            loading,
            totalPages,
            visiblePages,
            getItemIconUrl,
            getCategoryName,
            getJobNames,
            getSexName,
            selectClass,
            selectCategory,
            onSearchInput,
            goToPage,
            showItemTooltip,
            hideItemTooltip,
            getIcon
        };
    }
});

app.mount('#app');
