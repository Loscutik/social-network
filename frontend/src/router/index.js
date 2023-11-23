import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '../views/HomeView.vue'
import ProfileView from '../views/ProfileView.vue';
import PageNotFound from '../views/PageNotFound.vue';
import LoginView from '../views/LoginView.vue';
import RegisterView from '../views/RegisterView.vue';
import auth from '../middleware/auth.js';
import checkAuth from '../middleware/auth.js';

const loggedIn = true

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/:catchAll(.*)*',
      name: "PageNotFound",
      component: PageNotFound,
      
    },
    {
      path: '/',
      name: 'home',
      component: HomeView,
      /*meta: {
        middleware: auth,
      }*/
    },
    {
      path: '/profile',
      name: 'profile',
      // route level code-splitting
      // this generates a separate chunk (About.[hash].js) for this route
      // which is lazy-loaded when the route is visited.
      component: ProfileView,
      /*meta: {
        middleware: auth,
      }*/
    },
    {
      path: '/login',
      name: 'login',
      component: LoginView,
    },
    {
      path: '/register',
      name: 'register',
      component: RegisterView,
    },
  ]
})

router.beforeEach(async function (to, from) {
  console.log(from, to)
  if (to.path!="/login" && to.path!="/register") {
    const authenticated = await checkAuth()
    console.log(authenticated)
    if (!authenticated) return '/login'
  } else {
    const authenticated = await checkAuth()
    console.log(authenticated)
    if (authenticated) return '/'
  }
})



export default router


