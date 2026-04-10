<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import {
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

type SchoolStage = 'junior' | 'primary'

type ScanStatus = {
  status: 'idle' | 'processing'
  sub_dir?: string
  school_stage?: SchoolStage
}

type PaperSummary = {
  id: number
  original_file_name: string
  parsed_display_name: string
  school_stage: SchoolStage
  region_name: string
  exam_year: number
  question_count: number
  status: string
}

type QuestionRow = {
  id: number
  question_no: number
  question_type_code: string
  question_stem: string
  core_words: string[]
  paper: {
    parsed_display_name: string
    region_name: string
    exam_year: number
  }
  group?: {
    title?: string
    material_text?: string
    requires_material_first?: boolean
  }
}

type QuestionOption = {
  key: string
  text: string
}

type QuestionDetail = QuestionRow & {
  options: QuestionOption[]
  correct_answer: string
  solution_thought: string
  knowledge_points: string[]
  error_analysis?: Record<string, string>
}

type VocabularyRow = {
  id: number
  lemma: string
  entry_type: string
  school_stage: SchoolStage | 'all'
  difficulty_code: string
  difficulty_label: string
  primary_pos: string
  definition_summary: string
  source_file_name: string
}

type VocabularySense = {
  id: number
  part_of_speech: string
  meaning_zh: string
  meaning_en: string
  usage_note: string
  grammar_pattern: string
}

type VocabularyExample = {
  id: number
  english_sentence: string
  chinese_translation: string
  example_type: string
}

type VocabularyDetail = VocabularyRow & {
  difficulty_framework: string
  curriculum_scope_code: string
  curriculum_scope_label: string
  phonetic_uk: string
  phonetic_us: string
  word_root: string
  prefix: string
  suffix: string
  morphology_note: string
  usage_note: string
  memory_tip: string
  common_error: string
  notes: string
  senses: VocabularySense[]
  examples: VocabularyExample[]
  relations: Array<{
    id: number
    relation_type: string
    related_text: string
    note: string
  }>
  forms: Array<{
    id: number
    form_type: string
    form_value: string
    description: string
  }>
}

type VocabularyImportSummary = {
  files_scanned: number
  files_skipped: number
  entries_parsed: number
  new_words_saved: number
  new_phrases_saved: number
  duplicate_words: number
  duplicate_phrases: number
  enriched_by_model: number
  enrichment_failures: number
}

type VocabularyEnrichSummary = {
  updated: number
  failed: number
  limit: number
}

type PaginatedResponse<T> = {
  items: T[]
  total: number
  page: number
  limit: number
}

const activeTab = ref<'vocabulary' | 'questions'>('vocabulary')
const questionSearchMode = ref<'word' | 'paper'>('word')

const selectedSchoolStage = ref<SchoolStage>('junior')
const scanSchoolStage = ref<SchoolStage>('junior')
const selectedScanFolder = ref('')
const scanFolders = ref<string[]>([])
const papers = ref<PaperSummary[]>([])

const questionKeyword = ref('')
const selectedPaper = ref<number | ''>('')
const questions = ref<QuestionRow[]>([])
const questionTotal = ref(0)
const questionPage = ref(1)
const questionPageSize = ref(10)
const questionDialogVisible = ref(false)
const currentQuestion = ref<QuestionDetail | null>(null)

const vocabularyDir = ref('ju')
const vocabularyStage = ref<SchoolStage>('junior')
const vocabularyQuery = ref('')
const vocabularyEntryType = ref('')
const vocabularyDifficulty = ref('')
const vocabularyRows = ref<VocabularyRow[]>([])
const vocabularyTotal = ref(0)
const vocabularyPage = ref(1)
const vocabularyPageSize = ref(10)
const vocabularyDialogVisible = ref(false)
const currentVocabulary = ref<VocabularyDetail | null>(null)
const lastImportSummary = ref<VocabularyImportSummary | null>(null)
const lastEnrichSummary = ref<VocabularyEnrichSummary | null>(null)

const isScanning = ref(false)
const isImportingVocabulary = ref(false)
const isEnrichingVocabulary = ref(false)
const scanTimer = ref<number | null>(null)

const stageLabel = (value: string) => {
  switch (value) {
    case 'primary':
      return '小学'
    case 'junior':
      return '初中'
    case 'all':
      return '通用'
    default:
      return value || '未标注'
  }
}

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

const entryTypeLabel = (value: string) => {
  switch (value) {
    case 'phrase':
      return '短语'
    case 'word':
      return '单词'
    default:
      return value || '未标注'
  }
}

const difficultyText = (row: VocabularyRow) => row.difficulty_label || row.difficulty_code || '待补全'

const relationTypeLabel = (value: string) => {
  switch (value) {
    case 'synonym':
      return '近义词'
    case 'antonym':
      return '反义词'
    case 'phrase':
      return '相关短语'
    case 'collocation':
      return '固定搭配'
    case 'derivative':
      return '派生词'
    case 'confusable':
      return '易混词'
    default:
      return value || '关系'
  }
}

const formTypeLabel = (value: string) => {
  switch (value) {
    case 'plural':
      return '复数'
    case 'third_person_singular':
      return '第三人称单数'
    case 'past_tense':
      return '过去式'
    case 'past_participle':
      return '过去分词'
    case 'present_participle':
      return '现在分词'
    case 'comparative':
      return '比较级'
    case 'superlative':
      return '最高级'
    case 'noun_form':
      return '名词形式'
    case 'verb_form':
      return '动词形式'
    case 'adjective_form':
      return '形容词形式'
    case 'adverb_form':
      return '副词形式'
    default:
      return value || '词形'
  }
}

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
  const params: {
    page: number
    pageSize: number
    school_stage: SchoolStage
    word?: string
    paper_id?: number
  } = {
    page: questionPage.value,
    pageSize: questionPageSize.value,
    school_stage: selectedSchoolStage.value
  }

  if (questionSearchMode.value === 'word') {
    const keyword = questionKeyword.value.trim()
    if (!keyword) {
      questions.value = []
      questionTotal.value = 0
      return
    }
    params.word = keyword
  } else {
    if (!selectedPaper.value) {
      questions.value = []
      questionTotal.value = 0
      return
    }
    params.paper_id = selectedPaper.value
  }

  try {
    const result = (await getQuestions(params)) as PaginatedResponse<QuestionRow>
    questions.value = result?.items || []
    questionTotal.value = result?.total || 0
  } catch (error) {
    console.error('failed to fetch questions', error)
  }
}

const fetchVocabulary = async () => {
  try {
    const result = (await getVocabularyEntries({
      query: vocabularyQuery.value.trim() || undefined,
      entry_type: vocabularyEntryType.value || undefined,
      school_stage: vocabularyStage.value,
      difficulty_code: vocabularyDifficulty.value || undefined,
      page: vocabularyPage.value,
      pageSize: vocabularyPageSize.value
    })) as PaginatedResponse<VocabularyRow>
    vocabularyRows.value = result?.items || []
    vocabularyTotal.value = result?.total || 0
  } catch (error) {
    console.error('failed to fetch vocabulary', error)
  }
}

const viewQuestionDetail = async (row: QuestionRow) => {
  try {
    currentQuestion.value = (await getQuestionDetail(row.id)) as QuestionDetail
    questionDialogVisible.value = true
  } catch (error) {
    console.error('failed to get question detail', error)
    ElMessage.error('获取题目详情失败')
  }
}

const viewVocabularyDetail = async (row: VocabularyRow) => {
  try {
    currentVocabulary.value = (await getVocabularyEntry(row.id)) as VocabularyDetail
    vocabularyDialogVisible.value = true
  } catch (error) {
    console.error('failed to get vocabulary detail', error)
    ElMessage.error('获取单词详情失败')
  }
}

const stopPollingStatus = () => {
  if (scanTimer.value !== null) {
    window.clearInterval(scanTimer.value)
    scanTimer.value = null
  }
}

const startPollingStatus = () => {
  stopPollingStatus()
  scanTimer.value = window.setInterval(async () => {
    try {
      const result = (await getTaskStatus()) as ScanStatus
      if (result?.status === 'processing') {
        isScanning.value = true
        return
      }

      stopPollingStatus()
      isScanning.value = false
      await fetchPapers()
      ElMessage.success('试卷扫描完成')
    } catch (error) {
      console.error('failed to poll scan status', error)
      stopPollingStatus()
      isScanning.value = false
    }
  }, 3000)
}

const handleScan = async () => {
  try {
    isScanning.value = true
    await triggerScan({
      sub_dir: selectedScanFolder.value || undefined,
      school_stage: scanSchoolStage.value
    })
    ElMessage.success('已启动试卷扫描任务')
    startPollingStatus()
  } catch (error) {
    console.error('failed to start scan', error)
    isScanning.value = false
    ElMessage.error('启动扫描失败')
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

const handleVocabularySearch = async () => {
  vocabularyPage.value = 1
  await fetchVocabulary()
}

const handleImportVocabulary = async () => {
  try {
    isImportingVocabulary.value = true
    const result = (await importVocabulary({
      dir: vocabularyDir.value.trim() || undefined,
      school_stage: vocabularyStage.value
    })) as VocabularyImportSummary
    lastImportSummary.value = result
    ElMessage.success('单词同步完成')
    await fetchVocabulary()
  } catch (error) {
    console.error('failed to import vocabulary', error)
    ElMessage.error('同步单词失败')
  } finally {
    isImportingVocabulary.value = false
  }
}

const handleEnrichVocabulary = async () => {
  try {
    isEnrichingVocabulary.value = true
    const result = (await enrichVocabulary(100)) as VocabularyEnrichSummary
    lastEnrichSummary.value = result
    ElMessage.success('单词补全完成')
    await fetchVocabulary()
  } catch (error) {
    console.error('failed to enrich vocabulary', error)
    ElMessage.error('补全单词信息失败')
  } finally {
    isEnrichingVocabulary.value = false
  }
}

onMounted(async () => {
  await Promise.all([fetchScanFolders(), fetchPapers(), fetchVocabulary()])
  try {
    const status = (await getTaskStatus()) as ScanStatus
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
  stopPollingStatus()
})
</script>

<template>
  <div class="page-shell">
    <section class="hero-panel">
      <div class="hero-copy">
        <p class="eyebrow">Exam Data Workspace</p>
        <h1>题库检索与单词同步</h1>
        <p class="hero-text">
          这里集中处理试卷扫描、按考点词搜索题目、同步
          <code>dict</code>
          目录中的单词和短语，并查看同步后的释义、难度、例句、词根词缀等内容。
        </p>
      </div>

      <div class="hero-actions">
        <div class="action-card">
          <div class="action-head">
            <div>
              <h2>试卷扫描</h2>
              <p>按目录增量扫描试卷，自动写入题型和题目结构。</p>
            </div>
            <el-tag :type="isScanning ? 'warning' : 'success'">
              {{ isScanning ? '扫描中' : '空闲' }}
            </el-tag>
          </div>
          <div class="control-grid">
            <el-select v-model="selectedScanFolder" placeholder="选择 examData 子目录">
              <el-option label="全部目录" value="" />
              <el-option v-for="folder in scanFolders" :key="folder" :label="folder" :value="folder" />
            </el-select>
            <el-select v-model="scanSchoolStage">
              <el-option label="初中" value="junior" />
              <el-option label="小学" value="primary" />
            </el-select>
            <el-button type="primary" :loading="isScanning" @click="handleScan">
              {{ isScanning ? '扫描进行中...' : '开始扫描试卷' }}
            </el-button>
          </div>
        </div>

        <div class="action-card">
          <div class="action-head">
            <div>
              <h2>单词同步</h2>
              <p>从 <code>dict</code> 子目录导入词条，自动去重，并可继续补全难度与释义。</p>
            </div>
            <el-tag type="info">{{ stageLabel(vocabularyStage) }}</el-tag>
          </div>
          <div class="control-grid">
            <el-input v-model="vocabularyDir" placeholder="dict 子目录，例如 ju" />
            <el-select v-model="vocabularyStage">
              <el-option label="初中" value="junior" />
              <el-option label="小学" value="primary" />
            </el-select>
            <div class="button-row">
              <el-button type="success" :loading="isImportingVocabulary" @click="handleImportVocabulary">
                同步单词
              </el-button>
              <el-button type="warning" :loading="isEnrichingVocabulary" @click="handleEnrichVocabulary">
                补全难度与详情
              </el-button>
            </div>
          </div>
        </div>
      </div>
    </section>

    <section class="summary-grid">
      <el-card class="summary-card" shadow="hover">
        <p class="summary-label">已加载试卷</p>
        <p class="summary-value">{{ papers.length }}</p>
      </el-card>
      <el-card class="summary-card" shadow="hover">
        <p class="summary-label">当前词条总数</p>
        <p class="summary-value">{{ vocabularyTotal }}</p>
      </el-card>
      <el-card class="summary-card" shadow="hover">
        <p class="summary-label">题目检索学段</p>
        <p class="summary-value">{{ stageLabel(selectedSchoolStage) }}</p>
      </el-card>
      <el-card class="summary-card" shadow="hover">
        <p class="summary-label">词库同步学段</p>
        <p class="summary-value">{{ stageLabel(vocabularyStage) }}</p>
      </el-card>
    </section>

    <el-tabs v-model="activeTab" class="main-tabs">
      <el-tab-pane label="单词库" name="vocabulary">
        <el-card class="content-card" shadow="never">
          <template #header>
            <div class="section-head">
              <div>
                <h2>同步结果查看</h2>
                <p>按单词、短语、学段和难度查看已同步内容，点击即可查看完整详情。</p>
              </div>
            </div>
          </template>

          <div class="toolbar wrap-toolbar">
            <el-input
              v-model="vocabularyQuery"
              class="wide-control"
              placeholder="搜索单词或短语，例如 ability / look forward to"
              @keyup.enter="handleVocabularySearch"
            />
            <el-select v-model="vocabularyEntryType" clearable placeholder="类型" class="short-control">
              <el-option label="单词" value="word" />
              <el-option label="短语" value="phrase" />
            </el-select>
            <el-select v-model="vocabularyStage" placeholder="学段" class="short-control">
              <el-option label="初中" value="junior" />
              <el-option label="小学" value="primary" />
            </el-select>
            <el-select v-model="vocabularyDifficulty" clearable placeholder="难度" class="short-control">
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
                最近一次同步：扫描 {{ lastImportSummary.files_scanned }} 个文件，跳过
                {{ lastImportSummary.files_skipped }} 个，新增单词
                {{ lastImportSummary.new_words_saved }} 个，新增短语
                {{ lastImportSummary.new_phrases_saved }} 个。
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
                最近一次补全：更新 {{ lastEnrichSummary.updated }} 条，失败
                {{ lastEnrichSummary.failed }} 条，本次限制 {{ lastEnrichSummary.limit }} 条。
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
            <el-table-column label="学段" width="90">
              <template #default="{ row }">
                {{ stageLabel(row.school_stage) }}
              </template>
            </el-table-column>
            <el-table-column prop="primary_pos" label="词性" width="110" />
            <el-table-column label="难度" width="120">
              <template #default="{ row }">
                <el-tag :type="difficultyTagType(row.difficulty_code)">
                  {{ difficultyText(row) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column
              prop="definition_summary"
              label="释义摘要"
              min-width="320"
              show-overflow-tooltip
            />
            <el-table-column prop="source_file_name" label="来源文件" min-width="220" show-overflow-tooltip />
            <el-table-column label="操作" width="100" fixed="right">
              <template #default="{ row }">
                <el-button link type="primary" @click="viewVocabularyDetail(row)">详情</el-button>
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

      <el-tab-pane label="题目检索" name="questions">
        <el-card class="content-card" shadow="never">
          <template #header>
            <div class="section-head">
              <div>
                <h2>按考点词或试卷查题</h2>
                <p>用于验证题库是否已写入，并查看题干、答案、解析和解题思路。</p>
              </div>
              <el-select v-model="selectedSchoolStage" class="short-control" @change="handleQuestionStageChange">
                <el-option label="初中" value="junior" />
                <el-option label="小学" value="primary" />
              </el-select>
            </div>
          </template>

          <div class="toolbar wrap-toolbar">
            <el-radio-group v-model="questionSearchMode">
              <el-radio-button label="word">按考点词</el-radio-button>
              <el-radio-button label="paper">按试卷</el-radio-button>
            </el-radio-group>

            <template v-if="questionSearchMode === 'word'">
              <el-input
                v-model="questionKeyword"
                class="wide-control"
                placeholder="输入核心词，例如 ability / follow"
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
            <el-table-column label="作答方式" width="120">
              <template #default="{ row }">
                <el-tag v-if="row.group?.requires_material_first" type="warning">先读材料</el-tag>
                <span v-else>直接作答</span>
              </template>
            </el-table-column>
            <el-table-column label="题干" min-width="360" show-overflow-tooltip>
              <template #default="{ row }">
                {{ row.question_stem }}
              </template>
            </el-table-column>
            <el-table-column label="核心词" min-width="220">
              <template #default="{ row }">
                <div class="tag-wrap">
                  <el-tag v-for="word in row.core_words" :key="word" size="small">
                    {{ word }}
                  </el-tag>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="试卷" min-width="220" show-overflow-tooltip>
              <template #default="{ row }">
                {{ row.paper.parsed_display_name }}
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
    </el-tabs>

    <el-dialog v-model="vocabularyDialogVisible" title="单词详情" width="72%">
      <div v-if="currentVocabulary" class="dialog-body">
        <div class="detail-block">
          <div class="dialog-head">
            <h3>{{ currentVocabulary.lemma }}</h3>
            <div class="tag-wrap">
              <el-tag type="info">{{ entryTypeLabel(currentVocabulary.entry_type) }}</el-tag>
              <el-tag>{{ stageLabel(currentVocabulary.school_stage) }}</el-tag>
              <el-tag :type="difficultyTagType(currentVocabulary.difficulty_code)">
                {{ difficultyText(currentVocabulary) }}
              </el-tag>
              <el-tag v-if="currentVocabulary.primary_pos" type="warning">
                {{ currentVocabulary.primary_pos }}
              </el-tag>
              <el-tag v-if="currentVocabulary.curriculum_scope_label" type="success">
                {{ currentVocabulary.curriculum_scope_label }}
              </el-tag>
            </div>
          </div>
        </div>

        <div class="detail-block">
          <h3>释义摘要</h3>
          <p>{{ currentVocabulary.definition_summary || '暂无' }}</p>
        </div>

        <div
          class="detail-block"
          v-if="
            currentVocabulary.phonetic_uk ||
            currentVocabulary.phonetic_us ||
            currentVocabulary.usage_note ||
            currentVocabulary.memory_tip ||
            currentVocabulary.common_error
          "
        >
          <h3>学习信息</h3>
          <p v-if="currentVocabulary.phonetic_uk"><strong>英式音标：</strong>{{ currentVocabulary.phonetic_uk }}</p>
          <p v-if="currentVocabulary.phonetic_us"><strong>美式音标：</strong>{{ currentVocabulary.phonetic_us }}</p>
          <p v-if="currentVocabulary.usage_note"><strong>用法说明：</strong>{{ currentVocabulary.usage_note }}</p>
          <p v-if="currentVocabulary.memory_tip"><strong>记忆提示：</strong>{{ currentVocabulary.memory_tip }}</p>
          <p v-if="currentVocabulary.common_error"><strong>常见错误：</strong>{{ currentVocabulary.common_error }}</p>
        </div>

        <div class="detail-block" v-if="currentVocabulary.senses.length">
          <h3>词性与义项</h3>
          <div v-for="sense in currentVocabulary.senses" :key="sense.id" class="sense-card">
            <div class="sense-head">
              <el-tag size="small" type="warning">
                {{ sense.part_of_speech || '未标注词性' }}
              </el-tag>
            </div>
            <p>{{ sense.meaning_zh }}</p>
            <p v-if="sense.meaning_en" class="sense-en">{{ sense.meaning_en }}</p>
            <p v-if="sense.grammar_pattern"><strong>语法搭配：</strong>{{ sense.grammar_pattern }}</p>
            <p v-if="sense.usage_note"><strong>义项说明：</strong>{{ sense.usage_note }}</p>
          </div>
        </div>

        <div class="detail-block" v-if="currentVocabulary.examples.length">
          <h3>例句</h3>
          <div v-for="example in currentVocabulary.examples" :key="example.id" class="example-card">
            <p class="example-en">{{ example.english_sentence }}</p>
            <p class="example-zh">{{ example.chinese_translation || '暂无中文解释' }}</p>
          </div>
        </div>

        <div class="detail-block">
          <h3>词根词缀</h3>
          <p><strong>词根：</strong>{{ currentVocabulary.word_root || '暂无' }}</p>
          <p><strong>前缀：</strong>{{ currentVocabulary.prefix || '暂无' }}</p>
          <p><strong>后缀：</strong>{{ currentVocabulary.suffix || '暂无' }}</p>
          <p><strong>说明：</strong>{{ currentVocabulary.morphology_note || '暂无' }}</p>
        </div>

        <div class="detail-block" v-if="currentVocabulary.forms.length">
          <h3>词形变化</h3>
          <div v-for="form in currentVocabulary.forms" :key="form.id" class="line-item">
            <span class="line-prefix">{{ formTypeLabel(form.form_type) }}</span>
            <span>{{ form.form_value }}{{ form.description ? `：${form.description}` : '' }}</span>
          </div>
        </div>

        <div class="detail-block" v-if="currentVocabulary.relations.length">
          <h3>关联词汇</h3>
          <div v-for="relation in currentVocabulary.relations" :key="relation.id" class="line-item">
            <span class="line-prefix">{{ relationTypeLabel(relation.relation_type) }}</span>
            <span>{{ relation.related_text }}{{ relation.note ? `：${relation.note}` : '' }}</span>
          </div>
        </div>

        <div class="detail-block" v-if="currentVocabulary.notes">
          <h3>补充说明</h3>
          <p>{{ currentVocabulary.notes }}</p>
        </div>
      </div>
    </el-dialog>

    <el-dialog v-model="questionDialogVisible" title="题目详情" width="76%">
      <div v-if="currentQuestion" class="dialog-body">
        <div class="detail-block" v-if="currentQuestion.group?.requires_material_first">
          <h3>阅读材料</h3>
          <p>{{ currentQuestion.group.material_text || currentQuestion.group.title || '当前题组未保存材料文本。' }}</p>
        </div>

        <div class="detail-block">
          <h3>题干</h3>
          <p>{{ currentQuestion.question_stem }}</p>
        </div>

        <div class="detail-block" v-if="currentQuestion.options.length">
          <h3>选项</h3>
          <div v-for="option in currentQuestion.options" :key="option.key" class="line-item">
            <span class="line-prefix">{{ option.key }}.</span>
            <span>{{ option.text }}</span>
          </div>
        </div>

        <div class="detail-block">
          <h3>答案</h3>
          <el-tag type="success">{{ currentQuestion.correct_answer || '暂无' }}</el-tag>
        </div>

        <div class="detail-block" v-if="currentQuestion.solution_thought">
          <h3>解题思路</h3>
          <p>{{ currentQuestion.solution_thought }}</p>
        </div>

        <div class="detail-block" v-if="currentQuestion.knowledge_points.length">
          <h3>知识点</h3>
          <div class="tag-wrap">
            <el-tag v-for="item in currentQuestion.knowledge_points" :key="item">
              {{ item }}
            </el-tag>
          </div>
        </div>

        <div class="detail-block" v-if="currentQuestion.error_analysis">
          <h3>选项分析</h3>
          <div v-for="(value, key) in currentQuestion.error_analysis" :key="key" class="line-item">
            <span class="line-prefix">{{ key }}</span>
            <span>{{ value }}</span>
          </div>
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
    radial-gradient(circle at top left, rgba(255, 208, 142, 0.34), transparent 28%),
    radial-gradient(circle at right top, rgba(90, 163, 255, 0.18), transparent 22%),
    linear-gradient(180deg, #f7efe0 0%, #f3f7fb 55%, #edf3f9 100%);
}

.hero-panel {
  display: grid;
  grid-template-columns: 1.2fr 1fr;
  gap: 20px;
  padding: 28px;
  border: 1px solid rgba(133, 109, 77, 0.12);
  border-radius: 28px;
  background: rgba(255, 255, 255, 0.78);
  box-shadow: 0 20px 44px rgba(91, 104, 133, 0.14);
  backdrop-filter: blur(10px);
}

.hero-copy h1,
.action-card h2,
.section-head h2,
.detail-block h3 {
  margin: 0;
  color: #20324b;
}

.eyebrow {
  margin: 0 0 10px;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.2em;
  color: #9f6c2d;
  text-transform: uppercase;
}

.hero-copy h1 {
  font-size: 40px;
  line-height: 1.1;
}

.hero-text {
  margin-top: 16px;
  max-width: 680px;
  color: #5d6981;
  line-height: 1.8;
}

.hero-actions {
  display: grid;
  gap: 16px;
}

.action-card {
  padding: 20px;
  border-radius: 22px;
  background: linear-gradient(180deg, #fffefb 0%, #f7f9fc 100%);
  border: 1px solid rgba(140, 151, 173, 0.16);
}

.action-head {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 14px;
}

.action-head p,
.section-head p,
.detail-block p,
.line-item {
  color: #506074;
}

.control-grid {
  display: grid;
  gap: 12px;
}

.button-row {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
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
  color: #7a8496;
}

.summary-value {
  margin: 0;
  font-size: 28px;
  font-weight: 700;
  color: #1f2e45;
}

.main-tabs {
  margin-top: 22px;
}

.content-card {
  border-radius: 24px;
  box-shadow: 0 16px 34px rgba(84, 94, 116, 0.08);
}

.section-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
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

.wide-control {
  min-width: 320px;
}

.short-control {
  width: 128px;
}

.summary-panels {
  display: grid;
  gap: 10px;
  margin-bottom: 16px;
}

.summary-alert {
  border-radius: 16px;
}

.data-table {
  width: 100%;
}

.pagination-row {
  display: flex;
  justify-content: flex-end;
  margin-top: 18px;
}

.dialog-body {
  display: grid;
  gap: 18px;
}

.dialog-head {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.detail-block p {
  margin: 0;
  line-height: 1.75;
}

.tag-wrap {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.line-item {
  display: flex;
  gap: 10px;
  margin-bottom: 8px;
  line-height: 1.7;
}

.line-prefix {
  min-width: 32px;
  font-weight: 700;
  color: #a56726;
}

.sense-card,
.example-card {
  padding: 14px 16px;
  margin-bottom: 10px;
  border-radius: 16px;
  background: #f7fafc;
  border: 1px solid #e4edf5;
}

.sense-head {
  margin-bottom: 8px;
}

.sense-en {
  margin-top: 6px;
  color: #768396;
}

.example-en {
  font-weight: 600;
  color: #243954;
}

.example-zh {
  margin-top: 6px;
}

code {
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 0.92em;
  color: #8f4f15;
  background: rgba(255, 226, 184, 0.46);
}

strong {
  color: #20324b;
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

  .wide-control,
  .short-control {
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

  .section-head,
  .action-head {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
