import { createRouter, createWebHistory } from 'vue-router'
import WorkspaceDashboard from '../views/WorkspaceDashboard.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: WorkspaceDashboard
    }
  ]
})

export default router
