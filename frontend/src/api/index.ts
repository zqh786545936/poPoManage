import axios from 'axios'
import { ElMessage } from 'element-plus'

const api = axios.create({
  baseURL: '/api',
  timeout: 30000
})

const http = {
  get<T = any>(url: string, config?: any) {
    return api.get<any, T>(url, config)
  },
  post<T = any>(url: string, data?: any, config?: any) {
    return api.post<any, T>(url, data, config)
  }
}

api.interceptors.response.use(
  (response) => {
    const res = response.data
    if (res.code !== 200) {
      ElMessage.error(res.message || 'Request Error')
      return Promise.reject(new Error(res.message || 'Error'))
    }
    return res.data
  },
  (error) => {
    ElMessage.error(error.message || 'Network Error')
    return Promise.reject(error)
  }
)

export default api

// API functions
export const triggerScan = (payload?: { sub_dir?: string; school_stage?: string }) => {
  return http.post('/scan', payload ?? {})
}

export const getScanFolders = () => {
  return http.get('/scan/folders')
}

export const getTaskStatus = () => {
  return http.get('/tasks/status')
}

export const getPapers = (params?: { school_stage?: string }) => {
  return http.get('/papers', { params })
}

export const getRegions = () => {
  return http.get('/regions')
}

export const getQuestionTypes = (params?: { school_stage?: string }) => {
  return http.get('/question-types', { params })
}

export const getQuestions = (params: {
  word?: string
  region_code?: string
  school_stage?: string
  paper_id?: number | string
  question_type_code?: string
  page: number
  pageSize: number
}) => {
  return http.get('/questions', { params })
}

export const getQuestionDetail = (id: number | string) => {
  return http.get(`/questions/${id}`)
}

export const importVocabulary = (payload?: {
  dir?: string
  school_stage?: string
}) => {
  return http.post('/vocabulary/import', payload ?? {})
}

export const enrichVocabulary = (limit?: number) => {
  return http.post(`/vocabulary/enrich${typeof limit === 'number' ? `?limit=${limit}` : ''}`)
}

export const getVocabularyEntries = (params: {
  query?: string
  entry_type?: string
  school_stage?: string
  difficulty_code?: string
  page: number
  pageSize: number
}) => {
  return http.get('/vocabulary', { params })
}

export const getVocabularyEntry = (id: number | string) => {
  return http.get(`/vocabulary/${id}`)
}

export const createPracticeSession = (payload: {
  word?: string
  region_code?: string
  school_stage?: string
  paper_id?: number
  question_type_code?: string
  limit?: number
  shuffle_questions?: boolean
  shuffle_options?: boolean
}) => {
  return http.post('/practice-sessions', payload)
}

export const getPracticeSession = (id: number | string) => {
  return http.get(`/practice-sessions/${id}`)
}

export const submitPracticeSession = (
  id: number | string,
  payload: {
    answers: Array<{
      session_question_id: number
      session_option_id?: number
      answer?: string
    }>
  }
) => {
  return http.post(`/practice-sessions/${id}/submit`, payload)
}
