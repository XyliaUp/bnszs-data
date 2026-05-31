// 世界账号卡片集合相关变量
let currentCollectionPage = 1;
let totalCollections = 0;
let currentCollectionSearchQuery = '';
let currentCollectionId = 0; // 添加缺少的变量定义

// 通用数据变量
let currentTab = 'items';
let currentResults = { skills: [], rewards: [], items: [], worldAccountCards: [] };
let currentSearchQuery = '';
let currentPage = 1;
const itemsPerPage = 20;
let totalItems = 0;
let currentItemSearchQuery = '';

// 绑定事件
function bindEvents() {
	// 页面加载完成后默认加载集合数据
	document.addEventListener('DOMContentLoaded', loadCollections);
	// 搜索框回车事件
	document.getElementById('searchInput')?.addEventListener('keypress', (e) => {
		if (e.key === 'Enter') search();
	});

	// 物品搜索框回车事件
	document.getElementById('itemSearchInput')?.addEventListener('keypress', (e) => {
		if (e.key === 'Enter') searchItems();
	});

	// 世界账号卡片搜索框回车事件
	document.getElementById('worldAccountCardSearchInput')?.addEventListener('keypress', (e) => {
		if (e.key === 'Enter') searchWorldAccountCards();
	});

	// 分页控件事件 - 通用处理所有类型
	document.getElementById('itemsPagination')?.addEventListener('click', handlePaginationClick);
	document.getElementById('worldAccountCardsPagination')?.addEventListener('click', handlePaginationClick);
}


// 处理分页点击
function handlePaginationClick(e) {
	if (e.target.closest('.page-link')) {
		e.preventDefault();
		const pageItem = e.target.closest('.page-item');
		if (pageItem.classList.contains('disabled')) return;

		if (e.target.closest('.page-link[aria-label="上一页"]')) {
			if (currentPage > 1) {
				currentPage--;
				loadDataForCurrentTab();
			}
		} else if (e.target.closest('.page-link[aria-label="下一页"]')) {
			const totalPages = Math.ceil(totalItems / itemsPerPage);
			if (currentPage < totalPages) {
				currentPage++;
				loadDataForCurrentTab();
			}
		} else {
			const pageNum = parseInt(e.target.textContent);
			if (!isNaN(pageNum) && pageNum !== currentPage) {
				currentPage = pageNum;
				loadDataForCurrentTab();
			}
		}
	}
}

// 根据当前标签加载数据
function loadDataForCurrentTab() {
	switch(currentTab) {
		case 'skills': loadSkills(); break;
		case 'items': loadItems(); break;
		case 'quests': loadQuests(); break;
		case 'world-account-cards': loadWorldAccountCards(); break;
	}
}

// 切换标签页
function switchTab(tab) {
	currentTab = tab;

	// 更新标签页样式
	document.querySelectorAll('.search-tab').forEach(t => {
		t.classList.remove('active');
	});
	document.querySelector(`[data-tab="${tab}"]`)?.classList.add('active');

	// 重新显示结果
	displayResults();
}

// 搜索功能
function search() {
	const query = document.getElementById('searchInput').value.trim();
	if (!query) {
		alert('请输入搜索关键词');
		return;
	}

	showLoading();
	fetch(`/api/search?q=${encodeURIComponent(query)}`)
		.then(response => response.json())
		.then(data => {
			hideLoading();
			if (data.success) {
				currentResults = {
					skills: data.data.skills || [],
					rewards: data.data.rewards || [],
					items: data.data.items || [],
					worldAccountCards: data.data.worldAccountCards || []
				};
				displayResults();
				updateResultCount(data.total || 0);
			} else {
				showError('搜索失败: ' + data.error);
			}
		})
		.catch(error => {
			hideLoading();
			console.error('搜索错误:', error);
			showError('搜索请求失败');
		});
}

// 搜索技能
function searchSkills() {
	const query = document.getElementById('skillSearchInput').value.trim();
	searchByType('skills', query);
}

// 搜索物品
function searchItems() {
	const query = document.getElementById('itemSearchInput').value.trim();
	currentItemSearchQuery = query; // 保存搜索关键词
	currentPage = 1; // 重置为第一页
	searchByType('items', query);
}

// 搜索任务
function searchQuests() {
	const query = document.getElementById('questSearchInput').value.trim();
	searchByType('quests', query);
}

// 搜索NPC
function searchNPCs() {
	const query = document.getElementById('npcSearchInput').value.trim();
	searchByType('npcs', query);
}

// 按类型搜索
function searchByType(type, query) {
	let endpoint = `/api/${type}?limit=${itemsPerPage}&page=${currentPage}`;
	if (query) {
		endpoint += `&search=${encodeURIComponent(query)}`;
	}
	fetch(endpoint)
		.then(response => response.json())
		.then(data => {
			if (data.success) {
				totalItems = data.total || 0;
				displayTypeResults(type, data.data || []);
				if (type === 'items') {
					updatePaginationControls();
				}
			} else {
				showError(`${type}List`, '搜索失败: ' + data.error);

			}
		})
		.catch(error => {
			console.error(`搜索${type}错误:`, error);
			showError(`${type}List`, '搜索请求失败');

		});
}

// 通用数据加载函数
function loadData(type, endpoint) {
	fetch(endpoint)
		.then(response => response.json())
		.then(data => {
			if (data.success) {
				totalItems = data.total || 0;
				// 统一更新currentResults对象
				currentResults = {
					...currentResults,
					[type]: data.data || []
				};
				// 统一处理所有类型的数据
				displayTypeResults(type, data.data || []);
				// 根据数据类型更新对应的分页控件
				if (type === 'worldAccountCards') {
					updatePaginationControls('worldAccountCardsPagination');
				} else {
					updatePaginationControls();
				}
			}
		})
		.catch(error => {
			console.error(`加载${type}错误:`, error);
			// 统一容器ID映射
			const containerId = `${type}List`;
			showError(containerId, `加载${type}失败`);
		});
}

// 加载物品数据
function loadItems() {
	let endpoint = `/api/items?limit=${itemsPerPage}&page=${currentPage}`;
	if (currentItemSearchQuery) {
		endpoint += `&search=${encodeURIComponent(currentItemSearchQuery)}`;
	}
	loadData('items', endpoint);
}

// 加载世界账号卡片集合数据
function loadCollections() {	
	showCollectionsLoading();
	let endpoint = `/api/world-account-card-collections?limit=20&page=${currentCollectionPage}`;
	if (currentCollectionSearchQuery) {
		endpoint += `&search=${encodeURIComponent(currentCollectionSearchQuery)}`;
	}
	fetch(endpoint)
		.then(response => response.json())
		.then(data => {
			hideCollectionsLoading();
			if (data.success) {
				totalCollections = data.total || 0;
				// 更新集合计数
				const collectionsCountElement = document.getElementById('collectionsCount');
				if (collectionsCountElement) {
					collectionsCountElement.textContent = totalCollections;
				}
				displayCollectionsResults(data.data || []);
			}
		})
		.catch(error => {
			hideCollectionsLoading();
			console.error('加载世界账号卡片集合错误:', error);
			showError('collectionsList', '加载世界账号卡片集合失败');
		});
}

// 显示集合加载中状态
function showCollectionsLoading() {
	showLoading('collectionsLoading', 'collectionsList');
}

// 隐藏集合加载中状态
function hideCollectionsLoading() {
	hideLoading('collectionsLoading', 'collectionsList');
}

// 显示集合结果
function displayCollectionsResults(data) {
	const container = document.getElementById('collectionsList');
	if (!container) return;

	container.innerHTML = '';

	if (data.length === 0) {
		container.innerHTML = `
			<div class="col-12 text-center text-muted p-4">
				<i class="bi bi-inbox display-4 text-muted"></i>
				<p class="mt-3">没有找到世界账号卡片集合数据</p>
			</div>
		`;
		return;
	}

	data.forEach(collection => {
		// 创建列元素
		const col = document.createElement('div');
		col.className = 'col-12 col-md-6 col-lg-4 mb-3';

		// 创建卡片元素
		const card = document.createElement('div');
		card.className = 'data-card collection-card h-100';
		card.innerHTML = `
			<div class="p-4 d-flex align-items-center h-100">
				<div class="collection-icon me-4">
					<i class="bi bi-collection-fill display-4 text-primary"></i>
				</div>
				<div class="flex-grow-1">
					<h5 class="mb-1">${collection.CollectionName}</h5>
					<p class="text-sm text-muted mb-0">包含 ${collection.CardCount || 0} 张卡片</p>
				</div>
				<span class="badge bg-secondary">ID: ${collection.Id}</span>
			</div>
		`;

		// 添加点击事件，显示该集合下的卡片
		card.addEventListener('click', () => {
			currentCollectionId = collection.Id;
			// 切换到世界账号卡片标签页
			document.getElementById('world-account-cards-tab')?.click();
		});

		// 添加鼠标悬停效果
		card.addEventListener('mouseover', () => {
			card.style.transform = 'scale(1.01)';
			card.style.boxShadow = '0 4px 8px rgba(0, 0, 0, 0.1)';
			card.style.transition = 'all 0.3s ease';
		});

		card.addEventListener('mouseout', () => {
			card.style.transform = 'scale(1)';
			card.style.boxShadow = 'none';
		});

		// 将卡片添加到列中，再将列添加到容器中
		col.appendChild(card);
		container.appendChild(col);
	});
}

// 加载世界账号卡片数据
function loadWorldAccountCards() {
	// 使用通用的数据加载函数
	let endpoint = `/api/world-account-cards?limit=${itemsPerPage}&page=${currentPage}`;
	if (currentSearchQuery) {
		endpoint += `&search=${encodeURIComponent(currentSearchQuery)}`;
	}
	// 如果选择了集合，添加集合ID参数
	if (currentCollectionId > 0) {
		endpoint += `&collectionId=${currentCollectionId}`;
	}
	loadData('worldAccountCards', endpoint);
}

// 搜索世界账号卡片
function searchWorldAccountCards() {
	const query = document.getElementById('worldAccountCardSearchInput').value.trim();
	currentSearchQuery = query;
	currentPage = 1;
	loadWorldAccountCards();
}

// 更新分页控件
function updatePaginationControls(paginationId = 'itemsPagination') {
	const paginationElement = document.getElementById(paginationId);
	const startRangeElement = document.getElementById(`${paginationId}StartRange`);
	const endRangeElement = document.getElementById(`${paginationId}EndRange`);
	const totalCountElement = document.getElementById(`${paginationId}TotalCount`);

	if (!paginationElement || !startRangeElement || !endRangeElement || !totalCountElement) {
		return;
	}

	// 更新显示范围和总计数
	const startRange = (currentPage - 1) * itemsPerPage + 1;
	// 根据不同的分页控件获取对应的总数据量
	let totalItemsCount;
	if (paginationId === 'worldAccountCardsPagination') {
		totalItemsCount = currentResults.worldAccountCards?.total || 0;
	} else {
		totalItemsCount = totalItems;
	}
	const endRange = Math.min(currentPage * itemsPerPage, totalItemsCount);
	startRangeElement.textContent = startRange;
	endRangeElement.textContent = endRange;
	totalCountElement.textContent = totalItemsCount;

	// 更新分页按钮状态
	const totalPages = Math.ceil(totalItems / itemsPerPage);
	const prevButton = paginationElement.querySelector('.page-link[aria-label="上一页"]').parentElement;
	const nextButton = paginationElement.querySelector('.page-link[aria-label="下一页"]').parentElement;

	prevButton.classList.toggle('disabled', currentPage === 1);
	nextButton.classList.toggle('disabled', currentPage === totalPages || totalPages === 0);

	// 更新页码按钮
	const pageButtonsContainer = paginationElement.querySelector('li:nth-child(2)').parentElement;
	// 清空现有页码按钮（保留上一页和下一页）
	while (pageButtonsContainer.children.length > 2) {
		pageButtonsContainer.removeChild(pageButtonsContainer.children[1]);
	}

	// 添加页码按钮
	if (totalPages > 1) {
		// 简单实现 - 只显示当前页和相邻页码
		let startPage = Math.max(1, currentPage - 2);
		let endPage = Math.min(totalPages, startPage + 4);

		// 调整起始页，确保显示5个页码
		if (endPage - startPage < 4) {
			startPage = Math.max(1, endPage - 4);
		}

		for (let i = startPage; i <= endPage; i++) {
			const li = document.createElement('li');
			li.className = `page-item ${i === currentPage ? 'active' : ''}`;
			li.innerHTML = `<a class="page-link" href="#">${i}</a>`;
			pageButtonsContainer.insertBefore(li, nextButton);
		}
	}
}

// 显示结果 - 按类型分组呈现
function displayResults() {
	const container = document.getElementById('searchResults');
	if (!container) return;

	container.innerHTML = '';

	// 创建类型分组对象
	const itemsByType = {
		skill: [],
		reward: [],
		item: [],
		'worldAccountCards': []
	};

	// 根据当前标签页收集数据
	switch (currentTab) {
		case 'skills':
			itemsByType.skill = currentResults.skills?.map(item => ({
				...item,
				type: 'skill'
			})) || [];
			break;
		case 'rewards':
			itemsByType.reward = currentResults.rewards?.map(item => ({
				...item,
				type: 'reward'
			})) || [];
			break;
		case 'items':
			itemsByType.item = currentResults.items?.map(item => ({
				...item,
				type: 'item'
			})) || [];
			break;
		case 'world-account-cards':
			itemsByType['worldAccountCards'] = currentResults.worldAccountCards?.map(item => ({
				...item,
				type: 'worldAccountCards'
			})) || [];
			break;
		default: // 'all'
			itemsByType.skill = currentResults.skills?.map(item => ({
				...item,
				type: 'skill'
			})) || [];
			itemsByType.reward = currentResults.rewards?.map(item => ({
				...item,
				type: 'reward'
			})) || [];
			itemsByType.item = currentResults.items?.map(item => ({
				...item,
				type: 'item'
			})) || [];
			itemsByType['worldAccountCards'] = currentResults.worldAccountCards?.map(item => ({
				...item,
				type: 'worldAccountCards'
			})) || [];
	}


	// 检查是否有数据
	const hasData = Object.values(itemsByType).some(items => items.length > 0);

	if (!hasData) {
		container.innerHTML = `
                <div class="text-center text-muted p-4">
                    <i class="bi bi-inbox display-4 text-muted"></i>
                    <p class="mt-3">没有找到匹配的结果</p>
                </div>
            `;
		return;
	}

	// 按类型渲染数据
	Object.keys(itemsByType).forEach(type => {
		const items = itemsByType[type];
		if (items.length === 0) return;

		// 创建类型标题
		const typeHeader = document.createElement('div');
		typeHeader.className = 'type-header mt-4 mb-2';
		typeHeader.innerHTML = `<h3 class="h5">(${items.length})</h3>`;
		container.appendChild(typeHeader);

		// 创建类型容器
		const typeContainer = document.createElement('div');
		typeContainer.className = 'type-container mb-6';
		container.appendChild(typeContainer);

		// 添加项目卡片到类型容器
		items.forEach(item => {
			typeContainer.appendChild(createItemCard(item));
		});
	});
}

// 显示类型结果
function displayTypeResults(type, data) {
	// 统一容器ID映射
	const containerId = `${type}List`;
	const container = document.getElementById(containerId);
	if (!container) return;

	container.innerHTML = '';

	if (data.length === 0) {
		container.innerHTML = `
                <div class="text-center text-muted p-4">
                    <i class="bi bi-inbox display-4 text-muted"></i>
                    <p class="mt-3">没有找到数据</p>
                </div>
            `;
		return;
	}

	data.forEach(item => {
		container.appendChild(createItemCard({
			...item,
			type: type
		}));
	});
}


// 创建项目卡片
function createItemCard(item) {
	const card = document.createElement('div');
	card.className = `data-card ${item.type}-card`;

	// 根据不同类型设置不同的卡片内容
	let cardContent = '';
	if (item.type === 'worldAccountCards') {
		cardContent = `
            <div class="p-3 d-flex align-items-center">
                <div class="flex-grow-1">
                    <h6 class="mb-1 grade-${item.CollectionGrade}">${item.CollectionName}</h6>
                    <p class="text-sm text-muted mb-0"></p>
                </div>
            </div>
        `;
	} else {
		cardContent = `
            <div class="p-3 d-flex align-items-center">
                <div class="card-icon">
                    <img src="https://game.gtimg.cn/images/bns/iconneoglo/${item.Id}.png"/>
                </div>
                <div class="flex-grow-1">
                    <h6 class="mb-1 grade-${item.ItemGrade}">${item.Name2}</h6>
                </div>
            </div>
        `;
	}

	card.innerHTML = cardContent;
	card.addEventListener('click', () => loadDetail(item));

	// 为卡片添加鼠标悬停效果
	card.addEventListener('mouseover', () => {
		card.style.transform = 'scale(1.02)';
		card.style.boxShadow = '0 4px 8px rgba(0, 0, 0, 0.1)';
		card.style.transition = 'all 0.3s ease';
	});

	card.addEventListener('mouseout', () => {
		card.style.transform = 'scale(1)';
		card.style.boxShadow = 'none';
	});
	return card;
}

// 加载项目详情
function loadDetail(item) {
	const container = document.getElementById('detailContent');
	if (!container) return;

	// 根据不同类型设置不同的详情URL
	let detailUrl = '';
	let title = '';

	if (item.type === 'worldAccountCards') {
		detailUrl = `/world-account-card/${item.Id}`;
		title = item.Name;
	} else {
		detailUrl = `/items/${item.Id}`;
		title = item.Name2;
	}

	// 创建iframe内容
	container.innerHTML = `<iframe src="${detailUrl}" width="100%" height="500px" frameborder="0"></iframe>`;

	// 更新模态框标题
	const modalTitle = document.getElementById('detailModalLabel');
	if (modalTitle) {
		modalTitle.innerHTML = `<i class="bi bi-info-circle"></i> ${title}`;
	}

	// 显示模态框
	const detailModal = new bootstrap.Modal(document.getElementById('detailModal'));
	detailModal.show();
}

// 关闭模态框
function closeModal() {
	const detailModal = bootstrap.Modal.getInstance(document.getElementById('detailModal'));
	if (detailModal) {
		detailModal.hide();
	}
}

// 显示加载状态
function showLoading(loadingId = 'loading', resultsId = 'searchResults') {
	const loading = document.getElementById(loadingId);
	const results = document.getElementById(resultsId);
	if (loading) loading.style.display = 'block';
	if (results) results.style.display = 'none';
}

// 隐藏加载状态
function hideLoading(loadingId = 'loading', resultsId = 'searchResults') {
	const loading = document.getElementById(loadingId);
	const results = document.getElementById(resultsId);
	if (loading) loading.style.display = 'none';
	if (results) results.style.display = 'block';
}

// 更新结果计数
function updateResultCount(count) {
	const counter = document.getElementById('resultCount');
	if (counter) counter.textContent = count;
}

// 显示错误信息
function showError(containerId, message) {
	const container = document.getElementById(containerId) || document.getElementById('searchResults');
	if (!container) return;

	container.innerHTML = `
		<div class="alert alert-danger" role="alert">
			<i class="bi bi-exclamation-circle me-2"></i>${message}
		</div>
	`;
}

// 初始化应用
document.addEventListener('DOMContentLoaded', () => {
	bindEvents();
});