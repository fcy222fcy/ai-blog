import { createRouter, createWebHistory } from 'vue-router'
import { useUserStore } from '../stores/user'

const routes = [
  {
    path: '/',
    name: 'Layout',
    component: () => import('../views/Layout.vue'),
    redirect: '/articles',
    meta: { requiresAuth: true },
    children: [
      {
        path: 'articles',
        name: 'Articles',
        component: () => import('../views/Articles.vue'),
        meta: { title: '文章列表', requiresAuth: true }
      },
      {
        path: 'articles/:id',
        name: 'ArticleDetail',
        component: () => import('../views/ArticleDetail.vue'),
        meta: { title: '文章详情', requiresAuth: true }
      },
      {
        path: 'write',
        name: 'Write',
        component: () => import('../views/Write.vue'),
        meta: { title: '写文章', requiresAuth: true }
      },
      {
        path: 'edit/:id',
        name: 'Edit',
        component: () => import('../views/Write.vue'),
        meta: { title: '编辑文章', requiresAuth: true }
      },
      {
        path: 'my-articles',
        name: 'MyArticles',
        component: () => import('../views/MyArticles.vue'),
        meta: { title: '我的文章', requiresAuth: true }
      }
    ]
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/Login.vue'),
    meta: { title: '登录', guest: true }
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('../views/Register.vue'),
    meta: { title: '注册', guest: true }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const userStore = useUserStore()
  
  // 已登录用户访问登录/注册页面，跳转到首页
  if (to.meta.guest && userStore.isLoggedIn) {
    next('/')
    return
  }
  
  // 需要登录的页面，未登录则跳转到登录页
  if (to.meta.requiresAuth && !userStore.isLoggedIn) {
    next('/login')
    return
  }
  
  next()
})

export default router
