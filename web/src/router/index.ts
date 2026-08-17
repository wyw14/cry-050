import { createRouter, createWebHistory } from 'vue-router'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'overview', component: () => import('@/views/OverviewView.vue') },
    { path: '/incidents', name: 'incidents', component: () => import('@/views/IncidentsView.vue') },
    { path: '/incidents/:id', name: 'incident-detail', component: () => import('@/views/IncidentDetailView.vue') },
    { path: '/inspections', name: 'inspections', component: () => import('@/views/InspectionsView.vue') },
    { path: '/repairs', name: 'repairs', component: () => import('@/views/RepairsView.vue') },
    { path: '/recovery', name: 'recovery', component: () => import('@/views/RecoveryView.vue') },
    { path: '/alerts', name: 'alerts', component: () => import('@/views/AlertsView.vue') },
    { path: '/profiles', name: 'profiles', component: () => import('@/views/ProfilesView.vue') },
    { path: '/kitchens', name: 'kitchens', component: () => import('@/views/KitchensView.vue') }
  ]
})
