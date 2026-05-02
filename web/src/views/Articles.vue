<template>
  <div class="articles-page">
    <!-- Hero Section -->
    <div class="hero-section">
      <div class="hero-content">
        <div class="hero-badge">精选文章</div>
        <h1 class="hero-title">探索技术世界</h1>
        <p class="hero-subtitle">发现深度技术文章，与开发者一起成长</p>
      </div>
      <div class="hero-actions">
        <div class="search-box">
          <el-input
            v-model="searchQuery"
            placeholder="搜索文章..."
            clearable
            @keyup.enter="handleSearch"
          >
            <template #prefix>
              <el-icon class="search-icon"><Search /></el-icon>
            </template>
          </el-input>
        </div>
      </div>
    </div>

    <!-- Main Content -->
    <div class="articles-main">
      <!-- Left Sidebar -->
      <aside class="sidebar-left">
        <div class="sidebar-section">
          <h3 class="sidebar-title">分类</h3>
          <nav class="category-nav">
            <a
              v-for="category in categories"
              :key="category"
              href="#"
              class="category-link"
              :class="{ active: selectedCategory === category }"
              @click.prevent="selectCategory(category)"
            >
              <span class="category-count">{{ categoryCounts[category] || 0 }}</span>
              <span class="category-name">{{ category }}</span>
            </a>
          </nav>
        </div>

        <div class="sidebar-section">
          <h3 class="sidebar-title">热门标签</h3>
          <div class="tags-list">
            <a
              v-for="tag in hotTags"
              :key="tag"
              href="#"
              class="tag-item"
              @click.prevent="selectTag(tag)"
            >
              #{{ tag }}
            </a>
          </div>
        </div>

        <div class="sidebar-section">
          <h3 class="sidebar-title">关于</h3>
          <p class="sidebar-text">
            AI Blog 是一个专注于技术分享和深度学习的平台，分享来自开发者的真实经验。
          </p>
        </div>
      </aside>

      <!-- Articles Grid -->
      <main class="articles-content">
        <!-- Filter Bar -->
        <div class="filter-bar">
          <div class="filter-left">
            <span class="filter-count">{{ filteredArticles.length }} 篇文章</span>
          </div>
          <div class="filter-right">
            <select v-model="viewMode" class="view-select" @change="handleViewModeChange">
              <option value="grid">网格视图</option>
              <option value="list">列表视图</option>
            </select>
          </div>
        </div>

        <!-- Loading Skeleton -->
        <div v-if="loading" class="articles-loading">
          <div v-for="i in 8" :key="i" class="skeleton-article">
            <div class="skeleton-image"></div>
            <div class="skeleton-content">
              <div class="skeleton-title"></div>
              <div class="skeleton-text"></div>
              <div class="skeleton-footer"></div>
            </div>
          </div>
        </div>

        <!-- Articles Grid/List -->
        <div v-else-if="filteredArticles.length > 0" class="articles-container">
          <!-- Grid View -->
          <div v-if="viewMode === 'grid'" class="articles-grid">
            <article
              v-for="article in filteredArticles"
              :key="article.id"
              class="article-card"
              @click="goToDetail(article.id)"
            >
              <!-- Cover Image -->
              <div v-if="article.cover_image" class="article-image">
                <img :src="article.cover_image" :alt="article.title" loading="lazy" />
                <div class="article-overlay">
                  <span class="read-btn">阅读文章</span>
                </div>
              </div>

              <!-- Category Badge -->
              <div v-if="article.category" class="category-badge">
                {{ article.category }}
              </div>

              <!-- Content -->
              <div class="article-content">
                <h3 class="article-title">{{ article.title }}</h3>
                <p class="article-summary">{{ article.summary || '暂无摘要' }}</p>

                <!-- Article Meta -->
                <div class="article-meta">
                  <div class="author-info">
                    <el-avatar :size="24" :icon="UserFilled" class="author-avatar" />
                    <span class="author-name">{{ article.user?.username }}</span>
                  </div>
                  <div class="meta-items">
                    <span class="meta-item">
                      <el-icon><View /></el-icon>
                      {{ article.view_count || 0 }}
                    </span>
                    <span class="meta-item">
                      <el-icon><Clock /></el-icon>
                      {{ formatDate(article.created_at) }}
                    </span>
                  </div>
                </div>
              </div>
            </article>
          </div>

          <!-- List View -->
          <div v-else class="articles-list">
            <article
              v-for="article in filteredArticles"
              :key="article.id"
              class="article-card article-card-list"
              @click="goToDetail(article.id)"
            >
              <div v-if="article.cover_image" class="article-image-small">
                <img :src="article.cover_image" :alt="article.title" loading="lazy" />
              </div>

              <div class="article-content-list">
                <div class="article-header">
                  <h3 class="article-title">{{ article.title }}</h3>
                  <div v-if="article.category" class="category-badge">{{ article.category }}</div>
                </div>

                <p class="article-summary">{{ article.summary || '暂无摘要' }}</p>

                <div class="article-meta">
                  <div class="author-info">
                    <el-avatar :size="24" :icon="UserFilled" class="author-avatar" />
                    <span class="author-name">{{ article.user?.username }}</span>
                  </div>
                  <div class="meta-items">
                    <span class="meta-item">
                      <el-icon><View /></el-icon>
                      {{ article.view_count || 0 }}
                    </span>
                    <span class="meta-item">
                      <el-icon><Clock /></el-icon>
                      {{ formatDate(article.created_at) }}
                    </span>
                  </div>
                </div>
              </div>
            </article>
          </div>
        </div>

        <!-- Empty State -->
        <div v-else class="empty-state">
          <div class="empty-icon-wrapper">
            <el-icon :size="64" class="empty-icon"><Document /></el-icon>
          </div>
          <h3 class="empty-title">没有找到文章</h3>
          <p class="empty-text">尝试其他搜索词或分类筛选</p>
          <button class="btn btn-primary" @click="$router.push('/write')">
            创建新文章
          </button>
        </div>

        <!-- Pagination -->
        <div v-if="total > pageSize && !loading" class="pagination-wrapper">
          <el-pagination
            v-model:current-page="page"
            v-model:page-size="pageSize"
            :total="total"
            :page-sizes="[12, 24, 48, 96]"
            layout="total, sizes, prev, pager, next, jumper"
            @size-change="handleSizeChange"
            @current-change="handlePageChange"
            background
            small
          />
        </div>
      </main>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Search, View, Clock, UserFilled, Document } from '@element-plus/icons-vue'
import request from '../utils/request'

const router = useRouter()
const articles = ref([])
const page = ref(1)
const pageSize = ref(12)
const total = ref(0)
const loading = ref(false)
const searchQuery = ref('')
const selectedCategory = ref('全部')
const selectedTag = ref(null)
const viewMode = ref('grid')

// Mock categories (from article data)
const categories = ref(['全部', '后端', '前端', '人工智能', 'DevOps', '架构设计', '数据库', '网络'])

// Mock category counts
const categoryCounts = ref({
  全部: 156,
  后端: 45,
  前端: 38,
  人工智能: 32,
  DevOps: 18,
  架构设计: 12,
  数据库: 8,
  网络: 3
})

// Mock hot tags
const hotTags = ref(['Vue', 'React', 'Go', 'AI', 'Docker', 'Kubernetes', 'WebAssembly', 'TypeScript'])

const fetchArticles = async () => {
  loading.value = true
  try {
    const params = {
      page: page.value,
      page_size: pageSize.value,
      status: 'published'
    }

    if (searchQuery.value) {
      params.search = searchQuery.value
    }

    if (selectedCategory.value !== '全部') {
      params.category = selectedCategory.value
    }

    if (selectedTag.value) {
      params.tag = selectedTag.value
    }

    const data = await request.get('/articles', { params })
    articles.value = data.list
    total.value = data.total
  } catch (error) {
    console.error('Failed to fetch articles:', error)
    articles.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

const filteredArticles = computed(() => {
  let result = articles.value

  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(article =>
      article.title?.toLowerCase().includes(query) ||
      article.summary?.toLowerCase().includes(query) ||
      article.category?.toLowerCase().includes(query)
    )
  }

  if (selectedTag.value) {
    result = result.filter(article =>
      article.tags?.includes(selectedTag.value)
    )
  }

  return result
})

const formatDate = (date) => {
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

const handleSearch = () => {
  page.value = 1
  fetchArticles()
}

const selectCategory = (category) => {
  selectedCategory.value = category
  page.value = 1
  fetchArticles()
}

const selectTag = (tag) => {
  selectedTag.value = selectedTag.value === tag ? null : tag
  page.value = 1
  fetchArticles()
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

const handleViewModeChange = () => {
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

onMounted(() => {
  fetchArticles()
})
</script>

<style scoped>
.articles-page {
  width: 100%;
  max-width: var(--container-max-width);
  margin: 0 auto;
}

/* ============================================
   Hero Section
   ============================================ */
.hero-section {
  margin: var(--spacing-xl) var(--container-padding);
  padding: var(--spacing-3xl) var(--spacing-2xl);
  background: linear-gradient(135deg, rgba(0, 212, 255, 0.1) 0%, rgba(0, 102, 255, 0.1) 100%);
  border-radius: var(--radius-xl);
  border: 1px solid rgba(0, 212, 255, 0.2);
  position: relative;
  overflow: hidden;
}

.hero-section::before {
  content: '';
  position: absolute;
  top: -50%;
  right: -20%;
  width: 600px;
  height: 600px;
  background: radial-gradient(circle, rgba(0, 212, 255, 0.15) 0%, transparent 70%);
}

.hero-content {
  position: relative;
  z-index: 1;
  max-width: 600px;
}

.hero-badge {
  display: inline-block;
  padding: 4px 12px;
  background: var(--color-accent-gradient);
  border-radius: var(--radius-full);
  font-size: var(--font-size-xs);
  font-weight: var(--font-weight-semibold);
  margin-bottom: var(--spacing-md);
  text-transform: uppercase;
  letter-spacing: 1px;
}

.hero-title {
  font-size: var(--font-size-4xl);
  font-weight: var(--font-weight-bold);
  margin: 0 0 var(--spacing-sm) 0;
  letter-spacing: -1px;
  background: var(--color-accent-gradient);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.hero-subtitle {
  font-size: var(--font-size-lg);
  color: var(--color-text-secondary);
  margin: 0;
  line-height: var(--line-height-relaxed);
}

.hero-actions {
  margin-top: var(--spacing-xl);
  max-width: 500px;
}

.search-box {
  width: 100%;
}

.search-box :deep(.el-input__wrapper) {
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  box-shadow: none;
  transition: all var(--transition-base);
}

.search-box :deep(.el-input__wrapper:hover) {
  border-color: var(--color-border-hover);
  box-shadow: var(--shadow-sm);
}

.search-box :deep(.el-input__wrapper.is-focus) {
  border-color: var(--color-accent-primary);
  box-shadow: var(--shadow-glow);
}

.search-icon {
  color: var(--color-text-muted);
}

/* ============================================
   Main Content
   ============================================ */
.articles-main {
  display: grid;
  grid-template-columns: 280px 1fr;
  gap: var(--spacing-xl);
  margin: 0 var(--container-padding) var(--spacing-2xl);
}

/* Left Sidebar */
.sidebar-left {
  position: sticky;
  top: calc(var(--header-height) + var(--spacing-xl));
  height: fit-content;
}

.sidebar-section {
  margin-bottom: var(--spacing-2xl);
}

.sidebar-title {
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-semibold);
  margin: 0 0 var(--spacing-md) 0;
  padding-bottom: var(--spacing-sm);
  border-bottom: 1px solid var(--color-border);
}

.category-nav {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-xs);
}

.category-link {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--spacing-sm) var(--spacing-md);
  border-radius: var(--radius-md);
  color: var(--color-text-secondary);
  text-decoration: none;
  font-size: var(--font-size-sm);
  transition: all var(--transition-base);
  position: relative;
}

.category-link::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 3px;
  background: var(--color-accent-gradient);
  border-radius: 0 var(--radius-sm) var(--radius-sm) 0;
  opacity: 0;
  transition: opacity var(--transition-base);
}

.category-link:hover {
  background: var(--color-bg-tertiary);
  color: var(--color-text-primary);
  transform: translateX(var(--spacing-sm));
}

.category-link.active {
  background: var(--color-bg-tertiary);
  color: var(--color-text-primary);
}

.category-link.active::before {
  opacity: 1;
}

.category-count {
  font-family: var(--font-family-mono);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
  background: var(--color-bg-secondary);
  padding: 2px 8px;
  border-radius: var(--radius-full);
}

.category-name {
  font-weight: var(--font-weight-medium);
}

.tags-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--spacing-sm);
}

.tag-item {
  display: inline-block;
  padding: 4px 12px;
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-full);
  font-size: var(--font-size-xs);
  color: var(--color-text-secondary);
  text-decoration: none;
  transition: all var(--transition-base);
}

.tag-item:hover {
  background: var(--color-bg-secondary);
  border-color: var(--color-accent-primary);
  color: var(--color-accent-primary);
  transform: translateY(-2px);
}

.sidebar-text {
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
  line-height: var(--line-height-relaxed);
  margin: 0;
}

/* Articles Content */
.articles-content {
  min-width: 0;
}

/* Filter Bar */
.filter-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: var(--spacing-lg) var(--spacing-xl);
  background: var(--color-bg-secondary);
  border-radius: var(--radius-lg);
  border: 1px solid var(--color-border);
  margin-bottom: var(--spacing-xl);
}

.filter-left {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
}

.filter-count {
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
}

.filter-right {
  display: flex;
  align-items: center;
}

.view-select {
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  color: var(--color-text-primary);
  padding: var(--spacing-sm) var(--spacing-md);
  border-radius: var(--radius-md);
  font-size: var(--font-size-sm);
  outline: none;
  cursor: pointer;
  transition: all var(--transition-base);
}

.view-select:hover {
  border-color: var(--color-border-hover);
}

.view-select:focus {
  border-color: var(--color-accent-primary);
}

/* Loading Skeleton */
.articles-loading {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-lg);
}

.skeleton-article {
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
  width: 80%;
  border-radius: var(--radius-sm);
}

.skeleton-text {
  height: 16px;
  width: 100%;
  border-radius: var(--radius-sm);
}

.skeleton-footer {
  height: 32px;
  width: 50%;
  border-radius: var(--radius-sm);
}

/* Articles Grid */
.articles-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
  gap: var(--spacing-lg);
}

.article-card {
  background: var(--color-bg-secondary);
  border-radius: var(--radius-xl);
  overflow: hidden;
  border: 1px solid var(--color-border);
  cursor: pointer;
  transition: all var(--transition-base);
  position: relative;
}

.article-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 1px;
  background: var(--color-accent-gradient);
  opacity: 0;
  transition: opacity var(--transition-base);
}

.article-card:hover {
  transform: translateY(-4px);
  border-color: var(--color-border-hover);
  box-shadow: var(--shadow-lg);
}

.article-card:hover::before {
  opacity: 1;
}

.article-image {
  position: relative;
  height: 200px;
  overflow: hidden;
  background: var(--color-bg-tertiary);
}

.article-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform var(--transition-slow);
}

.article-card:hover .article-image img {
  transform: scale(1.05);
}

.article-overlay {
  position: absolute;
  inset: 0;
  background: linear-gradient(to top, rgba(10, 10, 10, 0.8), transparent);
  display: flex;
  align-items: center;
  justify-content: center;
  opacity: 0;
  transition: opacity var(--transition-base);
}

.article-card:hover .article-overlay {
  opacity: 1;
}

.read-btn {
  padding: var(--spacing-sm) var(--spacing-lg);
  background: var(--color-accent-gradient);
  color: white;
  border-radius: var(--radius-full);
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  transform: translateY(20px);
  transition: transform var(--transition-base);
}

.article-card:hover .read-btn {
  transform: translateY(0);
}

.category-badge {
  position: absolute;
  top: var(--spacing-md);
  right: var(--spacing-md);
  padding: 4px 12px;
  background: var(--color-accent-gradient);
  color: white;
  border-radius: var(--radius-full);
  font-size: var(--font-size-xs);
  font-weight: var(--font-weight-medium);
  box-shadow: var(--shadow-md);
}

.article-content {
  padding: var(--spacing-lg);
}

.article-title {
  font-size: var(--font-size-lg);
  font-weight: var(--font-weight-semibold);
  margin: 0 0 var(--spacing-sm) 0;
  line-height: var(--line-height-tight);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  transition: color var(--transition-base);
}

.article-card:hover .article-title {
  color: var(--color-accent-primary);
}

.article-summary {
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
  line-height: var(--line-height-relaxed);
  margin: 0 0 var(--spacing-md) 0;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.article-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-top: var(--spacing-md);
  border-top: 1px solid var(--color-border);
}

.author-info {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
}

.author-avatar {
  background: var(--color-accent-gradient);
}

.author-name {
  font-size: var(--font-size-sm);
  color: var(--color-text-secondary);
  font-weight: var(--font-weight-medium);
}

.meta-items {
  display: flex;
  gap: var(--spacing-md);
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

/* List View */
.articles-list {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-md);
}

.article-card-list {
  flex-direction: row;
  align-items: center;
  padding: 0;
}

.article-card-list .article-image {
  width: 200px;
  height: 100%;
  border-radius: var(--radius-md) 0 0 var(--radius-md);
}

.article-card-list .article-content {
  padding: var(--spacing-lg);
  flex: 1;
}

.article-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--spacing-md);
  margin-bottom: var(--spacing-sm);
}

.article-card-list .article-title {
  margin: 0;
  -webkit-line-clamp: 1;
}

/* Empty State */
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: var(--spacing-3xl);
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
  margin: 0 0 var(--spacing-lg) 0;
  max-width: 400px;
}

/* Pagination */
.pagination-wrapper {
  display: flex;
  justify-content: center;
  margin-top: var(--spacing-xl);
}

.pagination-wrapper :deep(.el-pagination) {
  --el-pagination-bg-color: var(--color-bg-secondary);
  --el-pagination-button-bg-color: var(--color-bg-tertiary);
  --el-pagination-button-color: var(--color-text-secondary);
  --el-pagination-button-disabled-bg-color: var(--color-bg-secondary);
  --el-pagination-button-disabled-color: var(--color-text-muted);
  --el-pagination-hover-color: var(--color-accent-primary);
  --el-pagination-hover-text-color: white;
  --el-pagination-bg-color: transparent;
}

.pagination-wrapper :deep(.el-pager li.is-active) {
  background: var(--color-accent-gradient);
  color: white;
}

.pagination-wrapper :deep(.el-pagination button:not(.is-disabled):hover) {
  color: var(--color-accent-primary);
}

/* ============================================
   Responsive Design
   ============================================ */
@media (max-width: 1024px) {
  .articles-main {
    grid-template-columns: 240px 1fr;
  }

  .articles-grid {
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  }

  .skeleton-article {
    flex-direction: column;
  }

  .skeleton-image {
    width: 100%;
    height: 160px;
  }
}

@media (max-width: 768px) {
  .hero-section {
    margin: var(--spacing-lg) var(--spacing-md);
    padding: var(--spacing-2xl) var(--spacing-lg);
  }

  .hero-title {
    font-size: var(--font-size-3xl);
  }

  .hero-subtitle {
    font-size: var(--font-size-base);
  }

  .articles-main {
    grid-template-columns: 1fr;
  }

  .sidebar-left {
    position: static;
  }

  .articles-grid {
    grid-template-columns: 1fr;
  }

  .articles-loading {
    display: none;
  }

  .filter-bar {
    flex-direction: column;
    gap: var(--spacing-md);
    align-items: flex-start;
  }

  .filter-right {
    width: 100%;
  }

  .view-select {
    width: 100%;
  }
}

@media (max-width: 480px) {
  .articles-page {
    margin: 0;
  }

  .hero-section {
    padding: var(--spacing-xl) var(--spacing-md);
  }

  .articles-main {
    margin: 0 var(--spacing-md);
    gap: var(--spacing-md);
  }

  .sidebar-section {
    margin-bottom: var(--spacing-lg);
  }

  .articles-grid {
    gap: var(--spacing-md);
  }

  .article-image {
    height: 160px;
  }

  .article-card-list {
    flex-direction: column;
  }

  .article-card-list .article-image {
    width: 100%;
    height: 160px;
    border-radius: var(--radius-md) 0 0 0;
  }

  .article-card-list .article-content {
    padding: var(--spacing-md);
  }
}
</style>
