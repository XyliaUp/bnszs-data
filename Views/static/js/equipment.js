const { createApp, ref, reactive, computed, onMounted, watch } = Vue;

const ITEM_ICON_BASE = 'https://game.gtimg.cn/images/bns/icon/';

const EQUIP_TYPES = [
    { key: 'Weapon', name: '武器' },
    { key: 'Necklace', name: '项链' },
    { key: 'Earring', name: '耳环' },
    { key: 'Ring', name: '戒指' },
    { key: 'Bracelet', name: '手镯' },
    { key: 'Belt', name: '腰带' },
    { key: 'Gloves', name: '手套' },
    { key: 'Soul', name: '灵魂石' },
    { key: 'Pet1', name: '宠物' },
    { key: 'Soul2', name: '灵魂石2' },
    { key: 'Nova', name: '新星' }
];

const GRADE_COLORS = {
    'Grade1': '#9B9B9B',
    'Grade2': '#FFFFFF',
    'Grade3': '#57FF78',
    'Grade4': '#00D9FF',
    'Grade5': '#D836FF',
    'Grade6': '#F2B234',
    'Grade7': '#FF7802',
    'Grade8': '#FF0085',
    'Grade9': '#FFED23'
};

const GRADE_BG_COLORS = {
    'Grade1': '#2a2a2a',
    'Grade2': '#3a3a3a',
    'Grade3': '#0a2a0a',
    'Grade4': '#001a2a',
    'Grade5': '#1a002a',
    'Grade6': '#2a1a00',
    'Grade7': '#2a0a00',
    'Grade8': '#2a0010',
    'Grade9': '#2a2a00'
};

const GROWTH_CATEGORY_COLORS = {
    'Dungeon': '#00D9FF',
    'Raid': '#FF7802',
    'Pvp': '#FF0085',
    'Attribute': '#57FF78',
    'Etc1': '#9B9B9B',
    'Etc2': '#D836FF'
};

const app = createApp({
    setup() {
        const equipTypes = EQUIP_TYPES;
        const currentType = ref('Weapon');
        const searchQuery = ref('');
        const nodes = ref([]);
        const edges = ref([]);
        const routes = ref([]);
        const selectedRoute = ref(-1);
        const selectedNode = ref(null);
        const loading = ref(false);
        const zoom = ref(1);
        const offsetX = ref(0);
        const offsetY = ref(0);
        const startItemId = ref(null);
        const endItemId = ref(null);
        const canvasWidth = ref(1200);
        const canvasHeight = ref(800);
        const priority = ref('definite');
        const discount = ref(0.9);
        const itemDetail = ref(null);
        const adjustX = ref(0);
        const adjustY = ref(0);
        const errorMessage = ref('');

        const canvasStyle = computed(() => ({
            transform: `scale(${zoom.value})`
        }));

        const CELL_WIDTH = 100;
        const CELL_HEIGHT = 100;

        function getNodeX(node) {
            return node.column * CELL_WIDTH + CELL_WIDTH / 2 + adjustX.value;
        }

        function getNodeY(node) {
            return node.row * CELL_HEIGHT + CELL_HEIGHT / 2 + adjustY.value;
        }

        function getGradeColor(grade) {
            return GRADE_COLORS[grade] || '#FFFFFF';
        }

        function getGradeBgColor(grade) {
            return GRADE_BG_COLORS[grade] || '#2a2a2a';
        }

        function getCategoryColor(cat) {
            return GROWTH_CATEGORY_COLORS[cat] || '#9B9B9B';
        }

        function getNodeClass(node) {
            return {
                'node-selected': selectedNode.value?.id === node.id,
                'node-start': startItemId.value === node.id,
                'node-end': endItemId.value === node.id
            };
        }

        function truncateName(name) {
            if (!name) return '';
            return name.length > 8 ? name.substring(0, 8) + '...' : name;
        }

        function formatMoney(value) {
            if (!value) return '0';
            if (value >= 100000000) return (value / 100000000).toFixed(2) + '亿';
            if (value >= 10000) return (value / 10000).toFixed(0) + '万';
            return value.toString();
        }

        function getCategoryName(type) {
            const cat = EQUIP_TYPES.find(t => t.key === type);
            return cat ? cat.name : type;
        }

        function getIcon(id) {
            return `${ITEM_ICON_BASE}${id}.png`;
        }

        function getItemName(id) {
            const node = nodes.value.find(n => n.id === id);
            return node ? node.name : `#${id}`;
        }

        function getEdgePath(edge) {
            const startNode = nodes.value.find(n => n.id === edge.startItemId);
            const endNode = nodes.value.find(n => n.id === edge.endItemId);
            
            if (!startNode || !endNode) return '';

            const x1 = getNodeX(startNode);
            const y1 = getNodeY(startNode);
            const x2 = getNodeX(endNode);
            const y2 = getNodeY(endNode);

            let path = `M ${x1} ${y1}`;
            
            if (edge.startOrientation === 'Horizontal' || edge.endOrientation === 'Horizontal') {
                const midY = (y1 + y2) / 2;
                path += ` L ${(x1 + x2) / 2} ${midY} L ${x2} ${y2}`;
            } else {
                const midX = (x1 + x2) / 2;
                path += ` L ${midX} ${(y1 + y2) / 2} L ${x2} ${y2}`;
            }
            
            return path;
        }

        async function loadGraph() {
            loading.value = true;
            errorMessage.value = '';
            try {
                const res = await fetch(`/api/equipment/graph?type=${currentType.value}`);
                const data = await res.json();
                
                console.log('API Response:', data);
                
                if (data.success) {
                    nodes.value = data.nodes;
                    edges.value = data.edges;
                    console.log(`Loaded ${nodes.value.length} nodes, ${edges.value.length} edges`);
                    updateCanvasSize();
                } else {
                    errorMessage.value = data.error || '加载失败';
                }
            } catch (err) {
                console.error('加载装备图失败:', err);
                errorMessage.value = '加载失败: ' + err.message;
            } finally {
                loading.value = false;
            }
        }

        function updateCanvasSize() {
            if (nodes.value.length === 0) return;
            
            const maxCol = Math.max(...nodes.value.map(n => n.column)) + 2;
            const minCol = Math.min(...nodes.value.map(n => n.column)) - 1;
            const maxRow = Math.max(...nodes.value.map(n => n.row)) + 2;
            const minRow = Math.min(...nodes.value.map(n => n.row)) - 1;
            
            canvasWidth.value = (maxCol - minCol) * CELL_WIDTH + 200;
            canvasHeight.value = (maxRow - minRow) * CELL_HEIGHT + 200;
            
            adjustX.value = -minCol * CELL_WIDTH + 100;
            adjustY.value = -minRow * CELL_HEIGHT + 100;
            
            console.log(`Canvas: ${canvasWidth.value}x${canvasHeight.value}, adjust: (${adjustX.value}, ${adjustY.value})`);
        }

        function selectType(type) {
            currentType.value = type;
            routes.value = [];
            selectedRoute.value = -1;
            startItemId.value = null;
            endItemId.value = null;
            loadGraph();
        }

        function onSearch() {
            const query = searchQuery.value.toLowerCase();
            if (!query) return;
            
            const found = nodes.value.find(n => n.name.toLowerCase().includes(query));
            if (found) {
                selectedNode.value = found;
            }
        }

        function selectNode(node) {
            selectedNode.value = node;
        }

        async function showItemDetail(node) {
            try {
                const res = await fetch(`/api/equipment/item?name=${encodeURIComponent(node.id)}`);
                const data = await res.json();
                if (data.success) {
                    itemDetail.value = data.data;
                }
            } catch (err) {
                console.error('获取物品详情失败:', err);
            }
        }

        function closeDetail() {
            itemDetail.value = null;
        }

        function searchStartItem() {
            if (selectedNode.value) {
                startItemId.value = selectedNode.value.id;
            }
        }

        function searchEndItem() {
            if (selectedNode.value) {
                endItemId.value = selectedNode.value.id;
            }
        }

        async function findPath() {
            if (!startItemId.value || !endItemId.value) {
                alert('请先选择起点和终点');
                return;
            }

            try {
                const res = await fetch(`/api/equipment/path?startId=${startItemId.value}&endId=${endItemId.value}&priority=${priority.value}`);
                const data = await res.json();
                
                if (data.success) {
                    routes.value = data.routes;
                    discount.value = data.discount || 0.9;
                    selectedRoute.value = 0;
                } else {
                    alert('未找到路线');
                }
            } catch (err) {
                console.error('查找路线失败:', err);
            }
        }

        function selectRoute(index) {
            selectedRoute.value = index;
        }

        function resetView() {
            zoom.value = 1;
            updateCanvasSize();
        }

        function onWheel(event) {
            event.preventDefault();
            const delta = event.deltaY > 0 ? -0.1 : 0.1;
            zoom.value = Math.max(0.3, Math.min(2, zoom.value + delta));
        }

        function isEdgeInRoute(edge, routeIndex) {
            if (routeIndex < 0 || routeIndex >= routes.value.length) return false;
            const route = routes.value[routeIndex];
            return route.path.some(p => p.startItemId === edge.startItemId && p.endItemId === edge.endItemId);
        }

        watch(currentType, () => {
            loadGraph();
        });

        onMounted(() => {
            loadGraph();
        });

        return {
            equipTypes,
            currentType,
            searchQuery,
            nodes,
            edges,
            routes,
            selectedRoute,
            selectedNode,
            loading,
            zoom,
            offsetX,
            offsetY,
            startItemId,
            endItemId,
            canvasWidth,
            canvasHeight,
            canvasStyle,
            priority,
            discount,
            itemDetail,
            errorMessage,
            getNodeX,
            getNodeY,
            getGradeColor,
            getGradeBgColor,
            getCategoryColor,
            getNodeClass,
            truncateName,
            formatMoney,
            getCategoryName,
            getIcon,
            getItemName,
            getEdgePath,
            selectType,
            onSearch,
            selectNode,
            showItemDetail,
            closeDetail,
            searchStartItem,
            searchEndItem,
            findPath,
            selectRoute,
            resetView,
            onWheel,
            isEdgeInRoute
        };
    }
});

app.mount('#equipment-app');