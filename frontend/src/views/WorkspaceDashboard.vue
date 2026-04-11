<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  deleteVocabularyEntry,
  enrichVocabularyEntries,
  enrichVocabularyEntry,
  generateVocabularyAudio,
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

const activeTab = ref<'vocabulary' | 'questions'>('vocabulary')
const selectedSchoolStage = ref<'junior' | 'primary'>('junior')
const scanSchoolStage = ref<'junior' | 'primary'>('junior')
const selectedScanFolder = ref('')
const scanFolders = ref<string[]>([])
const papers = ref<any[]>([])
const isScanning = ref(false)
const scanTimer = ref<number | null>(null)

const questionSearchMode = ref<'word' | 'paper'>('word')
const questionKeyword = ref('')
const selectedPaper = ref<number | ''>('')
const questions = ref<any[]>([])
const questionTotal = ref(0)
const questionPage = ref(1)
const questionPageSize = ref(10)
const questionDialogVisible = ref(false)
const currentQuestion = ref<any>(null)

const vocabularyDir = ref('ju')
const vocabularyStage = ref<'junior' | 'primary'>('junior')
const vocabularyQuery = ref('')
const vocabularyEntryType = ref('')
const vocabularyDifficulty = ref('')
const vocabularyRows = ref<any[]>([])
const vocabularyTotal = ref(0)
const vocabularyPage = ref(1)
const vocabularyPageSize = ref(10)
const vocabularyDialogVisible = ref(false)
const currentVocabulary = ref<any>(null)
const lastImportSummary = ref<any>(null)
const lastEnrichSummary = ref<any>(null)
const lastAudioSummary = ref<any>(null)
const isImportingVocabulary = ref(false)
const isEnrichingVocabulary = ref(false)
const isGeneratingAudio = ref(false)
const enrichingIds = ref<number[]>([])
const deletingIds = ref<number[]>([])

const currentVocabularyIds = computed(() => vocabularyRows.value.map((item) => item.id))
const pendingVocabularyIds = computed(() =>
  vocabularyRows.value
    .filter((item) => !item.enrichment_status || item.enrichment_status === 'pending')
    .map((item) => item.id)
)
const stageLabel = (v: string) => ({ primary: '小学', junior: '初中', all: '通用' }[v] || v || '未标注')
const entryTypeLabel = (v: string) => (v === 'phrase' ? '短语' : '单词')
const questionTypeLabel = (v: string) => ({ single_choice: '单项选择', grammar_fill: '语法填空', reading_comprehension: '阅读理解', cloze: '完形填空' }[v] || v || '未知题型')
const relationTypeLabel = (v: string) => ({ synonym: '近义词', antonym: '反义词', phrase: '相关短语', collocation: '固定搭配', derivative: '派生词', confusable: '易混词' }[v] || v || '其他')
const formTypeLabel = (v: string) => ({ plural: '复数', third_person_singular: '第三人称单数', past_tense: '过去式', past_participle: '过去分词', present_participle: '现在分词', comparative: '比较级', superlative: '最高级', noun_form: '名词形式', verb_form: '动词形式', adjective_form: '形容词形式', adverb_form: '副词形式' }[v] || v || '其他')
const enrichStatusLabel = (v: string) => ({ pending: '未补全', success: '补全成功', failed: '补全失败' }[v] || '未补全')
const enrichStatusType = (v: string) => ({ pending: 'info', success: 'success', failed: 'danger' }[v] || 'info')
const difficultyTagType = (v: string) => ({ primary_core: 'success', junior_foundation: 'primary', junior_core: 'warning', senior_extension: 'danger' }[v] || 'info')
const hasAudio = (row: any) => (row.audio_assets || []).some((item: any) => item.status === 'success' && item.public_url)
const isEntryEnriching = (id: number) => enrichingIds.value.includes(id)
const isEntryDeleting = (id: number) => deletingIds.value.includes(id)

const fetchScanFolders = async () => {
  try { scanFolders.value = (await getScanFolders()) || [] } catch (error) { console.error(error) }
}
const fetchPapers = async () => {
  try { papers.value = (await getPapers({ school_stage: selectedSchoolStage.value })) || [] } catch (error) { console.error(error) }
}
const fetchQuestions = async () => {
  const params: Record<string, unknown> = { page: questionPage.value, pageSize: questionPageSize.value, school_stage: selectedSchoolStage.value }
  if (questionSearchMode.value === 'word') {
    if (!questionKeyword.value.trim()) return void ((questions.value = []), (questionTotal.value = 0))
    params.word = questionKeyword.value.trim()
  } else {
    if (!selectedPaper.value) return void ((questions.value = []), (questionTotal.value = 0))
    params.paper_id = selectedPaper.value
  }
  const result = await getQuestions(params as never)
  questions.value = result?.items || []
  questionTotal.value = result?.total || 0
}
const fetchVocabulary = async () => {
  const result = await getVocabularyEntries({
    query: vocabularyQuery.value.trim() || undefined,
    entry_type: vocabularyEntryType.value || undefined,
    school_stage: vocabularyStage.value,
    difficulty_code: vocabularyDifficulty.value || undefined,
    page: vocabularyPage.value,
    pageSize: vocabularyPageSize.value
  })
  vocabularyRows.value = result?.items || []
  vocabularyTotal.value = result?.total || 0
}
const refreshCurrentVocabulary = async () => {
  if (currentVocabulary.value) currentVocabulary.value = await getVocabularyEntry(currentVocabulary.value.id)
}
const stopPollingStatus = () => {
  if (scanTimer.value !== null) { window.clearInterval(scanTimer.value); scanTimer.value = null }
}
const startPollingStatus = () => {
  stopPollingStatus()
  scanTimer.value = window.setInterval(async () => {
    try {
      const result = await getTaskStatus()
      if (result?.status === 'processing') return
      stopPollingStatus()
      isScanning.value = false
      await fetchPapers()
      ElMessage.success('试卷扫描完成')
    } catch (error) {
      console.error(error)
      stopPollingStatus()
      isScanning.value = false
    }
  }, 3000)
}

const handleScan = async () => {
  try {
    isScanning.value = true
    await triggerScan({ sub_dir: selectedScanFolder.value || undefined, school_stage: scanSchoolStage.value })
    ElMessage.success('已启动试卷扫描任务')
    startPollingStatus()
  } catch (error) {
    console.error(error)
    isScanning.value = false
    ElMessage.error('启动扫描失败')
  }
}
const handleQuestionStageChange = async () => {
  selectedPaper.value = ''
  questionPage.value = 1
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
    lastImportSummary.value = await importVocabulary({ dir: vocabularyDir.value.trim() || undefined, school_stage: vocabularyStage.value })
    ElMessage.success('单词同步完成')
    await fetchVocabulary()
  } catch (error) {
    console.error(error)
    ElMessage.error('同步单词失败')
  } finally {
    isImportingVocabulary.value = false
  }
}
const handleBatchEnrich = async () => {
  if (!pendingVocabularyIds.value.length) return ElMessage.warning('当前列表没有待补全的单词')
  try {
    isEnrichingVocabulary.value = true
    lastEnrichSummary.value = await enrichVocabularyEntries({ entry_ids: pendingVocabularyIds.value, limit: pendingVocabularyIds.value.length, retry_failed: false, auto_generate_audio: false })
    ElMessage.success(`补全完成：成功 ${lastEnrichSummary.value.updated}，失败 ${lastEnrichSummary.value.failed}，跳过 ${lastEnrichSummary.value.skipped}`)
    await fetchVocabulary()
    await refreshCurrentVocabulary()
  } catch (error) {
    console.error(error)
    ElMessage.error('批量补全失败')
  } finally {
    isEnrichingVocabulary.value = false
  }
}
const handleBatchAudio = async () => {
  if (!currentVocabularyIds.value.length) return ElMessage.warning('当前列表没有可补音频的单词')
  try {
    isGeneratingAudio.value = true
    lastAudioSummary.value = await generateVocabularyAudio({ entry_ids: currentVocabularyIds.value, limit: currentVocabularyIds.value.length, accent: 'us', include_examples: true, only_missing_audio: true })
    ElMessage.success(`音频完成：单词 ${lastAudioSummary.value.word_audio_generated}，例句 ${lastAudioSummary.value.example_audio_generated}`)
    await fetchVocabulary()
    await refreshCurrentVocabulary()
  } catch (error) {
    console.error(error)
    ElMessage.error('批量补音频失败')
  } finally {
    isGeneratingAudio.value = false
  }
}
const handleSingleEnrich = async (row: any) => {
  if (isEntryEnriching(row.id)) return
  enrichingIds.value = [...enrichingIds.value, row.id]
  try {
    const result = await enrichVocabularyEntry(row.id)
    lastEnrichSummary.value = result.summary
    if (currentVocabulary.value?.id === row.id) currentVocabulary.value = result.entry
    ElMessage.success(`已补全 ${row.lemma} 的单词信息`)
  } catch (error) {
    console.error(error)
    ElMessage.error(`补全 ${row.lemma} 失败`)
  } finally {
    enrichingIds.value = enrichingIds.value.filter((item) => item !== row.id)
    await fetchVocabulary()
    await refreshCurrentVocabulary()
  }
}
const showFailureReason = (row: any) => {
  ElMessageBox.alert(row.enrichment_error || '暂无失败原因', '补全失败原因', { confirmButtonText: '知道了' })
}
const viewQuestionDetail = async (row: any) => {
  currentQuestion.value = await getQuestionDetail(row.id)
  questionDialogVisible.value = true
}
const viewVocabularyDetail = async (row: any) => {
  currentVocabulary.value = await getVocabularyEntry(row.id)
  vocabularyDialogVisible.value = true
}
const handleDeleteVocabulary = async (row: any) => {
  if (isEntryDeleting(row.id)) return
  try {
    await ElMessageBox.confirm(`确认删除词条“${row.lemma}”？删除后会从词库列表中隐藏，但不会物理清除数据库记录。`, '删除词条', {
      type: 'warning',
      confirmButtonText: '确认删除',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }

  deletingIds.value = [...deletingIds.value, row.id]
  try {
    await deleteVocabularyEntry(row.id)
    if (currentVocabulary.value?.id === row.id) {
      currentVocabulary.value = null
      vocabularyDialogVisible.value = false
    }
    ElMessage.success(`已删除 ${row.lemma}`)
    if (vocabularyRows.value.length === 1 && vocabularyPage.value > 1) {
      vocabularyPage.value -= 1
    }
    await fetchVocabulary()
  } catch (error) {
    console.error(error)
    ElMessage.error(`删除 ${row.lemma} 失败`)
  } finally {
    deletingIds.value = deletingIds.value.filter((item) => item !== row.id)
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
    console.error(error)
  }
})
onUnmounted(stopPollingStatus)
</script>

<template>
  <div class="page-shell">
    <section class="hero">
      <div>
        <p class="eyebrow">Exam Data Workspace</p>
        <h1>题库检索与单词补全</h1>
        <p class="desc">已补全词条仍可正常查询和查看详情。列表页的补全全部只处理未补全词条；补全成功的词条不再显示补全按钮，失败词条仍可手动重试并查看失败原因。</p>
      </div>
      <div class="hero-cards">
        <el-card shadow="never">
          <div class="card-head"><h3>试卷扫描</h3><el-tag :type="isScanning ? 'warning' : 'success'">{{ isScanning ? '扫描中' : '空闲' }}</el-tag></div>
          <div class="controls">
            <el-select v-model="selectedScanFolder" placeholder="选择 examData 子目录"><el-option label="全部目录" value="" /><el-option v-for="folder in scanFolders" :key="folder" :label="folder" :value="folder" /></el-select>
            <el-select v-model="scanSchoolStage"><el-option label="初中" value="junior" /><el-option label="小学" value="primary" /></el-select>
            <el-button type="primary" :loading="isScanning" @click="handleScan">{{ isScanning ? '扫描进行中...' : '开始扫描试卷' }}</el-button>
          </div>
        </el-card>
        <el-card shadow="never">
          <div class="card-head"><h3>词库同步</h3><el-tag type="info">{{ stageLabel(vocabularyStage) }}</el-tag></div>
          <div class="controls">
            <el-input v-model="vocabularyDir" placeholder="dict 子目录，例如 ju" />
            <el-select v-model="vocabularyStage"><el-option label="初中" value="junior" /><el-option label="小学" value="primary" /></el-select>
            <el-button type="success" :loading="isImportingVocabulary" @click="handleImportVocabulary">同步单词</el-button>
          </div>
        </el-card>
      </div>
    </section>

    <el-tabs v-model="activeTab" class="tabs">
      <el-tab-pane label="单词库" name="vocabulary">
        <el-card shadow="never">
          <div class="toolbar">
            <el-input v-model="vocabularyQuery" class="grow" placeholder="搜索单词或短语" @keyup.enter="handleVocabularySearch" />
            <el-select v-model="vocabularyEntryType" clearable placeholder="类型"><el-option label="单词" value="word" /><el-option label="短语" value="phrase" /></el-select>
            <el-select v-model="vocabularyStage"><el-option label="初中" value="junior" /><el-option label="小学" value="primary" /></el-select>
            <el-select v-model="vocabularyDifficulty" clearable placeholder="难度"><el-option label="小学核心" value="primary_core" /><el-option label="初中基础" value="junior_foundation" /><el-option label="初中核心" value="junior_core" /><el-option label="高中拓展" value="senior_extension" /><el-option label="超纲" value="beyond_curriculum" /></el-select>
            <el-button type="primary" @click="handleVocabularySearch">查询词库</el-button>
            <el-button type="warning" :loading="isEnrichingVocabulary" @click="handleBatchEnrich">补全全部</el-button>
            <el-button type="success" :loading="isGeneratingAudio" @click="handleBatchAudio">补全音频</el-button>
          </div>

          <el-alert v-if="lastImportSummary" type="success" :closable="false" show-icon>最近同步：新增单词 {{ lastImportSummary.new_words_saved }} 个，新增短语 {{ lastImportSummary.new_phrases_saved }} 个。</el-alert>
          <el-alert v-if="lastEnrichSummary" type="warning" :closable="false" show-icon>最近补全：选中 {{ lastEnrichSummary.selected }}，成功 {{ lastEnrichSummary.updated }}，失败 {{ lastEnrichSummary.failed }}，跳过 {{ lastEnrichSummary.skipped }}。</el-alert>
          <el-alert v-if="lastAudioSummary" type="info" :closable="false" show-icon>最近音频：单词 {{ lastAudioSummary.word_audio_generated }}，例句 {{ lastAudioSummary.example_audio_generated }}，跳过 {{ lastAudioSummary.skipped }}。</el-alert>

          <el-table :data="vocabularyRows" border class="mt">
            <el-table-column prop="lemma" label="词条" min-width="140" />
            <el-table-column label="类型" width="90"><template #default="{ row }"><el-tag type="info">{{ entryTypeLabel(row.entry_type) }}</el-tag></template></el-table-column>
            <el-table-column prop="primary_pos" label="词性" width="90" />
            <el-table-column label="难度" width="120"><template #default="{ row }"><el-tag :type="difficultyTagType(row.difficulty_code)">{{ row.difficulty_label || row.difficulty_code || '待补全' }}</el-tag></template></el-table-column>
            <el-table-column label="补全状态" width="120"><template #default="{ row }"><el-tag :type="enrichStatusType(row.enrichment_status)">{{ enrichStatusLabel(row.enrichment_status) }}</el-tag></template></el-table-column>
            <el-table-column label="音频" width="90"><template #default="{ row }"><el-tag :type="hasAudio(row) ? 'success' : 'info'">{{ hasAudio(row) ? '已生成' : '暂无' }}</el-tag></template></el-table-column>
            <el-table-column prop="definition_summary" label="释义摘要" min-width="220" show-overflow-tooltip />
            <el-table-column label="操作" min-width="220" fixed="right">
              <template #default="{ row }">
                <div class="ops">
                  <el-button link type="primary" @click="viewVocabularyDetail(row)">详情</el-button>
                  <el-button v-if="row.enrichment_status !== 'success'" link type="warning" :loading="isEntryEnriching(row.id)" @click="handleSingleEnrich(row)">补全</el-button>
                  <el-button link type="danger" :loading="isEntryDeleting(row.id)" @click="handleDeleteVocabulary(row)">删除</el-button>
                  <el-button v-if="row.enrichment_status === 'failed'" link type="danger" @click="showFailureReason(row)">失败原因</el-button>
                </div>
              </template>
            </el-table-column>
          </el-table>

          <div class="pager"><el-pagination v-model:current-page="vocabularyPage" v-model:page-size="vocabularyPageSize" :page-sizes="[10, 20, 50]" layout="total, sizes, prev, pager, next" :total="vocabularyTotal" @current-change="fetchVocabulary" @size-change="handleVocabularySearch" /></div>
        </el-card>
      </el-tab-pane>

      <el-tab-pane label="题目检索" name="questions">
        <el-card shadow="never">
          <div class="toolbar">
            <el-radio-group v-model="questionSearchMode"><el-radio-button label="word">按考点词</el-radio-button><el-radio-button label="paper">按试卷</el-radio-button></el-radio-group>
            <el-select v-model="selectedSchoolStage" @change="handleQuestionStageChange"><el-option label="初中" value="junior" /><el-option label="小学" value="primary" /></el-select>
            <template v-if="questionSearchMode === 'word'"><el-input v-model="questionKeyword" class="grow" placeholder="输入核心词" @keyup.enter="handleQuestionSearch" /><el-button type="primary" @click="handleQuestionSearch">搜索题目</el-button></template>
            <template v-else><el-select v-model="selectedPaper" class="grow" placeholder="选择试卷" @change="handleQuestionSearch"><el-option v-for="paper in papers" :key="paper.id" :label="paper.parsed_display_name || paper.original_file_name" :value="paper.id" /></el-select></template>
          </div>
          <el-table :data="questions" border class="mt">
            <el-table-column prop="question_no" label="题号" width="88" />
            <el-table-column label="题型" width="130"><template #default="{ row }"><el-tag>{{ questionTypeLabel(row.question_type_code) }}</el-tag></template></el-table-column>
            <el-table-column label="题干" min-width="360" show-overflow-tooltip><template #default="{ row }">{{ row.question_stem }}</template></el-table-column>
            <el-table-column label="核心词" min-width="200"><template #default="{ row }"><div class="ops"><el-tag v-for="word in row.core_words" :key="word" size="small">{{ word }}</el-tag></div></template></el-table-column>
            <el-table-column label="操作" width="100" fixed="right"><template #default="{ row }"><el-button link type="primary" @click="viewQuestionDetail(row)">详情</el-button></template></el-table-column>
          </el-table>
          <div class="pager"><el-pagination v-model:current-page="questionPage" v-model:page-size="questionPageSize" :page-sizes="[10, 20, 50]" layout="total, sizes, prev, pager, next" :total="questionTotal" @current-change="fetchQuestions" @size-change="handleQuestionSearch" /></div>
        </el-card>
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="vocabularyDialogVisible" title="单词详情" width="72%">
      <div v-if="currentVocabulary" class="detail">
        <div><h3>{{ currentVocabulary.lemma }}</h3><div class="ops"><el-tag type="info">{{ entryTypeLabel(currentVocabulary.entry_type) }}</el-tag><el-tag :type="enrichStatusType(currentVocabulary.enrichment_status)">{{ enrichStatusLabel(currentVocabulary.enrichment_status) }}</el-tag><el-tag v-if="currentVocabulary.primary_pos" type="warning">{{ currentVocabulary.primary_pos }}</el-tag></div></div>
        <div v-if="currentVocabulary.enrichment_status === 'failed'"><h4>补全失败原因</h4><p>{{ currentVocabulary.enrichment_error || '暂无失败原因' }}</p></div>
        <div><h4>释义摘要</h4><p>{{ currentVocabulary.definition_summary || '暂无' }}</p></div>
        <div v-if="currentVocabulary.phonetic_uk || currentVocabulary.phonetic_us || currentVocabulary.usage_note || currentVocabulary.memory_tip || currentVocabulary.common_error"><h4>学习信息</h4><p v-if="currentVocabulary.phonetic_uk">英式音标：{{ currentVocabulary.phonetic_uk }}</p><p v-if="currentVocabulary.phonetic_us">美式音标：{{ currentVocabulary.phonetic_us }}</p><p v-if="currentVocabulary.usage_note">用法说明：{{ currentVocabulary.usage_note }}</p><p v-if="currentVocabulary.memory_tip">记忆提示：{{ currentVocabulary.memory_tip }}</p><p v-if="currentVocabulary.common_error">常见错误：{{ currentVocabulary.common_error }}</p></div>
        <div v-if="currentVocabulary.audio_assets?.length"><h4>音频</h4><div v-for="asset in currentVocabulary.audio_assets" :key="asset.id" class="box"><p>{{ asset.audio_type === 'word_pronunciation' ? '单词发音' : '例句发音' }}：{{ asset.text_content }}</p><audio v-if="asset.public_url" :src="asset.public_url" controls preload="none" class="audio" /><p v-else-if="asset.error_message">{{ asset.error_message }}</p></div></div>
        <div v-if="currentVocabulary.senses?.length"><h4>词性与义项</h4><div v-for="sense in currentVocabulary.senses" :key="sense.id" class="box"><p><strong>{{ sense.part_of_speech || '未标注词性' }}</strong> {{ sense.meaning_zh }}</p><p v-if="sense.meaning_en">{{ sense.meaning_en }}</p><p v-if="sense.grammar_pattern">语法搭配：{{ sense.grammar_pattern }}</p><p v-if="sense.usage_note">义项说明：{{ sense.usage_note }}</p></div></div>
        <div v-if="currentVocabulary.examples?.length"><h4>例句</h4><div v-for="example in currentVocabulary.examples" :key="example.id" class="box"><p><strong>{{ example.english_sentence }}</strong></p><p>{{ example.chinese_translation || '暂无中文解释' }}</p></div></div>
        <div><h4>词根词缀</h4><p>词根：{{ currentVocabulary.word_root || '暂无' }}</p><p>前缀：{{ currentVocabulary.prefix || '暂无' }}</p><p>后缀：{{ currentVocabulary.suffix || '暂无' }}</p><p>说明：{{ currentVocabulary.morphology_note || '暂无' }}</p></div>
        <div v-if="currentVocabulary.forms?.length"><h4>词形变化</h4><div v-for="form in currentVocabulary.forms" :key="form.id" class="row"><span>{{ formTypeLabel(form.form_type) }}</span><span>{{ form.form_value }}{{ form.description ? `（${form.description}）` : '' }}</span></div></div>
        <div v-if="currentVocabulary.relations?.length"><h4>关联词汇</h4><div v-for="relation in currentVocabulary.relations" :key="relation.id" class="row"><span>{{ relationTypeLabel(relation.relation_type) }}</span><span>{{ relation.related_text }}{{ relation.note ? `（${relation.note}）` : '' }}</span></div></div>
        <div v-if="currentVocabulary.notes"><h4>补充说明</h4><p>{{ currentVocabulary.notes }}</p></div>
      </div>
    </el-dialog>

    <el-dialog v-model="questionDialogVisible" title="题目详情" width="72%">
      <div v-if="currentQuestion" class="detail"><div v-if="currentQuestion.group?.requires_material_first"><h4>阅读材料</h4><p>{{ currentQuestion.group.material_text || currentQuestion.group.title || '当前题组未保存材料文本。' }}</p></div><div><h4>题干</h4><p>{{ currentQuestion.question_stem }}</p></div><div v-if="currentQuestion.options?.length"><h4>选项</h4><div v-for="option in currentQuestion.options" :key="option.key" class="row"><span>{{ option.key }}.</span><span>{{ option.text }}</span></div></div><div><h4>答案</h4><el-tag type="success">{{ currentQuestion.correct_answer || '暂无' }}</el-tag></div><div v-if="currentQuestion.solution_thought"><h4>解题思路</h4><p>{{ currentQuestion.solution_thought }}</p></div><div v-if="currentQuestion.knowledge_points?.length"><h4>知识点</h4><div class="ops"><el-tag v-for="item in currentQuestion.knowledge_points" :key="item">{{ item }}</el-tag></div></div><div v-if="currentQuestion.error_analysis"><h4>选项分析</h4><div v-for="(value, key) in currentQuestion.error_analysis" :key="key" class="row"><span>{{ key }}</span><span>{{ value }}</span></div></div></div>
    </el-dialog>
  </div>
</template>

<style scoped>
.page-shell { min-height: 100vh; padding: 24px; background: linear-gradient(180deg, #f7efe0 0%, #f3f7fb 55%, #edf3f9 100%); }
.hero { display: grid; grid-template-columns: 1.1fr 1fr; gap: 20px; padding: 24px; border: 1px solid rgba(133, 109, 77, .12); border-radius: 24px; background: rgba(255,255,255,.82); box-shadow: 0 16px 34px rgba(91,104,133,.12); }
.eyebrow { margin: 0 0 10px; font-size: 12px; font-weight: 700; letter-spacing: .18em; color: #9f6c2d; text-transform: uppercase; }
.desc, p { color: #55657a; line-height: 1.7; }
.hero-cards, .controls, .detail { display: grid; gap: 12px; }
.card-head, .toolbar, .row, .ops { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; }
.toolbar { margin-bottom: 16px; }
.grow { min-width: 280px; flex: 1; }
.tabs { margin-top: 20px; }
.mt { margin-top: 12px; }
.pager { display: flex; justify-content: flex-end; margin-top: 16px; }
.box { padding: 12px 14px; border: 1px solid #e4edf5; border-radius: 12px; background: #f7fafc; }
.audio { width: 100%; margin-top: 8px; }
@media (max-width: 960px) { .hero { grid-template-columns: 1fr; } .grow { min-width: 0; width: 100%; } }
</style>
