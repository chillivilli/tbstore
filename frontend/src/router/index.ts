import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'home', component: () => import('@/pages/HomePage.vue') },
    { path: '/catalog', name: 'catalog', component: () => import('@/pages/CatalogPage.vue') },
    {
      path: '/products/:slug',
      name: 'product',
      component: () => import('@/pages/ProductPage.vue'),
      props: true,
    },
    { path: '/cart', name: 'cart', component: () => import('@/pages/CartPage.vue') },
    { path: '/checkout', name: 'checkout', component: () => import('@/pages/CheckoutPage.vue') },
    {
      path: '/orders/:number',
      name: 'order',
      component: () => import('@/pages/OrderPage.vue'),
      props: true,
    },
    { path: '/track', name: 'track', component: () => import('@/pages/TrackPage.vue') },
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('@/pages/NotFoundPage.vue'),
    },
  ],
  scrollBehavior(_to, _from, saved) {
    return saved ?? { top: 0 }
  },
})

export default router
