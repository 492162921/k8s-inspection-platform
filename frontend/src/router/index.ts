import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../store/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'landing', component: () => import('../views/Landing.vue') },
    { path: '/login', name: 'login', component: () => import('../views/Login.vue') },
    {
      path: '/app',
      component: () => import('../layouts/MainLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        { path: '', redirect: '/app/dashboard' },
        { path: 'dashboard', component: () => import('../views/Dashboard.vue') },
        { path: 'clusters', component: () => import('../views/Clusters.vue') },
        { path: 'rules', component: () => import('../views/Rules.vue') },
        { path: 'tasks', component: () => import('../views/Tasks.vue') },
        { path: 'alerts', component: () => import('../views/Alerts.vue') },
        { path: 'reports', component: () => import('../views/Reports.vue') },
      ],
    },
    { path: '/dashboard', redirect: '/app/dashboard' },
  ],
  scrollBehavior() {
    return { top: 0 }
  },
})

router.beforeEach((to) => {
  const auth = useAuthStore()
  if (to.meta.requiresAuth && !auth.isLoggedIn) {
    return '/login'
  }
  if (to.path === '/login' && auth.isLoggedIn) {
    return '/app/dashboard'
  }
})

export default router
