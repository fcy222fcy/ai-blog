<template>
  <div class="my-articles-page">
    <!-- Header Section -->
    <div class="page-header-section">
      <div class="header-content">
        <div class="header-left">
          <div class="title-badge">创作中心</div>
          <h1 class="page-title">我的文章</h1>
          <p class="page-subtitle">管理您所有的创作内容</p>
        </div>
        <button class="btn btn-primary create-btn" @click="$router.push('/write')">
          <el-icon><Plus /></el-icon>
          <span>写新文章</span>
        </button>
      </div>

      <!-- Stats Cards -->
      <div class="stats-row">
        <div class="stat-card">
          <div class="stat-icon published">
            <el-icon><DocumentChecked /></el-icon>
          </div>
          <div class="stat-info">
            <span class="stat-value">{{ stats.published }}</span>
            <span class="stat-label">已发布</span>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon draft">
            <el-icon><Document /></el-icon>
          </div>
          <div class="stat-info">
            <span class="stat-value">{{ stats.draft }}</span>
            <span class="stat-label">草稿</span>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon views">
            <el-icon><View /></el-icon>
          </div>
          <div class="stat-info">
            <span class="stat-value">{{ stats.totalViews }}</span>
            <span class="stat-label">总阅读</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="filter-bar">
      <div class="filter-left">
        <div class="search-wrapper">
          <el-input
            v-model="searchQuery"
            placeholder="搜索文章标题..."
            clearable
            @input="handleSearch"
            class="search-input"
          >
            <template #prefix>
              <el-icon class="search-icon"><Search /></el-icon>
            </template>
          </el-input>
        </div>

        <div class="filter-group">
          <el-select v-model="filterStatus" placeholder="全部状态" clearable @change="handleFilterChange" size="large">
            <el-option label="全部" value="" />
            <el-option label="已发布" value="published" />
            <el-option label="草稿" value="draft" />
          </el-select>
        </div>

        <div class="filter-group">
          <el-select v-model="sortBy" placeholder="排序方式" @change="handleSortChange" size="large">
            <el-option label="最新创建" value="created_desc" />
            <el-option label="最早创建" value="created_asc" />
            <el-option label="阅读量高" value="views_desc" />
            <el-option label="阅读量低" value="views_asc" />
          </el-select>
        </div>
      </div>

      <div class="filter-right">
        <div class="view-toggle">
          <button
            type="button"
            :class="['view-btn', { active: viewMode === 'list' }]"
            @click="viewMode = 'list'"
          >
            <el-icon><List /></el-icon>
          </button>
          <button
            type="button"
            :class="['view-btn', { active: viewMode === 'grid' }]"
            @click="viewMode = 'grid'"
          >
            <el-icon><Grid /></el-icon>
          </button>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="articles-loading">
      <div v-for="i in 6" :key="i" class="skeleton-card">
        <div class="skeleton-image"></div>
        <div class="skeleton-content">
          <div class="skeleton-title"></div>
          <div class="skeleton-text"></div>
          <div class="skeleton-footer"></div>
        </div>
      </div>
    </div>

    <!-- Articles List -->
    <div v-else-if="filteredArticles.length > 0" class="articles-container">
      <!-- List View -->
      <div v-if="viewMode === 'list'" class="articles-list">
        <article
          v-for="article in filteredArticles"
          :key="article.id"
          class="article-card article-card-list"
        >
          <div class="card-left">
            <div class="status-badge" :class="article.status">
              {{ article.status === 'published' ? '已发布' : '草稿' }}
            </div>
            <h3 class="card-title" @click="goToDetail(article.id)">
              {{ article.title }}
            </h3>
            <p class="card-summary">{{ article.summary || '暂无摘要' }}</p>
            <div class="card-meta">
              <span class="meta-item">
                <el-icon><Clock /></el-icon>
                {{ formatRelativeDate(article.created_at) }}
              </span>
              <span class="meta-item">
                <el-icon><View /></el-icon>
                {{ article.view_count || 0 }} 阅读
              </span>
            </div>
          </div>

          <div class="card-right">
            <div class="card-actions">
              <button class="action-btn" @click="goToDetail(article.id)">
                <el-icon><View /></el-icon>
                查看
              </button>
              <button class="action-btn" @click="handleEdit(article)">
                <el-icon><Edit /></el-icon>
                编辑
              </button>
              <button class="action-btn action-btn-danger" @click="handleDelete(article)">
                <el-icon><Delete /></el-icon>
              </button>
            </div>
          </div>
        </article>
      </div>

      <!-- Grid View -->
      <div v-else class="articles-grid">
        <article
          v-for="article in filteredArticles"
          :key="article.id"
          class="article-card article-card-grid"
          @click="goToDetail(article.id)"
        >
          <div class="card-cover" v-if="article.cover_image">
            <img :src="article.cover_image" :alt="article.title" loading="lazy" />
            <div class="cover-overlay">
              <el-icon class="cover-icon"><View /></el-icon>
            </div>
          </div>
          <div class="card-content">
            <div class="card-header">
              <span class="status-badge" :class="article.status">
                {{ article.status === 'published' ? '已发布' : '草稿' }}
              </span>
            </div>
            <h3 class="card-title">{{ article.title }}</h3>
            <p class="card-summary">{{ article.summary || '暂无摘要' }}</p>
            <div class="card-footer">
              <div class="meta-group">
                <span class="meta-item">
                  <el-icon><View /></el-icon>
                  {{ article.view_count || 0 }}
                </span>
                <span class="meta-divider">•</span>
                <span class="meta-item">
                  <el-icon><Clock /></el-icon>
                  {{ formatRelativeDate(article.created_at) }}
                </span>
              </div>
            </div>
          </div>
        </article>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else class="empty-state">
      <div class="empty-content">
        <div class="empty-icon-wrapper">
          <el-icon :size="64" class="empty-icon"><Document /></el-icon>
        </div>
        <h3 class="empty-title">还没有文章</h3>
        <p class="empty-text">开始您的创作之旅吧</p>
        <button class="btn btn-primary" @click="$router.push('/write')">
          <el-icon><Plus /></el-icon>
          写第一篇文章
        </button>
      </div>
    </div>

    <!-- Pagination -->
    <div v-if="total > pageSize" class="pagination-wrapper">
      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="total"
        :page-sizes="[12, 24, 48]"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handlePageChange"
        background
        small
      />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  Plus, DocumentChecked, Document, View, Search, List, Grid, Clock, Edit, Delete
} from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import request from '../utils/request'

const router = useRouter()
const articles = ref([])
const loading = ref(false)
const page = ref(1)
const pageSize = ref(12)
const total = ref(0)
const searchQuery = ref('')
const filterStatus = ref('')
const sortBy = ref('created_desc')
const viewMode = ref('list')

const stats = ref({
  published: 0,
  draft: 0,
  totalViews: 0
})

const calculateStats = () => {
  stats.value.published = articles.value.filter(a => a.status === 'published').length
  stats.value.draft = articles.value.filter(a => a.status === 'draft').length
  stats.value.totalViews = articles.value.reduce((sum, a) => sum + (a.view_count || 0), 0)
}

const filteredArticles = computed(() => {
  let result = [...articles.value]

  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(a =>
      a.title?.toLowerCase().includes(query) ||
      (a.summary && a.summary.toLowerCase().includes(query))
    )
  }

  if (filterStatus.value) {
    result = result.filter(a => a.status === filterStatus.value)
  }

  result.sort((a, b) => {
    switch (sortBy.value) {
      case 'created_desc':
        return new Date(b.created_at) - new Date(a.created_at)
      case 'created_asc':
        return new Date(a.created_at) - new Date(b.created_at)
      case 'views_desc':
        return (b.view_count || 0) - (a.view_count || 0)
      case 'views_asc':
        return (a.view_count || 0) - (b.view_count || 0)
      default:
        return 0
    }
  })

  return result
})

const fetchArticles = async () => {
  loading.value = true
  try {
    const data = await request.get('/articles/my', {
      params: {
        page: page.value,
        page_size: pageSize.value
      }
    })
    articles.value = data.list
    total.value = data.total
    calculateStats()
  } catch (error) {
    console.error(error)
    ElMessage.error('加载文章失败')
  } finally {
    loading.value = false
  }
}

const formatRelativeDate = (date) => {
  const d = new Date(date)
  const now = new Date()
  const diff = now - d
  const days = Math.floor(diff / (1000 * 60 * 60 * 24))

  if (days === 0) return '今天'
  if (days === 1) return '昨天'
  if (days < 7) return `${days}天前`
  if (days < 30) return `${Math.floor(days / 7)}周前`
  return d.toLocaleDateString('zh-CN', { month: 'short', day: 'numeric' })
}

const goToDetail = (id) => {
  router.push(`/articles/${id}`)
}

const handleEdit = (article) => {
  router.push(`/edit/${article.id}`)
}

const handleDelete = (article) => {
  ElMessageBox.confirm(
    `确定要删除文章"${article.title}"吗？此操作不可恢复。`,
    '删除确认',
    {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
      confirmButtonClass: 'el-button--danger'
    }
  ).then(async () => {
    try {
      await request.delete(`/articles/${article.id}`)
      ElMessage.success('删除成功')
      fetchArticles()
    } catch (error) {
      console.error(error)
      ElMessage.error('删除失败')
    }
  })
}

const handleSearch = () => {
  page.value = 1
}

const handleFilterChange = () => {
  page.value = 1
  fetchArticles()
}

const handleSortChange = () => {
  // 前端排序
}

const handlePageChange = (newPage) => {
  page.value = newPage
  fetchArticles()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

const handleSizeChange = (newSize) => {
  pageSize.value = newSize
  page.value = 1
  fetchArticles()
}

onMounted(() => {
  fetchArticles()
})
</script>

<style scoped>
.my-articles-page {
  width: 100%;
  max-width: var(--container-max-width);
  margin: 0 auto;
  padding: 0 var(--container-padding);
  padding-bottom: var(--spacing-2xl);
}

/* Header Section */
.page-header-section {
  margin: var(--spacing-xl) 0 var(--spacing-xl);
  padding: var(--spacing-2xl);
  background: var(--color-accent-gradient);
  border-radius: var(--radius-xl);
  position: relative;
  overflow: hidden;
}

.page-header-section::before {
  content: '';
  position: absolute;
  top: -50%;
  right: -20%;
  width: 600px;
  height: 600px;
  background: radial-gradient(circle, rgba(255, 255, 255, 0.15) 0%, transparent 70%);
}

.header-content {
  position: relative;
  z-index: 1;
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: var(--spacing-xl);
}

.title-badge {
  display: inline-block;
  padding: 4px 12px;
  background: rgba(255, 255, 255, 0.2);
  border-radius: var(--radius-full);
  font-size: var(--font-size-xs);
  font-weight: var(--font-weight-semibold);
  margin-bottom: var(--spacing-md);
  text-transform: uppercase;
  letter-spacing: 1px;
}

.page-title {
  font-size: var(--font-size-3xl);
  font-weight: var(--font-weight-bold);
  margin: 0 0 var(--spacing-sm) 0;
  letter-spacing: -1px;
}

.page-subtitle {
  font-size: var(--font-size-base);
  color: rgba(255, 255, 255, 0.9);
  margin: 0;
  line-height: var(--line-height-relaxed);
}

.create-btn {
  background: white;
  color: var(--color-accent-primary);
  border: none;
  font-weight: var(--font-weight-semibold);
  box-shadow: var(--shadow-md);
}

.create-btn:hover {
  background: rgba(255, 255, 255, 0.95);
  transform: translateY(-2px);
  box-shadow: var(--shadow-glow);
}

/* Stats Row */
.stats-row {
  display: flex;
  gap: var(--spacing-md);
}

.stat-card {
  flex: 1;
  background: rgba(255, 255, 255, 0.15);
  backdrop-filter: blur(10px);
  border-radius: var(--radius-lg);
  padding: var(--spacing-lg);
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.stat-icon {
  width: 48px;
  height: 48px;
  border-radius: var(--radius-md);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
}

.stat-icon.published {
  background: rgba(103, 194, 58, 0.2);
  color: #00ff88;
}

.stat-icon.draft {
  background: rgba(144, 147, 153, 0.2);
  color: #8e9197;
}

.stat-icon.views {
  background: rgba(0, 212, 255, 0.2);
  color: var(--color-accent-primary);
}

.stat-info {
  display: flex;
  flex-direction: column;
}

.stat-value {
  font-size: 32px;
  font-weight: var(--font-weight-bold);
  line-height: 1;
  margin-bottom: 2px;
}

.stat-label {
  font-size: var(--font-size-xs);
  color: rgba(255, 255, 255, 0.8);
}

/* Filter Bar */
.filter-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: var(--spacing-md) var(--spacing-xl);
  background: var(--color-bg-secondary);
  border-radius: var(--radius-lg);
  border: 1px solid var(--color-border);
  margin-bottom: var(--spacing-xl);
}

.filter-left {
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
  flex: 1;
}

.search-wrapper {
  max-width: 300px;
}

.search-input :deep(.el-input__wrapper) {
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  padding: 6px 12px 6px 36px;
}

.search-icon {
  color: var(--color-text-muted);
  font-size: var(--font-size-sm);
}

.filter-group {
  width: 180px;
}

.filter-group :deep(.el-input__wrapper) {
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
}

.filter-right {
  display: flex;
  align-items: center;
}

.view-toggle {
  display: flex;
  gap: 4px;
  background: var(--color-bg-tertiary);
  padding: 4px;
  border-radius: var(--radius-md);
}

.view-btn {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  border: none;
  border-radius: var(--radius-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
  transition: all var(--transition-base);
}

.view-btn:hover {
  background: var(--color-bg-secondary);
  color: var(--color-text-primary);
}

.view-btn.active {
  background: var(--color-accent-gradient);
  color: white;
}

/* Loading State */
.articles-loading {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-lg);
}

.skeleton-card {
  display: flex;
  gap: var(--spacing-lg);
  background: var(--color-bg-secondary);
  border-radius: var(--radius-lg);
  padding: var(--spacing-lg);
  border: 1px solid var(--color-border);
}

.skeleton-image {
  width: 200px;
  height: 140px;
  border-radius: var(--radius-md);
  background: var(--color-bg-tertiary);
  flex-shrink: 0;
}

.skeleton-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: var(--spacing-sm);
}

.skeleton-title {
  height: 24px;
  width: 60%;
  border-radius: var(--radius-sm);
  background: var(--color-bg-tertiary);
}

.skeleton-text {
  height: 16px;
  width: 100%;
  border-radius: var(--radius-sm);
  background: var(--color-bg-tertiary);
}

.skeleton-footer {
  height: 32px;
  width: 40%;
  border-radius: var(--radius-sm);
  background: var(--color-bg-tertiary);
}

/* Articles Container */
.articles-container {
  margin-bottom: var(--spacing-xl);
}

/* List View */
.articles-list {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-md);
}

.article-card-list {
  display: flex;
  align-items: center;
  background: var(--color-bg-secondary);
  border-radius: var(--radius-lg);
  padding: var(--spacing-lg);
  border: 1px solid var(--color-border);
  transition: all var(--transition-base);
  cursor: pointer;
}

.article-card-list:hover {
  border-color: var(--color-border-hover);
  transform: translateX(4px);
  box-shadow: var(--shadow-md);
}

.card-left {
  flex: 1;
  min-width: 0;
}

.status-badge {
  display: inline-block;
  padding: 2px 8px;
  background: rgba(0, 212, 255, 0.15);
  color: var(--color-accent-primary);
  border-radius: var(--radius-full);
  font-size: var(--font-size-xs);
  margin-bottom: var(--spacing-sm);
}

.status-badge.published {
  background: rgba(0, 255, 136, 0.15);
  color: #00ff88;
}

.card-title {
  font-size: var(--font-size-lg);
  font-weight: var(--font-weight-semibold);
  margin: 0 0 var(--spacing-sm) 0;
  line-height: var(--line-height-tight);
  color: var(--color-text-primary);
}

.card-summary {
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
  margin: 0 0 var(--spacing-sm) 0;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.card-meta {
  display: flex;
  gap: var(--spacing-md);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.card-right {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-sm);
}

.card-actions {
  display: flex;
  gap: var(--spacing-sm);
}

.action-btn {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  padding: var(--spacing-sm) var(--spacing-md);
  background: var(--color-bg-tertiary);
  color: var(--color-text-secondary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  font-size: var(--font-size-sm);
  cursor: pointer;
  transition: all var(--transition-base);
}

.action-btn:hover {
  background: var(--color-accent-gradient);
  color: white;
  border-color: transparent;
}

.action-btn-danger {
  color: var(--color-error);
  border-color: rgba(255, 68, 102, 0.3);
}

.action-btn-danger:hover {
  background: rgba(255, 68, 102, 0.15);
  border-color: var(--color-error);
}

/* Grid View */
.articles-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: var(--spacing-lg);
}

.article-card-grid {
  background: var(--color-bg-secondary);
  border-radius: var(--radius-xl);
  overflow: hidden;
  border: 1px solid var(--color-border);
  cursor: pointer;
  transition: all var(--transition-base);
}

.article-card-grid:hover {
  transform: translateY(-4px);
  border-color: var(--color-border-hover);
  box-shadow: var(--shadow-lg);
}

.card-cover {
  position: relative;
  height: 180px;
  overflow: hidden;
  background: var(--color-bg-tertiary);
}

.card-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform var(--transition-slow);
}

.article-card-grid:hover .card-cover img {
  transform: scale(1.05);
}

.cover-overlay {
  position: absolute;
  inset: 0;
  background: rgba(0, 0, 0, 0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  opacity: 0;
  transition: opacity var(--transition-base);
}

.article-card-grid:hover .cover-overlay {
  opacity: 1;
}

.cover-overlay .el-icon {
  color: white;
  font-size: 32px;
}

.card-content {
  padding: var(--spacing-lg);
}

.card-header {
  margin-bottom: var(--spacing-sm);
}

.card-title {
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-semibold);
  margin: 0 0 var(--spacing-sm) 0;
  line-height: var(--line-height-tight);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.card-summary {
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
  margin: 0 0 var(--spacing-md) 0;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.card-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-top: var(--spacing-md);
  border-top: 1px solid var(--color-border);
}

.meta-group {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.meta-divider {
  opacity: 0.3;
}

/* Empty State */
.empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 400px;
}

.empty-content {
  text-align: center;
}

.empty-icon-wrapper {
  margin-bottom: var(--spacing-xl);
}

.empty-icon {
  color: var(--color-text-muted);
  opacity: 0.5;
}

.empty-title {
  font-size: var(--font-size-xl);
  font-weight: var(--font-weight-semibold);
  margin: 0 0 var(--spacing-sm) 0;
  color: var(--color-text-primary);
}

.empty-text {
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
  margin: 0 0 var(--spacing-xl) 0;
}

/* Pagination */
.pagination-wrapper {
  display: flex;
  justify-content: center;
  padding: var(--spacing-xl) 0;
}

/* ============================================
   Responsive Design
   ============================================ */
@media (max-width: 768px) {
  .my-articles-page {
    padding: 0 var(--spacing-md);
  }

  .page-header-section {
    padding: var(--spacing-xl) var(--spacing-lg);
  }

  .header-content {
    flex-direction: column;
    gap: var(--spacing-md);
  }

  .stats-row {
    flex-direction: column;
  }

  .filter-bar {
    flex-direction: column;
    gap: var(--spacing-md);
    align-items: stretch;
    padding: var(--spacing-md);
  }

  .filter-left {
    flex-direction: column;
    gap: var(--spacing-sm);
  }

  .filter-group {
    width: 100%;
  }

  .search-wrapper {
    max-width: 100%;
  }

  .articles-grid {
    grid-template-columns: 1fr;
  }

  .articles-loading {
    display: none;
  }

  .stat-value {
    font-size: 24px;
  }

  .action-btn {
    width: 100%;
    justify-content: center;
  }
}
</style>
