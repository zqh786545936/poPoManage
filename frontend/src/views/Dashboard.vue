<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  deleteVocabularyEntry,
  enrichVocabulary,
  getPapers,
  getQuestionDetail,
  getQuestions,
  getScanFolders,
  getTaskStatus,
  getVocabularyEntries,
  getVocabularyEntry,
  importVocabulary,
  triggerScan
} from '../api'

type PaperSummary = {
  id: number
  original_file_name: string
  parsed_display_name: string
  school_stage: string
  status: string
}

type QuestionRow = {
  id: number
  question_no: number
  question_type_code: string
  question_stem: string
  core_words: string[]
  group?: {
    title?: string
    requires_material_first?: boolean
  }
  paper: {
    parsed_display_name: string
  }
}

type QuestionDetail = QuestionRow & {
  options?: Array<{ key: string; text: string }>
  correct_answer: string
  solution_thought: string
  error_analysis?: Record<string, string>
  knowledge_points: string[]
}

type VocabularyRow = {
  id: number
  lemma: string
  entry_type: string
  school_stage: string
  difficulty_code: string
  difficulty_label: string
  primary_pos: string
  definition_summary: string
  source_file_name: string
}

type VocabularyDetail = VocabularyRow & {
  word_root: string
  prefix: string
  suffix: string
  morphology_note: string
  notes: string
  senses: Array<{
    id: number
    part_of_speech: string
    meaning_zh: string
    meaning_en: string
  }>
  examples: Array<{
    id: number
    english_sentence: string
    chinese_translation: string
    example_type: string
  }>
}

const topTab = ref<'questions' | 'vocabulary'>('questions')
const questionSearchMode = ref<'word' | 'paper'>('word')

const selectedSchoolStage = ref('junior')
const scanSchoolStage = ref('junior')
const selectedScanFolder = ref('')
const scanFolders = ref<string[]>([])
const papers = ref<PaperSummary[]>([])

const questionKeyword = ref('')
const selectedPaper = ref<number | ''>('')
const questions = ref<QuestionRow[]>([])
const questionTotal = ref(0)
const questionPage = ref(1)
const questionPageSize = ref(10)

const isScanning = ref(false)
const scanTimer = ref<number | null>(null)
const questionDialogVisible = ref(false)
const currentQuestion = ref<QuestionDetail | null>(null)

const vocabularyDir = ref('ju')
const vocabularyStage = ref('junior')
const vocabularyQuery = ref('')
const vocabularyEntryType = ref('')
const vocabularyDifficulty = ref('')
const vocabularyRows = ref<VocabularyRow[]>([])
const vocabularyTotal = ref(0)
const vocabularyPage = ref(1)
const vocabularyPageSize = ref(10)
const isImportingVocabulary = ref(false)
const isEnrichingVocabulary = ref(false)
const deletingVocabularyIds = ref<number[]>([])
const vocabularyDialogVisible = ref(false)
const currentVocabulary = ref<VocabularyDetail | null>(null)
const lastImportSummary = ref<Record<string, number> | null>(null)
const lastEnrichSummary = ref<Record<string, number> | null>(null)

const stageLabel = (value: string) => (value === 'primary' ? '小学' : '初中')
const questionTypeLabel = (value: string) => {
  switch (value) {
    case 'single_choice':
      return '单项选择'
    case 'grammar_fill':
      return '语法填空'
    case 'reading_comprehension':
      return '阅读理解'
    case 'cloze':
      return '完形填空'
    default:
      return value || '未知题型'
  }
}
const entryTypeLabel = (value: string) => (value === 'phrase' ? '短语' : '单词')
const difficultyTagType = (value: string) => {
  switch (value) {
    case 'primary':
      return 'success'
    case 'basic':
      return 'primary'
    case 'intermediate':
      return 'warning'
    case 'advanced':
      return 'danger'
    default:
      return 'info'
  }
}
const isVocabularyDeleting = (id: number) => deletingVocabularyIds.value.includes(id)

const fetchScanFolders = async () => {
  try {
    const result = await getScanFolders()
    scanFolders.value = Array.isArray(result) ? result : []
  } catch (error) {
    console.error('failed to fetch scan folders', error)
  }
}

const fetchPapers = async () => {
  try {
    const result = await getPapers({ school_stage: selectedSchoolStage.value })
    papers.value = Array.isArray(result) ? result : []
  } catch (error) {
    console.error('failed to fetch papers', error)
  }
}

const fetchQuestions = async () => {
  const params: Record<string, unknown> = {
    page: questionPage.value,
    pageSize: questionPageSize.value,
    school_stage: selectedSchoolStage.value
  }

  if (questionSearchMode.value === 'word') {
    if (!questionKeyword.value.trim()) {
      questions.value = []
      questionTotal.value = 0
      return
    }
    params.word = questionKeyword.value.trim()
  } else {
    if (!selectedPaper.value) {
      questions.value = []
      questionTotal.value = 0
      return
    }
    params.paper_id = selectedPaper.value
  }

  try {
    const result = await getQuestions(params as never)
    questions.value = result?.items || []
    questionTotal.value = result?.total || 0
  } catch (error) {
    console.error('failed to fetch questions', error)
  }
}

const viewQuestionDetail = async (row: QuestionRow) => {
  try {
    currentQuestion.value = await getQuestionDetail(row.id)
    questionDialogVisible.value = true
  } catch (error: any) {
    ElMessage.error(error.message || '获取题目详情失败')
  }
}

const startPollingStatus = () => {
  if (scanTimer.value) {
    window.clearInterval(scanTimer.value)
  }

  scanTimer.value = window.setInterval(async () => {
    try {
      const result = await getTaskStatus()
      if (result?.status === 'idle') {
        if (scanTimer.value) {
          window.clearInterval(scanTimer.value)
          scanTimer.value = null
        }
        isScanning.value = false
        ElMessage.success('试卷扫描解析完成')
        await fetchPapers()
      } else {
        isScanning.value = true
      }
    } catch {
      if (scanTimer.value) {
        window.clearInterval(scanTimer.value)
        scanTimer.value = null
      }
      isScanning.value = false
    }
  }, 3000)
}

const handleScan = async () => {
  try {
    isScanning.value = true
    await triggerScan({
      sub_dir: selectedScanFolder.value,
      school_stage: scanSchoolStage.value
    })
    ElMessage.success('试卷扫描任务已启动')
    startPollingStatus()
  } catch (error: any) {
    isScanning.value = false
    ElMessage.error(error.message || '启动扫描失败')
  }
}

const handleQuestionStageChange = async () => {
  selectedPaper.value = ''
  questionPage.value = 1
  questions.value = []
  questionTotal.value = 0
  await fetchPapers()
}

const handleQuestionSearch = async () => {
  questionPage.value = 1
  await fetchQuestions()
}

const fetchVocabulary = async () => {
  try {
    const result = await getVocabularyEntries({
      query: vocabularyQuery.value.trim() || undefined,
      entry_type: vocabularyEntryType.value || undefined,
      school_stage: vocabularyStage.value || undefined,
      difficulty_code: vocabularyDifficulty.value || undefined,
      page: vocabularyPage.value,
      pageSize: vocabularyPageSize.value
    })
    vocabularyRows.value = result?.items || []
    vocabularyTotal.value = result?.total || 0
  } catch (error) {
    console.error('failed to fetch vocabulary', error)
  }
}

const handleVocabularySearch = async () => {
  vocabularyPage.value = 1
  await fetchVocabulary()
}

const handleImportVocabulary = async () => {
  try {
    isImportingVocabulary.value = true
    const result = await importVocabulary({
      dir: vocabularyDir.value.trim() || undefined,
      school_stage: vocabularyStage.value
    })
    lastImportSummary.value = result || null
    ElMessage.success('单词同步完成')
    await fetchVocabulary()
  } catch (error: any) {
    ElMessage.error(error.message || '同步单词失败')
  } finally {
    isImportingVocabulary.value = false
  }
}

const handleEnrichVocabulary = async () => {
  try {
    isEnrichingVocabulary.value = true
    const result = await enrichVocabulary(100)
    lastEnrichSummary.value = result || null
    ElMessage.success('单词补全完成')
    await fetchVocabulary()
  } catch (error: any) {
    ElMessage.error(error.message || '补全单词信息失败')
  } finally {
    isEnrichingVocabulary.value = false
  }
}

const viewVocabularyDetail = async (row: VocabularyRow) => {
  try {
    currentVocabulary.value = await getVocabularyEntry(row.id)
    vocabularyDialogVisible.value = true
  } catch (error: any) {
    ElMessage.error(error.message || '获取单词详情失败')
  }
}

const handleDeleteVocabulary = async (row: VocabularyRow) => {
  if (isVocabularyDeleting(row.id)) return
  try {
    await ElMessageBox.confirm(`确认删除词条“${row.lemma}”？删除后会从列表中隐藏。`, '删除词条', {
      type: 'warning',
      confirmButtonText: '确认删除',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }

  deletingVocabularyIds.value = [...deletingVocabularyIds.value, row.id]
  try {
    await deleteVocabularyEntry(row.id)
    if (currentVocabulary.value?.id === row.id) {
      currentVocabulary.value = null
      vocabularyDialogVisible.value = false
    }
    ElMessage.success('词条已删除')
    if (vocabularyRows.value.length === 1 && vocabularyPage.value > 1) {
      vocabularyPage.value -= 1
    }
    await fetchVocabulary()
  } catch (error: any) {
    ElMessage.error(error.message || '删除词条失败')
  } finally {
    deletingVocabularyIds.value = deletingVocabularyIds.value.filter((item) => item !== row.id)
  }
}

onMounted(async () => {
  await Promise.all([fetchScanFolders(), fetchPapers(), fetchVocabulary()])
  try {
    const status = await getTaskStatus()
    if (status?.status === 'processing') {
      isScanning.value = true
      selectedScanFolder.value = status.sub_dir || ''
      scanSchoolStage.value = status.school_stage || 'junior'
      startPollingStatus()
    }
  } catch (error) {
    console.error('failed to fetch scan status', error)
  }
})

onUnmounted(() => {
  if (scanTimer.value) {
    window.clearInterval(scanTimer.value)
    scanTimer.value = null
  }
})
</script>

<template>
  <div class="page-shell">
    <section class="hero-panel">
      <div class="hero-copy">
        <p class="eyebrow">Exam Manage Console</p>
        <h1>试卷题库与单词库同步台</h1>
        <p class="hero-text">
          统一处理试卷扫描、题目查询、单词同步和词库查看。词库同步后可以直接查看词性、释义、难度、例句和词根词缀。
        </p>
      </div>

      <div class="hero-actions">
        <div class="action-card">
          <h3>试卷扫描</h3>
          <div class="control-row">
            <el-select v-model="selectedScanFolder" class="wide-control">
              <el-option label="examData / 全部目录" value="" />
              <el-option
                v-for="folder in scanFolders"
                :key="folder"
                :label="folder"
                :value="folder"
              />
            </el-select>
            <el-select v-model="scanSchoolStage" class="short-control">
              <el-option label="初中" value="junior" />
              <el-option label="小学" value="primary" />
            </el-select>
          </div>
          <el-button type="primary" :loading="isScanning" @click="handleScan">
            {{ isScanning ? '扫描中...' : '扫描并解析试卷' }}
          </el-button>
        </div>

        <div class="action-card">
          <h3>单词同步</h3>
          <div class="control-row">
            <el-input v-model="vocabularyDir" placeholder="dict 子目录，例如 ju" class="wide-control" />
            <el-select v-model="vocabularyStage" class="short-control">
              <el-option label="初中" value="junior" />
              <el-option label="小学" value="primary" />
            </el-select>
          </div>
          <div class="button-row">
            <el-button type="success" :loading="isImportingVocabulary" @click="handleImportVocabulary">
              同步单词
            </el-button>
            <el-button type="warning" :loading="isEnrichingVocabulary" @click="handleEnrichVocabulary">
              补全难度与词义
            </el-button>
          </div>
        </div>
      </div>
    </section>

    <section class="summary-grid">
      <el-card class="summary-card" shadow="hover">
        <p class="summary-label">当前学段</p>
        <p class="summary-value">{{ stageLabel(selectedSchoolStage) }}</p>
      </el-card>
      <el-card class="summary-card" shadow="hover">
        <p class="summary-label">已加载试卷</p>
        <p class="summary-value">{{ papers.length }}</p>
      </el-card>
      <el-card class="summary-card" shadow="hover">
        <p class="summary-label">词库结果数</p>
        <p class="summary-value">{{ vocabularyTotal }}</p>
      </el-card>
      <el-card class="summary-card" shadow="hover">
        <p class="summary-label">扫描状态</p>
        <p class="summary-value">{{ isScanning ? '运行中' : '空闲' }}</p>
      </el-card>
    </section>

    <el-tabs v-model="topTab" class="main-tabs">
      <el-tab-pane label="题目查询" name="questions">
        <el-card class="content-card" shadow="never">
          <template #header>
            <div class="section-head">
              <div>
                <h2>题目查询</h2>
                <p>支持按考点单词或试卷查看题目，并查看解析详情。</p>
              </div>
              <el-select v-model="selectedSchoolStage" class="short-control" @change="handleQuestionStageChange">
                <el-option label="初中" value="junior" />
                <el-option label="小学" value="primary" />
              </el-select>
            </div>
          </template>

          <div class="toolbar">
            <el-radio-group v-model="questionSearchMode">
              <el-radio-button label="word">按单词</el-radio-button>
              <el-radio-button label="paper">按试卷</el-radio-button>
            </el-radio-group>

            <template v-if="questionSearchMode === 'word'">
              <el-input
                v-model="questionKeyword"
                class="wide-control"
                placeholder="输入核心单词，例如 follow / ability"
                @keyup.enter="handleQuestionSearch"
              />
              <el-button type="primary" @click="handleQuestionSearch">搜索题目</el-button>
            </template>

            <template v-else>
              <el-select
                v-model="selectedPaper"
                class="wide-control"
                placeholder="选择试卷"
                @change="handleQuestionSearch"
              >
                <el-option
                  v-for="paper in papers"
                  :key="paper.id"
                  :label="paper.parsed_display_name || paper.original_file_name"
                  :value="paper.id"
                />
              </el-select>
            </template>
          </div>

          <el-table :data="questions" border class="data-table">
            <el-table-column prop="question_no" label="题号" width="88" />
            <el-table-column label="题型" width="130">
              <template #default="{ row }">
                <el-tag>{{ questionTypeLabel(row.question_type_code) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="材料题" width="110">
              <template #default="{ row }">
                <el-tag v-if="row.group?.requires_material_first" type="warning">先读材料</el-tag>
                <span v-else>独立题</span>
              </template>
            </el-table-column>
            <el-table-column label="题干" min-width="420" show-overflow-tooltip>
              <template #default="{ row }">
                {{ row.question_stem }}
              </template>
            </el-table-column>
            <el-table-column label="核心词" min-width="220">
              <template #default="{ row }">
                <div class="tag-wrap">
                  <el-tag v-for="word in row.core_words || []" :key="word" size="small">{{ word }}</el-tag>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="试卷" min-width="220" show-overflow-tooltip>
              <template #default="{ row }">
                {{ row.paper?.parsed_display_name }}
              </template>
            </el-table-column>
            <el-table-column label="操作" width="100" fixed="right">
              <template #default="{ row }">
                <el-button link type="primary" @click="viewQuestionDetail(row)">详情</el-button>
              </template>
            </el-table-column>
          </el-table>

          <div class="pagination-row">
            <el-pagination
              v-model:current-page="questionPage"
              v-model:page-size="questionPageSize"
              :page-sizes="[10, 20, 50]"
              layout="total, sizes, prev, pager, next"
              :total="questionTotal"
              @current-change="fetchQuestions"
              @size-change="handleQuestionSearch"
            />
          </div>
        </el-card>
      </el-tab-pane>

      <el-tab-pane label="单词库" name="vocabulary">
        <el-card class="content-card" shadow="never">
          <template #header>
            <div class="section-head">
              <div>
                <h2>单词库查看</h2>
                <p>查看同步后的单词、短语、难度、词性义项、例句和词根词缀。</p>
              </div>
            </div>
          </template>

          <div class="toolbar wrap-toolbar">
            <el-input
              v-model="vocabularyQuery"
              class="wide-control"
              placeholder="搜索单词或短语"
              @keyup.enter="handleVocabularySearch"
            />
            <el-select v-model="vocabularyEntryType" class="short-control" clearable placeholder="类型">
              <el-option label="单词" value="word" />
              <el-option label="短语" value="phrase" />
            </el-select>
            <el-select v-model="vocabularyStage" class="short-control" placeholder="学段">
              <el-option label="初中" value="junior" />
              <el-option label="小学" value="primary" />
            </el-select>
            <el-select v-model="vocabularyDifficulty" class="short-control" clearable placeholder="难度">
              <el-option label="启蒙" value="primary" />
              <el-option label="基础" value="basic" />
              <el-option label="中等" value="intermediate" />
              <el-option label="进阶" value="advanced" />
            </el-select>
            <el-button type="primary" @click="handleVocabularySearch">查询词库</el-button>
          </div>

          <div class="summary-panels">
            <el-alert
              v-if="lastImportSummary"
              type="success"
              show-icon
              :closable="false"
              class="summary-alert"
            >
              <template #title>
                最近一次同步：扫描 {{ lastImportSummary.files_scanned || 0 }} 个文件，新增 {{ lastImportSummary.new_words_saved || 0 }}
                个单词，新增 {{ lastImportSummary.new_phrases_saved || 0 }} 个短语，跳过重复单词
                {{ lastImportSummary.duplicate_words || 0 }} 个。
              </template>
            </el-alert>

            <el-alert
              v-if="lastEnrichSummary"
              type="warning"
              show-icon
              :closable="false"
              class="summary-alert"
            >
              <template #title>
                最近一次补全：更新 {{ lastEnrichSummary.updated || 0 }} 条，失败 {{ lastEnrichSummary.failed || 0 }} 条。
              </template>
            </el-alert>
          </div>

          <el-table :data="vocabularyRows" border class="data-table">
            <el-table-column prop="lemma" label="词条" min-width="180" />
            <el-table-column label="类型" width="90">
              <template #default="{ row }">
                <el-tag type="info">{{ entryTypeLabel(row.entry_type) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="primary_pos" label="主要词性" width="110" />
            <el-table-column label="难度" width="120">
              <template #default="{ row }">
                <el-tag :type="difficultyTagType(row.difficulty_code)">
                  {{ row.difficulty_label || row.difficulty_code || '待补全' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="definition_summary" label="释义摘要" min-width="300" show-overflow-tooltip />
            <el-table-column prop="source_file_name" label="来源文件" min-width="220" show-overflow-tooltip />
            <el-table-column label="操作" width="150" fixed="right">
              <template #default="{ row }">
                <el-button link type="primary" @click="viewVocabularyDetail(row)">详情</el-button>
                <el-button link type="danger" :loading="isVocabularyDeleting(row.id)" @click="handleDeleteVocabulary(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>

          <div class="pagination-row">
            <el-pagination
              v-model:current-page="vocabularyPage"
              v-model:page-size="vocabularyPageSize"
              :page-sizes="[10, 20, 50]"
              layout="total, sizes, prev, pager, next"
              :total="vocabularyTotal"
              @current-change="fetchVocabulary"
              @size-change="handleVocabularySearch"
            />
          </div>
        </el-card>
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="questionDialogVisible" title="题目详情" width="72%">
      <div v-if="currentQuestion" class="dialog-body">
        <div class="detail-block">
          <h3>题干</h3>
          <p>{{ currentQuestion.question_stem }}</p>
        </div>

        <div class="detail-block" v-if="currentQuestion.options?.length">
          <h3>选项</h3>
          <div v-for="option in currentQuestion.options" :key="option.key" class="line-item">
            <span class="line-prefix">{{ option.key }}.</span>
            <span>{{ option.text }}</span>
          </div>
        </div>

        <div class="detail-block">
          <h3>答案</h3>
          <el-tag type="success">{{ currentQuestion.correct_answer }}</el-tag>
        </div>

        <div class="detail-block" v-if="currentQuestion.solution_thought">
          <h3>解题思路</h3>
          <p>{{ currentQuestion.solution_thought }}</p>
        </div>

        <div class="detail-block" v-if="currentQuestion.error_analysis">
          <h3>错误分析</h3>
          <div
            v-for="(value, key) in currentQuestion.error_analysis"
            :key="key"
            class="line-item"
          >
            <span class="line-prefix">{{ key }}</span>
            <span>{{ value }}</span>
          </div>
        </div>

        <div class="detail-block" v-if="currentQuestion.knowledge_points?.length">
          <h3>知识点</h3>
          <div class="tag-wrap">
            <el-tag v-for="item in currentQuestion.knowledge_points" :key="item">{{ item }}</el-tag>
          </div>
        </div>
      </div>
    </el-dialog>

    <el-dialog v-model="vocabularyDialogVisible" title="单词详情" width="68%">
      <div v-if="currentVocabulary" class="dialog-body">
        <div class="detail-block">
          <h3>{{ currentVocabulary.lemma }}</h3>
          <div class="tag-wrap">
            <el-tag type="info">{{ entryTypeLabel(currentVocabulary.entry_type) }}</el-tag>
            <el-tag>{{ stageLabel(currentVocabulary.school_stage) }}</el-tag>
            <el-tag :type="difficultyTagType(currentVocabulary.difficulty_code)">
              {{ currentVocabulary.difficulty_label || currentVocabulary.difficulty_code || '待补全' }}
            </el-tag>
            <el-tag v-if="currentVocabulary.primary_pos" type="warning">{{ currentVocabulary.primary_pos }}</el-tag>
          </div>
        </div>

        <div class="detail-block">
          <h3>释义摘要</h3>
          <p>{{ currentVocabulary.definition_summary || '暂无' }}</p>
        </div>

        <div class="detail-block" v-if="currentVocabulary.senses?.length">
          <h3>词性与义项</h3>
          <div v-for="sense in currentVocabulary.senses" :key="sense.id" class="sense-card">
            <div class="sense-head">
              <el-tag size="small" type="warning">{{ sense.part_of_speech || '未标注词性' }}</el-tag>
            </div>
            <p>{{ sense.meaning_zh }}</p>
            <p v-if="sense.meaning_en" class="sense-en">{{ sense.meaning_en }}</p>
          </div>
        </div>

        <div class="detail-block" v-if="currentVocabulary.examples?.length">
          <h3>例句</h3>
          <div v-for="example in currentVocabulary.examples" :key="example.id" class="example-card">
            <p class="example-en">{{ example.english_sentence }}</p>
            <p class="example-zh">{{ example.chinese_translation || '暂无中文释义' }}</p>
          </div>
        </div>

        <div class="detail-block">
          <h3>词根词缀</h3>
          <p>词根：{{ currentVocabulary.word_root || '暂无' }}</p>
          <p>前缀：{{ currentVocabulary.prefix || '暂无' }}</p>
          <p>后缀：{{ currentVocabulary.suffix || '暂无' }}</p>
          <p>说明：{{ currentVocabulary.morphology_note || '暂无' }}</p>
        </div>

        <div class="detail-block" v-if="currentVocabulary.notes">
          <h3>补充说明</h3>
          <p>{{ currentVocabulary.notes }}</p>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<style scoped>
.page-shell {
  min-height: 100vh;
  padding: 28px;
  background:
    radial-gradient(circle at top left, rgba(255, 210, 120, 0.28), transparent 28%),
    radial-gradient(circle at right 20%, rgba(94, 173, 255, 0.18), transparent 24%),
    linear-gradient(180deg, #fbf6ea 0%, #f2f6fb 58%, #edf2f7 100%);
}

.hero-panel {
  display: grid;
  grid-template-columns: 1.3fr 1fr;
  gap: 20px;
  padding: 28px;
  border-radius: 28px;
  background: rgba(255, 255, 255, 0.78);
  border: 1px solid rgba(139, 116, 84, 0.12);
  box-shadow: 0 18px 40px rgba(112, 118, 144, 0.14);
  backdrop-filter: blur(10px);
}

.eyebrow {
  margin: 0 0 10px;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.18em;
  color: #9a6a2f;
  text-transform: uppercase;
}

.hero-copy h1 {
  margin: 0;
  font-size: 40px;
  line-height: 1.12;
  color: #213047;
}

.hero-text {
  margin-top: 14px;
  max-width: 680px;
  color: #5a6478;
  line-height: 1.7;
}

.hero-actions {
  display: grid;
  gap: 14px;
}

.action-card {
  padding: 18px;
  border-radius: 20px;
  background: linear-gradient(180deg, #fffefa 0%, #f7f9fc 100%);
  border: 1px solid rgba(140, 151, 173, 0.16);
}

.action-card h3 {
  margin: 0 0 14px;
  color: #213047;
}

.summary-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
  margin-top: 18px;
}

.summary-card {
  border-radius: 20px;
}

.summary-label {
  margin: 0 0 8px;
  font-size: 13px;
  color: #788294;
}

.summary-value {
  margin: 0;
  font-size: 28px;
  font-weight: 700;
  color: #1f2f49;
}

.main-tabs {
  margin-top: 22px;
}

.content-card {
  border-radius: 24px;
  box-shadow: 0 14px 30px rgba(84, 94, 116, 0.08);
}

.section-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
}

.section-head h2 {
  margin: 0;
  color: #213047;
}

.section-head p {
  margin: 6px 0 0;
  color: #718095;
}

.toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 18px;
}

.wrap-toolbar {
  flex-wrap: wrap;
}

.control-row {
  display: flex;
  gap: 12px;
  margin-bottom: 12px;
}

.button-row {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.wide-control {
  min-width: 280px;
}

.short-control {
  width: 120px;
}

.data-table {
  width: 100%;
}

.pagination-row {
  display: flex;
  justify-content: flex-end;
  margin-top: 18px;
}

.tag-wrap {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.dialog-body {
  display: grid;
  gap: 18px;
}

.detail-block h3 {
  margin: 0 0 10px;
  color: #213047;
}

.detail-block p {
  margin: 0;
  color: #4a5568;
  line-height: 1.75;
}

.line-item {
  display: flex;
  gap: 10px;
  margin-bottom: 8px;
  color: #4a5568;
}

.line-prefix {
  min-width: 32px;
  font-weight: 700;
  color: #9a6a2f;
}

.summary-panels {
  display: grid;
  gap: 10px;
  margin-bottom: 16px;
}

.summary-alert {
  border-radius: 16px;
}

.sense-card,
.example-card {
  padding: 12px 14px;
  margin-bottom: 10px;
  border-radius: 14px;
  background: #f8fafc;
  border: 1px solid #e5edf6;
}

.sense-head {
  margin-bottom: 8px;
}

.sense-en {
  margin-top: 6px;
  color: #7b8698;
}

.example-en {
  font-weight: 600;
  color: #24364f;
}

.example-zh {
  margin-top: 6px;
}

@media (max-width: 1080px) {
  .hero-panel {
    grid-template-columns: 1fr;
  }

  .summary-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .toolbar {
    flex-wrap: wrap;
  }

  .wide-control {
    width: 100%;
    min-width: 0;
  }
}

@media (max-width: 720px) {
  .page-shell {
    padding: 14px;
  }

  .hero-panel {
    padding: 20px;
    border-radius: 22px;
  }

  .hero-copy h1 {
    font-size: 30px;
  }

  .summary-grid {
    grid-template-columns: 1fr;
  }

  .section-head {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
