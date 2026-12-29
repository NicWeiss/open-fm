import { createRouter, createWebHistory } from 'vue-router'
import { auth } from './api'

const routes = [
  { path: '/', name: 'home', component: () => import('./views/HomeView.vue') },
  { path: '/history', name: 'history', component: () => import('./views/HistoryView.vue') },
  { path: '/top/:kind(tracks|artists|albums)', name: 'top', component: () => import('./views/TopView.vue') },
  { path: '/top', redirect: '/top/tracks' },
  { path: '/report', name: 'report', component: () => import('./views/WeeklyView.vue') },
  { path: '/year', name: 'year', component: () => import('./views/YearlyView.vue') },
  { path: '/import', name: 'import', component: () => import('./views/ImportView.vue') },
  { path: '/profile', name: 'profile', component: () => import('./views/ProfileView.vue') },

  // the last.fm authorization of the applications (www.last.fm/api/auth)
  { path: '/api/auth/:rest(.*)?', name: 'authorize', component: () => import('./views/AuthorizeView.vue') },

  { path: '/auth/login', name: 'login', component: () => import('./views/AuthView.vue'), meta: { public: true } },
  { path: '/auth/signup', name: 'signup', component: () => import('./views/AuthView.vue'), meta: { public: true } },
  { path: '/auth/restore', name: 'restore', component: () => import('./views/AuthView.vue'), meta: { public: true } },
  {
    path: '/auth/restore/:code',
    name: 'restore-password',
    component: () => import('./views/RestorePasswordView.vue'),
    meta: { public: true },
  },

  { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('./views/NotFoundView.vue'), meta: { public: true } },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: (to, from, saved) => saved || (to.path !== from.path ? { top: 0 } : undefined),
})

router.beforeEach((to) => {
  if (!to.meta.public && !auth.session) {
    return { name: 'login', query: { next: to.fullPath } }
  }
  if (to.meta.public && auth.session && to.name !== 'not-found') {
    return { name: 'home' }
  }
})

export default router
