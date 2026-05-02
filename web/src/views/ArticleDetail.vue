<template>
  <div class="article-detail-page" v-if="article">
    <!-- Reading Progress Bar -->
    <div class="reading-progress">
      <div class="progress-bar" :style="{ width: progress + '%' }"></div>
    </div>

    <!-- Back Button -->
    <div class="back-button-wrapper">
      <button class="btn btn-ghost" @click="$router.back()">
        <el-icon><ArrowLeft /></el-icon>
        <span>返回文章列表</span>
      </button>
    </div>

    <!-- Article Header -->
    <div class="article-hero">
      <div class="hero-background" v-if="article.cover_image">
        <img :src="article.cover_image" :alt="article.title" loading="lazy" />
        <div class="hero-overlay"></div>
      </div>
      <div class="hero-content">
        <div class="article-breadcrumb">
          <a href="/articles" class="breadcrumb-link">
            <el-icon><Document /></el-icon>
            <span>文章列表</span>
          </a>
          <span class="breadcrumb-separator">/</span>
          <span class="breadcrumb-current">文章详情</span>
        </div>
        <h1 class="article-title">{{ article.title }}</h1>
        <div class="article-meta">
          <div class="author-section">
            <el-avatar :size="48" :icon="UserFilled" class="author-avatar" />
            <div class="author-info">
              <span class="author-name">{{ article.user?.username }}</span>
              <span class="publish-date">{{ formatDate(article.created_at) }}</span>
            </div>
          </div>
          <div class="article-stats">
            <span class="stat-item">
              <el-icon><View /></el-icon>
              {{ article.view_count || 0 }} 阅读
            </span>
            <el-tag
              v-if="article.category"
              :type="'success'"
              effect="dark"
              class="category-tag"
            >
              {{ article.category }}
            </el-tag>
          </div>
        </div>
      </div>
    </div>

    <!-- Article Content -->
    <div class="article-container">
      <div class="content-wrapper">
        <article class="article-body">
          <div class="article-summary" v-if="article.summary">
            <div class="summary-box">
              <el-icon class="summary-icon"><InfoFilled /></el-icon>
              <p class="summary-text">{{ article.summary }}</p>
            </div>
          </div>
          <div class="markdown-content" v-html="renderedContent"></div>

          <!-- Article Tags -->
          <div class="article-tags" v-if="article.tags?.length">
            <div class="tags-header">
              <el-icon><CollectionTag /></el-icon>
              <span class="tags-title">文章标签</span>
            </div>
            <div class="tags-list">
              <a
                v-for="tag in article.tags"
                :key="tag.name"
                href="#"
                class="tag-link"
                @click.prevent="searchTag(tag.name)"
              >
                #{{ tag.name }}
              </a>
            </div>
          </div>

          <!-- Article Actions -->
          <div class="article-actions" v-if="isOwner">
            <button class="action-btn" @click="handleEdit">
              <el-icon><Edit /></el-icon>
              <span>编辑文章</span>
            </button>
            <button class="action-btn action-btn-danger" @click="handleDelete">
              <el-icon><Delete /></el-icon>
              <span>删除文章</span>
            </button>
          </div>
        </article>

        <!-- Table of Contents -->
        <aside class="toc-sidebar" v-if="headings.length">
          <div class="toc-header">
            <el-icon><List /></el-icon>
            <span>目录</span>
          </div>
          <nav class="toc-list">
            <a
              v-for="heading in headings"
              :key="heading.id"
              :href="`#${heading.id}`"
              class="toc-link"
              :class="{ active: activeHeading === heading.id }"
              :data-level="heading.level"
            >
              {{ heading.text }}
            </a>
          </nav>
        </aside>
      </div>
    </div>
  </div>

  <!-- Loading State -->
  <div v-else class="loading-container">
    <div class="loading-content">
      <div class="loading-spinner"></div>
      <p>加载文章中...</p>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  UserFilled, View, Edit, Delete, CollectionTag, ArrowLeft,
  InfoFilled, List
} from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { marked } from 'marked'
import hljs from 'highlight.js'
import 'highlight.js/styles/github-dark.css'
import request from '../utils/request'
import { useUserStore } from '../stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const article = ref(null)
const headings = ref([])
const activeHeading = ref(null)
const progress = ref(0)

const isOwner = computed(() => {
  return userStore.userInfo?.id === article.value?.user_id
})

const renderedContent = computed(() => {
  if (!article.value?.content) return ''
  return marked(article.value.content)
})

marked.setOptions({
  highlight: function(code, lang) {
    if (lang && hljs.getLanguage(lang)) {
      return hljs.highlight(code, { language: lang }).value
    }
    return hljs.highlightAuto(code).value
  },
  headerIds: true,
  breaks: true
})

const fetchArticle = async () => {
  try {
    const data = await request.get(`/articles/${route.params.id}`)
    article.value = data
    nextTick(() => {
      extractHeadings()
    })
  } catch (error) {
    console.error(error)
    ElMessage.error('文章不存在')
    router.push('/articles')
  }
}

const extractHeadings = () => {
  const content = document.querySelector('.markdown-content')
  if (!content) return

  const hElements = content.querySelectorAll('h1, h2, h3')
  headings.value = Array.from(hElements).map((el, index) => {
    const id = `heading-${index}`
    el.id = id
    return {
      id,
      level: parseInt(el.tagName[1]),
      text: el.textContent
    }
  })
}

const scrollToHeading = (id) => {
  const element = document.getElementById(id)
  if (element) {
    element.scrollIntoView({ behavior: 'smooth', block: 'start' })
    activeHeading.value = id
  }
}

const formatDate = (date) => {
  const d = new Date(date)
  return d.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: 'long',
    day: 'numeric'
  })
}

const searchTag = (tag) => {
  router.push(`/articles?tag=${encodeURIComponent(tag)}`)
}

const handleEdit = () => {
  router.push(`/edit/${article.value.id}`)
}

const handleDelete = () => {
  ElMessageBox.confirm(
    '确定要删除这篇文章吗？删除后无法恢复。',
    '删除确认',
    {
      confirmButtonText: '确定删除',
      cancelButtonText: '取消',
      type: 'warning',
      confirmButtonClass: 'el-button--danger'
    }
  ).then(async () => {
    try {
      await request.delete(`/articles/${article.value.id}`)
      ElMessage.success('删除成功')
      router.push('/articles')
    } catch (error) {
      console.error(error)
      ElMessage.error('删除失败')
    }
  })
}

// Reading progress
const updateProgress = () => {
  if (!article.value) return
  const scrollTop = window.scrollY
  const docHeight = document.documentElement.scrollHeight - window.innerHeight
  const scrollPercent = (scrollTop / docHeight) * 100
  progress.value = Math.min(scrollPercent, 100)
}

// Scroll spy
const scrollSpy = () => {
  if (!headings.value.length) return

  const headingsElements = headings.value.map(h => ({
    id: h.id,
    element: document.getElementById(h.id)
  })).filter(h => h.element)

  if (headingsElements.length === 0) return

  const scrollTop = window.scrollY + 100
  const docHeight = document.documentElement.scrollHeight

  for (let i = headingsElements.length - 1; i >= 0; i--) {
    const { id, element } = headingsElements[i]
    if (scrollTop >= element.offsetTop) {
      activeHeading.value = id
      break
    }
  }
}

onMounted(() => {
  fetchArticle()
  window.addEventListener('scroll', updateProgress)
  window.addEventListener('scroll', scrollSpy)
})

onUnmounted(() => {
  window.removeEventListener('scroll', updateProgress)
  window.removeEventListener('scroll', scrollSpy)
})
</script>

<style scoped>
.article-detail-page {
  width: 100%;
  max-width: var(--container-max-width);
  margin: 0 auto;
  padding: 0 var(--container-padding);
}

/* Reading Progress Bar */
.reading-progress {
  position: fixed;
  top: var(--header-height);
  left: 0;
  right: 0;
  height: 2px;
  background: var(--color-border);
  z-index: var(--z-fixed);
}

.progress-bar {
  height: 100%;
  background: var(--color-accent-gradient);
  transition: width var(--transition-base);
  box-shadow: var(--shadow-glow);
}

/* Back Button */
.back-button-wrapper {
  margin-top: var(--spacing-xl);
  margin-bottom: var(--spacing-lg);
}

.btn-ghost {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  padding: var(--spacing-sm) var(--spacing-md);
  background: transparent;
  color: var(--color-text-secondary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  font-size: var(--font-size-sm);
  cursor: pointer;
  transition: all var(--transition-base);
}

.btn-ghost:hover {
  border-color: var(--color-accent-primary);
  color: var(--color-accent-primary);
  transform: translateX(-4px);
}

/* Article Hero */
.article-hero {
  position: relative;
  margin: var(--spacing-xl) 0 var(--spacing-2xl);
  border-radius: var(--radius-xl);
  overflow: hidden;
  background: linear-gradient(135deg, rgba(0, 212, 255, 0.15) 0%, rgba(0, 102, 255, 0.15) 100%);
  border: 1px solid rgba(0, 212, 255, 0.2);
  min-height: 320px;
  display: flex;
  align-items: flex-end;
}

.hero-background {
  position: absolute;
  inset: 0;
}

.hero-background img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  opacity: 0.3;
}

.hero-overlay {
  position: absolute;
  inset: 0;
  background: linear-gradient(to bottom, rgba(10, 10, 10, 0.2), rgba(10, 10, 10, 0.9));
}

.hero-content {
  position: relative;
  z-index: 1;
  padding: var(--spacing-3xl) var(--spacing-2xl);
  width: 100%;
  color: white;
}

.article-breadcrumb {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  margin-bottom: var(--spacing-lg);
}

.breadcrumb-link {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  color: rgba(255, 255, 255, 0.7);
  text-decoration: none;
  font-size: var(--font-size-sm);
  transition: color var(--transition-base);
}

.breadcrumb-link:hover {
  color: white;
}

.breadcrumb-separator {
  color: rgba(255, 255, 255, 0.3);
  font-size: var(--font-size-sm);
}

.breadcrumb-current {
  color: rgba(255, 255, 255, 0.5);
  font-size: var(--font-size-sm);
}

.article-title {
  font-size: var(--font-size-4xl);
  font-weight: var(--font-weight-bold);
  margin: 0 0 var(--spacing-md) 0;
  line-height: var(--line-height-tight);
  letter-spacing: -0.5px;
  text-shadow: 0 2px 8px rgba(0, 0, 0, 0.3);
}

.article-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--spacing-md);
}

.author-section {
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
}

.author-avatar {
  background: var(--color-accent-gradient);
  border: 2px solid rgba(255, 255, 255, 0.2);
}

.author-info {
  display: flex;
  flex-direction: column;
  line-height: 1.3;
}

.author-name {
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-semibold);
  color: white;
}

.publish-date {
  font-size: var(--font-size-sm);
  color: rgba(255, 255, 255, 0.6);
}

.article-stats {
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
}

.stat-item {
  display: flex;
  align-items: center;
  gap: var(--spacing-xs);
  font-size: var(--font-size-sm);
  color: rgba(255, 255, 255, 0.8);
}

.category-tag {
  background: var(--color-accent-gradient);
  border: none;
  border-radius: var(--radius-full);
  padding: var(--spacing-xs) var(--spacing-md);
  font-size: var(--font-size-xs);
}

/* Article Container */
.article-container {
  display: grid;
  grid-template-columns: 1fr 280px;
  gap: var(--spacing-2xl);
  margin-bottom: var(--spacing-3xl);
}

.content-wrapper {
  display: grid;
  grid-template-columns: 1fr 260px;
  gap: var(--spacing-2xl);
  align-items: start;
}

.article-body {
  min-width: 0;
}

/* Article Summary */
.article-summary {
  margin-bottom: var(--spacing-2xl);
}

.summary-box {
  display: flex;
  align-items: flex-start;
  gap: var(--spacing-md);
  padding: var(--spacing-lg);
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  border-left: 3px solid var(--color-accent-primary);
}

.summary-icon {
  color: var(--color-accent-primary);
  font-size: var(--font-size-xl);
  flex-shrink: 0;
}

.summary-text {
  flex: 1;
  margin: 0;
  font-size: var(--font-size-base);
  color: var(--color-text-secondary);
  line-height: var(--line-height-relaxed);
}

/* Markdown Content */
.markdown-content {
  line-height: var(--line-height-relaxed);
  color: var(--color-text-secondary);
  font-size: 16px;
}

.markdown-content :deep(h1),
.markdown-content :deep(h2),
.markdown-content :deep(h3),
.markdown-content :deep(h4),
.markdown-content :deep(h5),
.markdown-content :deep(h6) {
  margin-top: var(--spacing-3xl);
  margin-bottom: var(--spacing-lg);
  color: var(--color-text-primary);
  font-weight: var(--font-weight-semibold);
  line-height: var(--line-height-tight);
  scroll-margin-top: calc(var(--header-height) + var(--spacing-xl));
}

.markdown-content :deep(h1) {
  font-size: var(--font-size-3xl);
  background: var(--color-accent-gradient);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.markdown-content :deep(h2) {
  font-size: var(--font-size-2xl);
  position: relative;
  padding-left: var(--spacing-md);
}

.markdown-content :deep(h2)::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 3px;
  background: var(--color-accent-gradient);
  border-radius: var(--radius-sm);
}

.markdown-content :deep(h3) {
  font-size: var(--font-size-xl);
}

.markdown-content :deep(p) {
  margin-bottom: var(--spacing-lg);
}

.markdown-content :deep(a) {
  color: var(--color-accent-primary);
  text-decoration: none;
  position: relative;
  transition: color var(--transition-fast);
}

.markdown-content :deep(a)::after {
  content: '';
  position: absolute;
  bottom: -2px;
  left: 0;
  width: 0;
  height: 1px;
  background: var(--color-accent-primary);
  transition: width var(--transition-base);
}

.markdown-content :deep(a:hover) {
  color: var(--color-accent-primary);
}

.markdown-content :deep(a:hover)::after {
  width: 100%;
}

.markdown-content :deep(code) {
  font-family: var(--font-family-mono);
  font-size: var(--font-size-sm);
  background: var(--color-bg-tertiary);
  padding: 2px var(--spacing-sm);
  border-radius: var(--radius-sm);
  color: var(--color-accent-primary);
}

.markdown-content :deep(pre) {
  background: var(--color-bg-tertiary);
  border-radius: var(--radius-lg);
  padding: var(--spacing-xl);
  overflow-x: auto;
  margin: var(--spacing-xl) 0;
  border: 1px solid var(--color-border);
  position: relative;
}

.markdown-content :deep(pre code) {
  background: transparent;
  padding: 0;
  color: var(--color-text-primary);
}

/* Copy code button */
.markdown-content :deep(pre) {
  position: relative;
}

.copy-code-btn {
  position: absolute;
  top: var(--spacing-md);
  right: var(--spacing-md);
  padding: var(--spacing-xs) var(--spacing-sm);
  background: var(--color-bg-secondary);
  border: 1px solid var(--color-border);
  color: var(--color-text-secondary);
  border-radius: var(--radius-sm);
  font-size: var(--font-size-xs);
  cursor: pointer;
  transition: all var(--transition-base);
  display: flex;
  align-items: center;
  gap: var(--spacing-xs);
}

.copy-code-btn:hover {
  background: var(--color-accent-primary);
  color: white;
  border-color: var(--color-accent-primary);
}

.markdown-content :deep(blockquote) {
  border-left: 4px solid var(--color-accent-primary);
  padding: var(--spacing-lg);
  margin: var(--spacing-xl) 0;
  background: var(--color-bg-tertiary);
  border-radius: 0 var(--radius-lg) var(--radius-lg) 0;
  color: var(--color-text-secondary);
}

.markdown-content :deep(ul),
.markdown-content :deep(ol) {
  margin-bottom: var(--spacing-lg);
  padding-left: var(--spacing-xl);
}

.markdown-content :deep(li) {
  margin-bottom: var(--spacing-sm);
}

.markdown-content :deep(img) {
  max-width: 100%;
  border-radius: var(--radius-lg);
  margin: var(--spacing-xl) 0;
  border: 1px solid var(--color-border);
}

.markdown-content :deep(hr) {
  border: none;
  height: 1px;
  background: linear-gradient(to right, transparent, var(--color-border), transparent);
  margin: var(--spacing-3xl) 0;
}

/* Article Tags */
.article-tags {
  margin-top: var(--spacing-3xl);
  padding-top: var(--spacing-2xl);
  border-top: 1px solid var(--color-border);
}

.tags-header {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  margin-bottom: var(--spacing-md);
}

.tags-header .el-icon {
  color: var(--color-text-muted);
}

.tags-title {
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

.tags-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--spacing-sm);
}

.tag-link {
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

.tag-link:hover {
  background: var(--color-accent-primary);
  color: white;
  border-color: var(--color-accent-primary);
  transform: translateY(-2px);
}

/* Article Actions */
.article-actions {
  display: flex;
  gap: var(--spacing-md);
  margin-top: var(--spacing-3xl);
  padding-top: var(--spacing-2xl);
  border-top: 1px solid var(--color-border);
}

.action-btn {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  padding: var(--spacing-md) var(--spacing-lg);
  background: var(--color-bg-tertiary);
  color: var(--color-text-primary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  cursor: pointer;
  transition: all var(--transition-base);
}

.action-btn:hover {
  background: var(--color-bg-secondary);
  border-color: var(--color-border-hover);
  transform: translateY(-2px);
  box-shadow: var(--shadow-md);
}

.action-btn-danger {
  color: var(--color-error);
  border-color: rgba(255, 68, 102, 0.3);
}

.action-btn-danger:hover {
  background: rgba(255, 68, 102, 0.1);
  border-color: var(--color-error);
}

/* Table of Contents */
.toc-sidebar {
  position: sticky;
  top: calc(var(--header-height) + var(--spacing-xl));
  max-height: calc(100vh - var(--header-height) - var(--spacing-3xl));
  overflow-y: auto;
}

.toc-header {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  margin-bottom: var(--spacing-md);
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
  padding-bottom: var(--spacing-sm);
  border-bottom: 1px solid var(--color-border);
}

.toc-list {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: var(--spacing-xs);
}

.toc-link {
  display: block;
  padding: var(--spacing-xs) 0;
  color: var(--color-text-secondary);
  text-decoration: none;
  font-size: var(--font-size-sm);
  font-family: var(--font-family-mono);
  transition: all var(--transition-base);
  border-left: 2px solid transparent;
  padding-left: var(--spacing-md);
}

.toc-link:hover {
  color: var(--color-accent-primary);
  border-left-color: var(--color-accent-primary);
  transform: translateX(4px);
}

.toc-link.active {
  color: var(--color-accent-primary);
  border-left-color: var(--color-accent-primary);
  background: rgba(0, 212, 255, 0.05);
}

.toc-link[data-level="3"] {
  padding-left: calc(var(--spacing-md) + var(--spacing-sm));
  font-size: var(--font-size-xs);
}

/* Loading State */
.loading-container {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 400px;
}

.loading-content {
  text-align: center;
  color: var(--color-text-secondary);
}

.loading-spinner {
  width: 40px;
  height: 40px;
  border: 3px solid var(--color-bg-tertiary);
  border-top-color: var(--color-accent-primary);
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin: 0 auto var(--spacing-lg);
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

/* ============================================
   Responsive Design
   ============================================ */
@media (max-width: 1200px) {
  .article-container {
    grid-template-columns: 1fr;
  }

  .content-wrapper {
    grid-template-columns: 1fr;
  }

  .toc-sidebar {
    position: static;
    max-height: none;
  }
}

@media (max-width: 768px) {
  .article-detail-page {
    padding: 0 var(--spacing-md);
  }

  .reading-progress {
    top: 0;
  }

  .hero-content {
    padding: var(--spacing-xl) var(--spacing-lg);
  }

  .article-title {
    font-size: var(--font-size-2xl);
  }

  .article-meta {
    flex-direction: column;
    align-items: flex-start;
  }

  .article-container {
    gap: var(--spacing-xl);
  }

  .content-wrapper {
    gap: var(--spacing-xl);
  }

  .article-body {
    padding-bottom: var(--spacing-xl);
  }

  .toc-header {
    font-size: var(--font-size-xs);
  }

  .toc-link {
    font-size: var(--font-size-xs);
    padding-left: var(--spacing-sm);
  }

  .toc-link[data-level="3"] {
    padding-left: calc(var(--spacing-sm) + var(--spacing-sm));
  }

  .article-actions {
    flex-direction: column;
  }

  .action-btn {
    width: 100%;
    justify-content: center;
  }
}
</style>
