<template>
  <div class="write-page">
    <!-- Header -->
    <header class="write-header">
      <div class="header-left">
        <button class="btn-back" @click="$router.back()">
          <el-icon><ArrowLeft /></el-icon>
          <span>返回</span>
        </button>
        <div class="header-divider"></div>
        <h1 class="page-title">{{ isEdit ? '编辑文章' : '创作文章' }}</h1>
      </div>
      <div class="header-right">
        <button class="btn btn-secondary" @click="handleSave('draft')" :disabled="saving && saveType === 'draft'">
          <el-icon><DocumentCopy /></el-icon>
          <span>保存草稿</span>
        </button>
        <button class="btn btn-primary" @click="handleSave('published')" :disabled="saving && saveType === 'published'">
          <el-icon><Check /></el-icon>
          <span>发布文章</span>
        </button>
      </div>
    </header>

    <!-- Main Content -->
    <div class="write-container">
      <!-- Left Sidebar: Meta Info -->
      <aside class="meta-sidebar">
        <div class="meta-card">
          <h3 class="meta-title">文章信息</h3>

          <div class="form-group">
            <label class="form-label">文章标题</label>
            <input
              v-model="form.title"
              type="text"
              placeholder="输入吸引人的标题..."
              maxlength="100"
              class="form-input"
            />
            <span class="char-count">{{ form.title.length }}/100</span>
          </div>

          <div class="form-group">
            <label class="form-label">文章摘要</label>
            <textarea
              v-model="form.summary"
              placeholder="输入文章摘要..."
              maxlength="200"
              class="form-textarea"
              rows="3"
            ></textarea>
            <span class="char-count">{{ form.summary.length }}/200</span>
          </div>

          <div class="form-group">
            <label class="form-label">分类</label>
            <select v-model="form.category" class="form-select">
              <option value="">选择分类</option>
              <option v-for="cat in categories" :key="cat" :value="cat">{{ cat }}</option>
            </select>
          </div>

          <div class="form-group">
            <label class="form-label">标签</label>
            <div class="tags-input-wrapper">
              <div class="tags-list">
                <span
                  v-for="(tag, index) in form.tags"
                  :key="index"
                  class="tag-item"
                >
                  #{{ tag }}
                  <button class="tag-remove" @click="removeTag(index)">
                    <el-icon><Close /></el-icon>
                  </button>
                </span>
              </div>
              <input
                v-model="tagInput"
                type="text"
                placeholder="添加标签，按回车"
                @keyup.enter.prevent="addTag"
                class="tag-input"
              />
            </div>
          </div>

          <div class="form-group">
            <label class="form-label">封面图片</label>
            <div class="cover-upload">
              <div v-if="form.cover_image" class="cover-preview">
                <img :src="form.cover_image" alt="封面" />
                <button class="cover-remove" @click="form.cover_image = ''">
                  <el-icon><Close /></el-icon>
                </button>
              </div>
              <div v-else class="cover-placeholder" @click="triggerCoverUpload">
                <el-icon><Plus /></el-icon>
                <span>上传封面</span>
              </div>
              <input
                ref="coverInput"
                type="file"
                accept="image/*"
                style="display: none"
                @change="handleCoverUpload"
              />
            </div>
          </div>

          <div class="form-group">
            <label class="form-label">状态</label>
            <div class="status-toggle">
              <button
                type="button"
                :class="['status-btn', { active: form.status === 'published' }]"
                @click="form.status = 'published'"
              >
                <span>已发布</span>
              </button>
              <button
                type="button"
                :class="['status-btn', { active: form.status === 'draft' }]"
                @click="form.status = 'draft'"
              >
                <span>草稿</span>
              </button>
            </div>
          </div>
        </div>
      </aside>

      <!-- Center: Editor -->
      <main class="editor-main">
        <div class="editor-container">
          <!-- Toolbar -->
          <div class="toolbar">
            <div class="toolbar-section">
              <button class="toolbar-btn" :class="{ active: editorMode === 'edit' }" @click="editorMode = 'edit'">
                <el-icon><EditPen /></el-icon>
                <span>编辑</span>
              </button>
              <button class="toolbar-btn" :class="{ active: editorMode === 'preview' }" @click="editorMode = 'preview'">
                <el-icon><View /></el-icon>
                <span>预览</span>
              </button>
            </div>
            <div class="toolbar-section toolbar-actions">
              <button class="toolbar-btn" @click="insertMarkdown('**粗体**')">
                <span style="font-weight: bold;">B</span>
              </button>
              <button class="toolbar-btn" @click="insertMarkdown('*斜体*')">
                <span style="font-style: italic;">I</span>
              </button>
              <button class="toolbar-btn" @click="insertMarkdown('## 标题')">
                <span>H</span>
              </button>
              <button class="toolbar-btn" @click="insertMarkdown('- 列表项')">
                <span>•</span>
              </button>
              <button class="toolbar-btn" @click="insertMarkdown('```\n代码块\n```')">
                <span>&lt;/&gt;</span>
              </button>
              <button class="toolbar-btn" @click="insertMarkdown('> 引用')">
                <span>❝</span>
              </button>
            </div>
          </div>

          <!-- Editor Area -->
          <div class="editor-wrapper">
            <!-- Edit Mode -->
            <div v-if="editorMode === 'edit'" class="editor-mode">
              <textarea
                ref="editorRef"
                v-model="form.content"
                class="editor-textarea"
                placeholder="开始写作..."
                @input="handleInput"
                spellcheck="false"
              ></textarea>
            </div>

            <!-- Preview Mode -->
            <div v-else class="preview-mode">
              <div v-if="!form.content" class="empty-editor">
                <el-icon :size="48" class="empty-icon"><EditPen /></el-icon>
                <p>开始写作...</p>
              </div>
              <div v-else class="preview-content" v-html="renderedContent"></div>
            </div>
          </div>
        </div>

        <!-- Word Count -->
        <div class="word-count">
          <span class="word-count-text">{{ wordCount }} 字</span>
          <span class="word-count-divider">|</span>
          <span class="word-count-text">{{ characterCount }} 字符</span>
          <span class="word-count-divider">|</span>
          <span class="word-count-text">{{ readingTime }} 分钟阅读</span>
        </div>
      </main>

      <!-- Right Sidebar: AI Assistant -->
      <aside class="ai-sidebar">
        <div class="ai-card">
          <div class="ai-header">
            <el-icon class="ai-icon"><MagicStick /></el-icon>
            <span>AI 写作助手</span>
            <button class="ai-toggle" @click="aiExpanded = !aiExpanded">
              <el-icon><ArrowDown /></el-icon>
            </button>
          </div>

          <div v-show="aiExpanded" class="ai-content">
            <!-- AI Suggestions -->
            <div class="ai-section">
              <h4 class="ai-section-title">写作建议</h4>
              <div class="suggestions-list">
                <button
                  v-for="(suggestion, index) in aiSuggestions"
                  :key="index"
                  class="suggestion-btn"
                  @click="applySuggestion(suggestion)"
                >
                  <el-icon><Lightbulb /></el-icon>
                  <span>{{ suggestion }}</span>
                </button>
              </div>
            </div>

            <!-- Quick Prompts -->
            <div class="ai-section">
              <h4 class="ai-section-title">快捷指令</h4>
              <div class="prompts-list">
                <button
                  v-for="(prompt, index) in quickPrompts"
                  :key="index"
                  class="prompt-btn"
                  @click="usePrompt(prompt)"
                >
                  <el-icon><Promotion /></el-icon>
                  <span>{{ prompt }}</span>
                </button>
              </div>
            </div>

            <!-- Chat Interface -->
            <div class="ai-section">
              <h4 class="ai-section-title">AI 聊天</h4>
              <div class="chat-messages">
                <div v-for="(msg, index) in chatMessages" :key="index" :class="['chat-msg', msg.role]">
                  <div class="chat-msg-avatar">
                    <el-icon :size="16">
                      <UserFilled v-if="msg.role === 'user'" />
                      <MagicStick v-else />
                    </el-icon>
                  </div>
                  <div class="chat-msg-content">
                    <p>{{ msg.content }}</p>
                  </div>
                </div>
                <div v-if="aiChatLoading" class="chat-msg assistant">
                  <div class="chat-msg-avatar">
                    <el-icon :size="16"><MagicStick /></el-icon>
                  </div>
                  <div class="chat-msg-content">
                    <div class="thinking-dots">
                      <span class="dot"></span>
                      <span class="dot"></span>
                      <span class="dot"></span>
                    </div>
                  </div>
                </div>
              </div>
              <div class="chat-input">
                <input
                  v-model="aiChatInput"
                  type="text"
                  placeholder="与 AI 互动写作..."
                  @keyup.enter="sendAiMessage"
                />
                <button class="send-btn" @click="sendAiMessage">
                  <el-icon><Promotion /></el-icon>
                </button>
              </div>
            </div>
          </div>
        </div>
      </aside>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeft, Check, DocumentCopy, Close, Plus, MagicStick,
  UserFilled, EditPen, View, Lightbulb, Promotion, ArrowDown
} from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { marked } from 'marked'
import hljs from 'highlight.js'
import 'highlight.js/styles/github-dark.css'
import request from '../utils/request'

const route = useRoute()
const router = useRouter()

const isEdit = computed(() => !!route.params.id)
const editorRef = ref(null)
const editorMode = ref('edit')
const aiExpanded = ref(true)
const saving = ref(false)
const saveType = ref('draft')

const form = ref({
  title: '',
  summary: '',
  content: '',
  category: '',
  tags: [],
  cover_image: '',
  status: 'draft'
})

const tagInput = ref('')
const chatMessages = ref([])
const aiChatInput = ref('')
const aiChatLoading = ref(false)
const aiExpanded = ref(true)
const saving = ref(false)

const categories = ref(['后端', '前端', '人工智能', 'DevOps', '架构设计', '数据库', '网络'])

const aiSuggestions = ref([
  '优化文章结构',
  '增加标题吸引力',
  '提炼核心观点',
  '润色语言表达'
])

const quickPrompts = ref([
  '帮我优化这段文字',
  '生成文章大纲',
  '提炼文章摘要',
  '添加更多例子'
])

const renderedContent = computed(() => {
  if (!form.value.content) return ''
  return marked(form.value.content)
})

const wordCount = computed(() => {
  if (!form.value.content) return 0
  return form.value.content.replace(/\s/g, '').length
})

const characterCount = computed(() => {
  if (!form.value.content) return 0
  return form.value.content.length
})

const readingTime = computed(() => {
  if (!form.value.content) return 0
  const words = form.value.content.replace(/\s/g, '').length
  return Math.ceil(words / 400) // 按每分钟 400 字计算
})

const fetchArticle = async () => {
  if (!isEdit.value) return

  try {
    const data = await request.get(`/articles/${route.params.id}`)
    form.value = {
      title: data.title,
      summary: data.summary || '',
      content: data.content,
      category: data.category || '',
      tags: data.tags || [],
      cover_image: data.cover_image || '',
      status: data.status
    }
    chatMessages.value = [
      { role: 'assistant', content: `这是${data.title}的编辑器。你可以修改内容、调整分类、添加标签。` }
    ]
  } catch (error) {
    console.error(error)
    ElMessage.error('加载文章失败')
  }
}

const handleSave = async (type) => {
  saveType.value = type
  saving.value = true

  try {
    const data = {
      ...form.value,
      status: type
    }

    if (isEdit.value) {
      await request.put(`/articles/${route.params.id}`, data)
      ElMessage.success('保存成功')
    } else {
      const result = await request.post('/articles', data)
      ElMessage.success('创建成功')
      router.push(`/articles/${result.id}`)
    }
  } catch (error) {
    console.error(error)
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

const insertMarkdown = (text) => {
  const textarea = editorRef.value
  const start = textarea.selectionStart
  const end = textarea.selectionEnd
  const before = form.value.content.substring(0, start)
  const after = form.value.content.substring(end)
  form.value.content = before + text + after
  nextTick(() => {
    textarea.focus()
    textarea.setSelectionRange(start + text.length, start + text.length)
  })
}

const addTag = () => {
  if (tagInput.value && !form.value.tags.includes(tagInput.value)) {
    form.value.tags.push(tagInput.value)
    tagInput.value = ''
  }
}

const removeTag = (index) => {
  form.value.tags.splice(index, 1)
}

const sendAiMessage = async () => {
  if (!aiChatInput.value.trim()) return

  chatMessages.value.push({
    role: 'user',
    content: aiChatInput.value
  })

  aiChatLoading.value = true
  aiChatInput.value = ''

  try {
    const response = await request.post('/ai/suggestions', {
      prompt: aiChatInput.value
    })

    chatMessages.value.push({
      role: 'assistant',
      content: response.suggestion
    })
  } catch (error) {
    chatMessages.value.push({
      role: 'assistant',
      content: '抱歉，我暂时无法回答。请稍后再试。'
    })
  } finally {
    aiChatLoading.value = false
  }
}

const applySuggestion = (suggestion) => {
  form.value.content += '\n\n' + suggestion
  nextTick(() => {
    if (editorRef.value) {
      editorRef.value.focus()
      editorRef.value.scrollTop = editorRef.value.scrollHeight
    }
  })
}

const usePrompt = (prompt) => {
  aiChatInput.value = prompt
}

const triggerCoverUpload = () => {
  coverInput.value.click()
}

const handleCoverUpload = (event) => {
  const file = event.target.files[0]
  if (!file) return

  if (file.size > 2 * 1024 * 1024) {
    ElMessage.error('图片大小不能超过 2MB')
    return
  }

  const reader = new FileReader()
  reader.onload = (e) => {
    form.value.cover_image = e.target.result
  }
  reader.readAsDataURL(file)
  event.target.value = ''
}

const handleInput = () => {
  // Can add auto-save logic here
}

onMounted(() => {
  if (isEdit.value) {
    fetchArticle()
  }
})
</script>

<style scoped>
.write-page {
  width: 100%;
  height: calc(100vh - var(--header-height));
  display: flex;
  flex-direction: column;
}

/* Header */
.write-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--spacing-lg) var(--container-padding);
  background: var(--color-bg-secondary);
  border-bottom: 1px solid var(--color-border);
}

.header-left {
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
}

.btn-back {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  padding: var(--spacing-sm) var(--spacing-md);
  background: transparent;
  color: var(--color-text-secondary);
  border: none;
  border-radius: var(--radius-md);
  font-size: var(--font-size-sm);
  cursor: pointer;
  transition: all var(--transition-base);
}

.btn-back:hover {
  background: var(--color-bg-tertiary);
  color: var(--color-text-primary);
}

.header-divider {
  width: 1px;
  height: 24px;
  background: var(--color-border);
}

.page-title {
  font-size: var(--font-size-xl);
  font-weight: var(--font-weight-bold);
  margin: 0;
  color: var(--color-text-primary);
}

.header-right {
  display: flex;
  gap: var(--spacing-md);
}

/* Main Content */
.write-container {
  flex: 1;
  display: grid;
  grid-template-columns: 320px 1fr 320px;
  gap: var(--spacing-lg);
  padding: var(--spacing-xl) var(--container-padding);
  overflow: hidden;
}

/* Meta Sidebar */
.meta-sidebar {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-md);
}

.meta-card {
  background: var(--color-bg-secondary);
  border-radius: var(--radius-xl);
  padding: var(--spacing-xl);
  border: 1px solid var(--color-border);
}

.meta-title {
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-semibold);
  margin: 0 0 var(--spacing-lg) 0;
  color: var(--color-text-primary);
}

/* Form Elements */
.form-group {
  margin-bottom: var(--spacing-lg);
}

.form-label {
  display: block;
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  color: var(--color-text-secondary);
  margin-bottom: var(--spacing-sm);
}

.form-input,
.form-textarea,
.form-select {
  width: 100%;
  padding: var(--spacing-sm) var(--spacing-md);
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  color: var(--color-text-primary);
  font-size: var(--font-size-base);
  font-family: var(--font-family-sans);
  outline: none;
  transition: all var(--transition-base);
}

.form-input:focus,
.form-textarea:focus,
.form-select:focus {
  border-color: var(--color-accent-primary);
  box-shadow: var(--shadow-glow);
}

.form-textarea {
  resize: vertical;
  min-height: 100px;
}

.char-count {
  display: block;
  text-align: right;
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
  margin-top: var(--spacing-xs);
}

/* Tags Input */
.tags-input-wrapper {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-sm);
}

.tags-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--spacing-sm);
}

.tag-item {
  display: inline-flex;
  align-items: center;
  gap: var(--spacing-sm);
  padding: var(--spacing-xs) var(--spacing-md);
  background: var(--color-accent-gradient);
  color: white;
  border-radius: var(--radius-full);
  font-size: var(--font-size-xs);
  font-weight: var(--font-weight-medium);
}

.tag-remove {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 16px;
  background: rgba(255, 255, 255, 0.2);
  border: none;
  border-radius: 50%;
  color: white;
  cursor: pointer;
  transition: all var(--transition-base);
}

.tag-remove:hover {
  background: rgba(255, 255, 255, 0.3);
}

.tag-input {
  width: 100%;
  padding: var(--spacing-sm) var(--spacing-md);
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  color: var(--color-text-primary);
  font-size: var(--font-size-base);
  outline: none;
  transition: all var(--transition-base);
}

.tag-input:focus {
  border-color: var(--color-accent-primary);
}

/* Cover Upload */
.cover-upload {
  position: relative;
}

.cover-preview {
  position: relative;
  width: 100%;
  height: 200px;
  border-radius: var(--radius-lg);
  overflow: hidden;
  border: 2px dashed var(--color-border);
}

.cover-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.cover-remove {
  position: absolute;
  top: var(--spacing-sm);
  right: var(--spacing-sm);
  width: 28px;
  height: 28px;
  background: rgba(0, 0, 0, 0.6);
  border: none;
  border-radius: var(--radius-full);
  color: white;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all var(--transition-base);
}

.cover-remove:hover {
  background: var(--color-error);
}

.cover-placeholder {
  width: 100%;
  height: 200px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--spacing-sm);
  background: var(--color-bg-tertiary);
  border: 2px dashed var(--color-border);
  border-radius: var(--radius-lg);
  cursor: pointer;
  color: var(--color-text-secondary);
  transition: all var(--transition-base);
}

.cover-placeholder:hover {
  border-color: var(--color-accent-primary);
  color: var(--color-accent-primary);
}

.cover-placeholder .el-icon {
  font-size: 32px;
}

/* Status Toggle */
.status-toggle {
  display: flex;
  gap: var(--spacing-sm);
}

.status-btn {
  flex: 1;
  padding: var(--spacing-sm);
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  color: var(--color-text-secondary);
  font-size: var(--font-size-sm);
  cursor: pointer;
  transition: all var(--transition-base);
}

.status-btn.active {
  background: var(--color-accent-gradient);
  color: white;
  border-color: transparent;
}

/* Editor Main */
.editor-main {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-md);
}

.editor-container {
  flex: 1;
  background: var(--color-bg-secondary);
  border-radius: var(--radius-xl);
  border: 1px solid var(--color-border);
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

/* Toolbar */
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--spacing-md);
  background: var(--color-bg-tertiary);
  border-bottom: 1px solid var(--color-border);
}

.toolbar-section {
  display: flex;
  gap: var(--spacing-sm);
}

.toolbar-btn {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  padding: var(--spacing-sm) var(--spacing-md);
  background: transparent;
  color: var(--color-text-secondary);
  border: 1px solid transparent;
  border-radius: var(--radius-md);
  font-size: var(--font-size-sm);
  cursor: pointer;
  transition: all var(--transition-base);
}

.toolbar-btn:hover {
  background: var(--color-bg-secondary);
  color: var(--color-text-primary);
}

.toolbar-btn.active {
  background: var(--color-accent-gradient);
  color: white;
}

.toolbar-actions {
  display: flex;
  gap: var(--spacing-xs);
}

/* Editor Wrapper */
.editor-wrapper {
  flex: 1;
  overflow: hidden;
}

.editor-mode,
.preview-mode {
  height: 100%;
  overflow-y: auto;
}

.editor-textarea {
  width: 100%;
  height: 100%;
  padding: var(--spacing-xl);
  background: var(--color-bg-secondary);
  color: var(--color-text-secondary);
  font-size: var(--font-size-base);
  font-family: var(--font-family-sans);
  line-height: var(--line-height-relaxed);
  border: none;
  outline: none;
  resize: none;
}

.editor-textarea::placeholder {
  color: var(--color-text-muted);
}

/* Preview */
.preview-content {
  padding: var(--spacing-xl);
  color: var(--color-text-secondary);
}

.preview-content :deep(h1),
.preview-content :deep(h2),
.preview-content :deep(h3) {
  color: var(--color-text-primary);
  margin-top: var(--spacing-2xl);
  margin-bottom: var(--spacing-lg);
}

.preview-content :deep(code) {
  background: var(--color-bg-tertiary);
  padding: 2px var(--spacing-sm);
  border-radius: var(--radius-sm);
  font-family: var(--font-family-mono);
  font-size: var(--font-size-sm);
}

.preview-content :deep(pre) {
  background: var(--color-bg-tertiary);
  padding: var(--spacing-lg);
  border-radius: var(--radius-md);
  overflow-x: auto;
}

/* Empty State */
.empty-editor {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  gap: var(--spacing-md);
  color: var(--color-text-muted);
}

.empty-icon {
  opacity: 0.3;
}

/* Word Count */
.word-count {
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
  padding: var(--spacing-md);
  background: var(--color-bg-tertiary);
  border-radius: var(--radius-lg);
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
}

.word-count-divider {
  opacity: 0.3;
}

/* AI Sidebar */
.ai-sidebar {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-md);
}

.ai-card {
  background: var(--color-bg-secondary);
  border-radius: var(--radius-xl);
  padding: var(--spacing-xl);
  border: 1px solid var(--color-border);
  max-height: calc(100vh - var(--header-height) - var(--spacing-3xl));
  overflow: hidden;
}

.ai-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--spacing-md);
  margin-bottom: var(--spacing-xl);
  padding-bottom: var(--spacing-lg);
  border-bottom: 1px solid var(--color-border);
}

.ai-icon {
  color: var(--color-accent-primary);
  font-size: var(--font-size-lg);
}

.ai-header span {
  font-size: var(--font-size-base);
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-primary);
}

.ai-toggle {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  background: transparent;
  border: none;
  border-radius: var(--radius-md);
  color: var(--color-text-secondary);
  cursor: pointer;
  transition: all var(--transition-base);
}

.ai-toggle:hover {
  background: var(--color-bg-tertiary);
  color: var(--color-text-primary);
}

.ai-content {
  overflow-y: auto;
  max-height: calc(100% - 60px);
}

.ai-section {
  margin-bottom: var(--spacing-xl);
}

.ai-section-title {
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-semibold);
  margin: 0 0 var(--spacing-md) 0;
  color: var(--color-text-primary);
}

/* Suggestions */
.suggestions-list,
.prompts-list {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-sm);
}

.suggestion-btn,
.prompt-btn {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  padding: var(--spacing-sm) var(--spacing-md);
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  color: var(--color-text-secondary);
  font-size: var(--font-size-sm);
  text-align: left;
  cursor: pointer;
  transition: all var(--transition-base);
}

.suggestion-btn:hover,
.prompt-btn:hover {
  background: var(--color-accent-gradient);
  color: white;
  border-color: transparent;
  transform: translateX(4px);
}

/* Chat */
.chat-messages {
  display: flex;
  flex-direction: column;
  gap: var(--spacing-md);
  max-height: 300px;
  overflow-y: auto;
  margin-bottom: var(--spacing-md);
}

.chat-msg {
  display: flex;
  gap: var(--spacing-sm);
}

.chat-msg.user {
  flex-direction: row-reverse;
}

.chat-msg-avatar {
  width: 32px;
  height: 32px;
  background: var(--color-bg-tertiary);
  border-radius: var(--radius-full);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.chat-msg-content {
  flex: 1;
  background: var(--color-bg-tertiary);
  padding: var(--spacing-sm) var(--spacing-md);
  border-radius: var(--radius-lg);
  border-top-left-radius: 0;
}

.chat-msg.user .chat-msg-content {
  background: var(--color-accent-gradient);
  color: white;
  border-radius: var(--radius-lg);
  border-top-right-radius: 0;
}

.chat-msg-content p {
  margin: 0;
  font-size: var(--font-size-sm);
  line-height: var(--line-height-relaxed);
}

.thinking-dots {
  display: flex;
  gap: var(--spacing-xs);
}

.thinking-dots .dot {
  width: 4px;
  height: 4px;
  background: var(--color-text-muted);
  border-radius: 50%;
  animation: thinking 1.4s infinite ease-in-out;
}

.thinking-dots .dot:nth-child(1) {
  animation-delay: 0s;
}

.thinking-dots .dot:nth-child(2) {
  animation-delay: 0.2s;
}

.thinking-dots .dot:nth-child(3) {
  animation-delay: 0.4s;
}

@keyframes thinking {
  0%, 80%, 100% {
    transform: scale(0.8);
    opacity: 0.5;
  }
  40% {
    transform: scale(1);
    opacity: 1;
  }
}

.chat-input {
  display: flex;
  gap: var(--spacing-sm);
}

.chat-input input {
  flex: 1;
  padding: var(--spacing-sm) var(--spacing-md);
  background: var(--color-bg-tertiary);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  color: var(--color-text-primary);
  font-size: var(--font-size-sm);
  outline: none;
}

.chat-input input:focus {
  border-color: var(--color-accent-primary);
}

.send-btn {
  width: 36px;
  height: 36px;
  background: var(--color-accent-gradient);
  border: none;
  border-radius: var(--radius-md);
  color: white;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all var(--transition-base);
}

.send-btn:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-glow);
}

/* ============================================
   Responsive Design
   ============================================ */
@media (max-width: 1200px) {
  .write-container {
    grid-template-columns: 280px 1fr;
  }

  .ai-sidebar {
    display: none;
  }
}

@media (max-width: 768px) {
  .write-header {
    padding: var(--spacing-md) var(--spacing-md);
  }

  .write-container {
    grid-template-columns: 1fr;
    padding: var(--spacing-md);
  }

  .meta-sidebar,
  .ai-sidebar {
    display: none;
  }

  .page-title {
    font-size: var(--font-size-lg);
  }

  .toolbar-actions {
    display: none;
  }
}
</style>
