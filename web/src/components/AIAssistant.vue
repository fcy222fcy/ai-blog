<template>
  <el-dialog
    v-model="dialogVisible"
    title="AI 写作助手"
    width="800px"
    destroy-on-close
  >
    <el-tabs v-model="activeTab">
      <!-- 生成文章 -->
      <el-tab-pane label="生成文章" name="generate">
        <el-form :model="generateForm" label-position="top">
          <el-form-item label="主题">
            <el-input
              v-model="generateForm.topic"
              placeholder="请输入文章主题"
            />
          </el-form-item>
          <el-form-item label="关键词（用逗号分隔）">
            <el-input
              v-model="keywordsInput"
              placeholder="例如：人工智能, 未来, 科技"
            />
          </el-form-item>
          <el-form-item label="语气风格">
            <el-select v-model="generateForm.tone" style="width: 100%">
              <el-option label="专业" value="专业" />
              <el-option label="轻松" value="轻松" />
              <el-option label="幽默" value="幽默" />
              <el-option label="严肃" value="严肃" />
            </el-select>
          </el-form-item>
          <el-form-item label="文章长度">
            <el-select v-model="generateForm.length" style="width: 100%">
              <el-option label="短" value="短" />
              <el-option label="中等" value="中等" />
              <el-option label="长" value="长" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button
              type="primary"
              :loading="loading"
              @click="handleGenerate"
              style="width: 100%"
            >
              生成文章
            </el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>

      <!-- 续写 -->
      <el-tab-pane label="续写" name="continue">
        <el-form :model="continueForm" label-position="top">
          <el-form-item label="上下文提示（可选）">
            <el-input
              v-model="continueForm.context"
              type="textarea"
              :rows="2"
              placeholder="描述你希望续写的方向"
            />
          </el-form-item>
          <el-form-item>
            <el-button
              type="primary"
              :loading="loading"
              @click="handleContinue"
              style="width: 100%"
            >
              续写内容
            </el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>

      <!-- 改写 -->
      <el-tab-pane label="改写" name="rewrite">
        <el-form :model="rewriteForm" label-position="top">
          <el-form-item label="改写风格">
            <el-select v-model="rewriteForm.style" style="width: 100%">
              <el-option label="更正式" value="更正式" />
              <el-option label="更口语化" value="更口语化" />
              <el-option label="更简洁" value="更简洁" />
              <el-option label="更详细" value="更详细" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button
              type="primary"
              :loading="loading"
              @click="handleRewrite"
              style="width: 100%"
            >
              改写内容
            </el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>

      <!-- 生成标题 -->
      <el-tab-pane label="生成标题" name="title">
        <el-form :model="titleForm" label-position="top">
          <el-form-item label="生成数量">
            <el-slider v-model="titleForm.count" :min="1" :max="10" show-stops />
          </el-form-item>
          <el-form-item>
            <el-button
              type="primary"
              :loading="loading"
              @click="handleGenerateTitle"
              style="width: 100%"
            >
              生成标题
            </el-button>
          </el-form-item>
        </el-form>
        <div v-if="generatedTitles.length" class="result-section">
          <h4>生成的标题：</h4>
          <el-radio-group v-model="selectedTitle" class="title-list">
            <el-radio
              v-for="(title, index) in generatedTitles"
              :key="index"
              :label="title"
              border
              style="margin-bottom: 10px; width: 100%"
            >
              {{ title }}
            </el-radio>
          </el-radio-group>
          <el-button
            v-if="selectedTitle"
            type="success"
            @click="useTitle"
            style="width: 100%; margin-top: 10px"
          >
            使用此标题
          </el-button>
        </div>
      </el-tab-pane>

      <!-- 生成摘要 -->
      <el-tab-pane label="生成摘要" name="summary">
        <el-form :model="summaryForm" label-position="top">
          <el-form-item label="最大字数">
            <el-slider v-model="summaryForm.maxLength" :min="50" :max="500" :step="10" />
          </el-form-item>
          <el-form-item>
            <el-button
              type="primary"
              :loading="loading"
              @click="handleGenerateSummary"
              style="width: 100%"
            >
              生成摘要
            </el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>

      <!-- 生成大纲 -->
      <el-tab-pane label="生成大纲" name="outline">
        <el-form :model="outlineForm" label-position="top">
          <el-form-item label="主题">
            <el-input
              v-model="outlineForm.topic"
              placeholder="请输入文章主题"
            />
          </el-form-item>
          <el-form-item label="章节数量">
            <el-slider v-model="outlineForm.sections" :min="3" :max="10" />
          </el-form-item>
          <el-form-item>
            <el-button
              type="primary"
              :loading="loading"
              @click="handleGenerateOutline"
              style="width: 100%"
            >
              生成大纲
            </el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>

      <!-- 润色 -->
      <el-tab-pane label="润色" name="polish">
        <el-form label-position="top">
          <el-form-item>
            <el-button
              type="primary"
              :loading="loading"
              @click="handlePolish"
              style="width: 100%"
            >
              润色文章
            </el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>
    </el-tabs>

    <!-- 结果显示区域 -->
    <div v-if="result && activeTab !== 'title'" class="result-section">
      <el-divider />
      <h4>生成结果：</h4>
      <el-input
        v-model="result"
        type="textarea"
        :rows="8"
        readonly
      />
      <div class="result-actions">
        <el-button @click="copyResult">
          <el-icon><CopyDocument /></el-icon>
          复制
        </el-button>
        <el-button type="primary" @click="insertResult">
          <el-icon><Bottom /></el-icon>
          插入到文章末尾
        </el-button>
        <el-button type="success" @click="replaceResult">
          <el-icon><Refresh /></el-icon>
          替换文章内容
        </el-button>
      </div>
    </div>
  </el-dialog>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { CopyDocument, Bottom, Refresh } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import request from '../utils/request'

const props = defineProps({
  visible: Boolean,
  content: String
})

const emit = defineEmits(['update:visible', 'insert', 'replace'])

const dialogVisible = computed({
  get: () => props.visible,
  set: (val) => emit('update:visible', val)
})

const activeTab = ref('generate')
const loading = ref(false)
const result = ref('')
const generatedTitles = ref([])
const selectedTitle = ref('')
const keywordsInput = ref('')

const generateForm = ref({
  topic: '',
  keywords: [],
  tone: '专业',
  length: '中等'
})

const continueForm = ref({
  context: ''
})

const rewriteForm = ref({
  style: '更正式'
})

const titleForm = ref({
  count: 5
})

const summaryForm = ref({
  maxLength: 200
})

const outlineForm = ref({
  topic: '',
  sections: 5
})

watch(keywordsInput, (val) => {
  generateForm.value.keywords = val.split(',').map(k => k.trim()).filter(k => k)
})

const handleGenerate = async () => {
  if (!generateForm.value.topic) {
    ElMessage.warning('请输入主题')
    return
  }
  loading.value = true
  try {
    const data = await request.post('/ai/generate-article', generateForm.value)
    result.value = data.content
  } catch (error) {
    console.error(error)
  } finally {
    loading.value = false
  }
}

const handleContinue = async () => {
  loading.value = true
  try {
    const data = await request.post('/ai/continue-writing', {
      content: props.content,
      context: continueForm.value.context
    })
    result.value = data.content
  } catch (error) {
    console.error(error)
  } finally {
    loading.value = false
  }
}

const handleRewrite = async () => {
  if (!props.content) {
    ElMessage.warning('文章内容为空')
    return
  }
  loading.value = true
  try {
    const data = await request.post('/ai/rewrite', {
      content: props.content,
      style: rewriteForm.value.style
    })
    result.value = data.content
  } catch (error) {
    console.error(error)
  } finally {
    loading.value = false
  }
}

const handleGenerateTitle = async () => {
  if (!props.content) {
    ElMessage.warning('文章内容为空')
    return
  }
  loading.value = true
  try {
    const data = await request.post('/ai/generate-title', {
      content: props.content,
      count: titleForm.value.count
    })
    generatedTitles.value = data.titles
    selectedTitle.value = ''
  } catch (error) {
    console.error(error)
  } finally {
    loading.value = false
  }
}

const useTitle = () => {
  emit('replace', selectedTitle.value)
  dialogVisible.value = false
  ElMessage.success('已应用标题')
}

const handleGenerateSummary = async () => {
  if (!props.content) {
    ElMessage.warning('文章内容为空')
    return
  }
  loading.value = true
  try {
    const data = await request.post('/ai/generate-summary', {
      content: props.content,
      max_length: summaryForm.value.maxLength
    })
    result.value = data.summary
  } catch (error) {
    console.error(error)
  } finally {
    loading.value = false
  }
}

const handleGenerateOutline = async () => {
  if (!outlineForm.value.topic) {
    ElMessage.warning('请输入主题')
    return
  }
  loading.value = true
  try {
    const data = await request.post('/ai/generate-outline', outlineForm.value)
    result.value = data.outline
  } catch (error) {
    console.error(error)
  } finally {
    loading.value = false
  }
}

const handlePolish = async () => {
  if (!props.content) {
    ElMessage.warning('文章内容为空')
    return
  }
  loading.value = true
  try {
    const data = await request.post('/ai/polish', {
      content: props.content
    })
    result.value = data.content
  } catch (error) {
    console.error(error)
  } finally {
    loading.value = false
  }
}

const copyResult = () => {
  navigator.clipboard.writeText(result.value)
  ElMessage.success('已复制到剪贴板')
}

const insertResult = () => {
  emit('insert', result.value)
  dialogVisible.value = false
}

const replaceResult = () => {
  emit('replace', result.value)
  dialogVisible.value = false
}
</script>

<style scoped>
.result-section {
  margin-top: 20px;
}

.result-section h4 {
  margin-bottom: 10px;
  color: #303133;
}

.result-actions {
  display: flex;
  gap: 10px;
  margin-top: 15px;
  justify-content: center;
}

.title-list {
  display: flex;
  flex-direction: column;
}
</style>
