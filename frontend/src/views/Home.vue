<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { triggerScan, getTaskStatus, getPapers, getQuestions, getQuestionDetail, getScanFolders } from '../api'

const activeTab = ref('word')
const searchWord = ref('')
const selectedPaper = ref('')
const selectedSchoolStage = ref('junior')
const scanSchoolStage = ref('junior')
const selectedScanFolder = ref('')
const scanFolders = ref<string[]>([])
const papers = ref<any[]>([])

const questions = ref<any[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

const isScanning = ref(false)
const scanTimer = ref<number | null>(null)

const dialogVisible = ref(false)
const currentQuestion = ref<any>(null)

// Methods
const handleScan = async () => {
  try {
    isScanning.value = true
    await triggerScan({
      sub_dir: selectedScanFolder.value,
      school_stage: scanSchoolStage.value
    })
    ElMessage.success('扫描任务已启动')
    startPollingStatus()
  } catch (error: any) {
    ElMessage.error(error.message || '启动失败')
    isScanning.value = false
  }
}

const fetchScanFolders = async () => {
  try {
    const res: any = await getScanFolders()
    scanFolders.value = Array.isArray(res) ? res : ['']
  } catch (error) {
    console.error('failed to get scan folders', error)
  }
}

const startPollingStatus = () => {
  if (scanTimer.value) clearInterval(scanTimer.value)
  scanTimer.value = window.setInterval(async () => {
    try {
      const res: any = await getTaskStatus()
      if (res.status === 'idle') {
        clearInterval(scanTimer.value!)
        isScanning.value = false
        ElMessage.success('扫描解析已完成')
        fetchPapers()
      } else {
        isScanning.value = true
      }
    } catch (e) {
      clearInterval(scanTimer.value!)
      isScanning.value = false
    }
  }, 3000)
}

const fetchPapers = async () => {
  try {
    const res: any = await getPapers({ school_stage: selectedSchoolStage.value })
    papers.value = res || []
  } catch (error) {
    console.error('获取试卷失败', error)
  }
}

const fetchQuestions = async () => {
  try {
    const params: any = { page: currentPage.value, pageSize: pageSize.value, school_stage: selectedSchoolStage.value }
    if (activeTab.value === 'word' && searchWord.value) {
      params.word = searchWord.value
    } else if (activeTab.value === 'paper' && selectedPaper.value) {
      params.paper_id = selectedPaper.value
    } else {
      questions.value = []
      total.value = 0
      return
    }

    const res: any = await getQuestions(params)
    questions.value = res.items || []
    total.value = res.total || 0
  } catch (error) {
    console.error('获取题目失败', error)
  }
}

const handleSearch = () => {
  currentPage.value = 1
  fetchQuestions()
}

const handleTabChange = () => {
  currentPage.value = 1
  questions.value = []
  total.value = 0
  if (activeTab.value === 'paper' && papers.value.length === 0) {
    fetchPapers()
  }
}

const handleStageChange = () => {
  selectedPaper.value = ''
  currentPage.value = 1
  questions.value = []
  total.value = 0
  fetchPapers()
}

const viewDetail = async (row: any) => {
  try {
    const res: any = await getQuestionDetail(row.id)
    currentQuestion.value = res
    dialogVisible.value = true
  } catch (error) {
    console.error('获取详情失败', error)
  }
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
  fetchQuestions()
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
  fetchQuestions()
}

onMounted(() => {
  fetchScanFolders()
  fetchPapers()
  // Check if already scanning
  getTaskStatus().then((res: any) => {
    if (res.status === 'processing') {
      isScanning.value = true
      selectedScanFolder.value = res.sub_dir || ''
      scanSchoolStage.value = res.school_stage || 'junior'
      startPollingStatus()
    }
  })
})

onUnmounted(() => {
  if (scanTimer.value) clearInterval(scanTimer.value)
})

</script>

<template>
  <div class="app-container">
    <el-card class="header-card">
      <div class="header-content">
        <div class="scan-controls">
          <el-select v-model="selectedScanFolder" style="width: 220px;">
            <el-option label="examData / 全部目录" value="" />
            <el-option v-for="folder in scanFolders.filter((item) => item)" :key="folder" :label="folder" :value="folder" />
          </el-select>
          <el-select v-model="scanSchoolStage" style="width: 120px;">
            <el-option label="初中" value="junior" />
            <el-option label="小学" value="primary" />
          </el-select>
        </div>
        <h2>试卷解析后台管理系统</h2>
        <el-button type="primary" :loading="isScanning" @click="handleScan">
          {{ isScanning ? '扫描解析中...' : '扫描并解析新试卷' }}
        </el-button>
      </div>
    </el-card>

    <el-card class="main-card">
      <div class="search-bar">
        <el-select v-model="selectedSchoolStage" style="width: 120px;" @change="handleStageChange">
          <el-option label="初中" value="junior" />
          <el-option label="小学" value="primary" />
        </el-select>
      </div>
      <el-tabs v-model="activeTab" @tab-change="handleTabChange">
        <el-tab-pane label="按单词查询" name="word">
          <div class="search-bar">
            <el-input
              v-model="searchWord"
              placeholder="请输入核心单词"
              style="width: 300px; margin-right: 10px;"
              @keyup.enter="handleSearch"
            />
            <el-button type="primary" @click="handleSearch">搜索</el-button>
          </div>
        </el-tab-pane>

        <el-tab-pane label="按试卷查询" name="paper">
          <div class="search-bar">
            <el-select
              v-model="selectedPaper"
              placeholder="请选择试卷"
              style="width: 300px; margin-right: 10px;"
              @change="handleSearch"
            >
              <el-option
                v-for="paper in papers"
                :key="paper.id"
                :label="paper.parsed_display_name || paper.original_file_name"
                :value="paper.id"
              >
                <span style="float: left">{{ paper.parsed_display_name || paper.original_file_name }}</span>
                <span style="float: right; color: #8492a6; font-size: 13px">
                  {{ paper.status }}
                </span>
              </el-option>
            </el-select>
          </div>
        </el-tab-pane>
      </el-tabs>

      <!-- Table -->
      <el-table :data="questions" border style="width: 100%; margin-top: 20px;">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="question_type_code" label="题型" width="120">
          <template #default="{ row }">
            <el-tag :type="row.question_type_code === 'single_choice' ? 'success' : 'warning'">
              {{ row.question_type_code === 'single_choice' ? '单项选择' : '语法填空' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="question_stem" label="题干摘要" show-overflow-tooltip />
        <el-table-column label="核心单词" width="200">
          <template #default="{ row }">
            <el-tag v-for="word in row.core_words" :key="word" size="small" style="margin-right: 4px;">
              {{ word }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100">
          <template #default="{ row }">
            <el-button link type="primary" @click="viewDetail(row)">详情</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- Pagination -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50]"
          layout="total, sizes, prev, pager, next"
          :total="total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- Detail Dialog -->
    <el-dialog v-model="dialogVisible" title="题目详情" width="60%">
      <div v-if="currentQuestion" class="detail-content">
        <div class="detail-item">
          <strong>题干：</strong>
          <p>{{ currentQuestion.question_stem }}</p>
        </div>
        
        <div class="detail-item" v-if="currentQuestion.options && currentQuestion.options.length">
          <strong>选项：</strong>
          <div v-for="opt in currentQuestion.options" :key="opt.key" class="option-line">
            <span>{{ opt.key }}. {{ opt.text }}</span>
          </div>
        </div>

        <div class="detail-item">
          <strong>标准答案：</strong>
          <el-tag type="success">{{ currentQuestion.correct_answer }}</el-tag>
        </div>

        <div class="detail-item">
          <strong>解析思路：</strong>
          <p>{{ currentQuestion.solution_thought }}</p>
        </div>

        <div class="detail-item" v-if="currentQuestion.error_analysis">
          <strong>错误分析：</strong>
          <div v-for="(val, key) in currentQuestion.error_analysis" :key="key" class="error-analysis-line">
            <el-tag type="danger" size="small">{{ key }}</el-tag> : {{ val }}
          </div>
        </div>

        <div class="detail-item">
          <strong>考点：</strong>
          <el-tag v-for="kp in currentQuestion.knowledge_points" :key="kp" class="mr-2">{{ kp }}</el-tag>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<style scoped>
.app-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}
.header-card {
  margin-bottom: 20px;
}
.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.scan-controls {
  display: flex;
  align-items: center;
  gap: 10px;
}
.header-content h2 {
  margin: 0;
  color: #303133;
}
.search-bar {
  margin: 10px 0;
  display: flex;
  align-items: center;
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
.detail-item {
  margin-bottom: 20px;
}
.detail-item strong {
  display: inline-block;
  margin-bottom: 8px;
  color: #303133;
}
.detail-item p {
  margin: 0;
  color: #606266;
  line-height: 1.6;
}
.option-line {
  margin-bottom: 5px;
  color: #606266;
}
.error-analysis-line {
  margin-bottom: 8px;
  color: #606266;
}
.mr-2 {
  margin-right: 8px;
}
</style>
