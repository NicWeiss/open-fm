<template>
  <AppHeader v-if="auth.session && !route.meta.public" />
  <main>
    <div v-if="loading" class="spinner" />
    <RouterView v-else :key="route.path" />
  </main>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import AppHeader from './components/AppHeader.vue'
import { auth, loadUser } from './api'

const route = useRoute()
const loading = ref(false)

// the profile is needed by all the pages (name, time zone)
watch(
  () => auth.session,
  async (session) => {
    if (!session || auth.user) return
    loading.value = true
    try {
      await loadUser()
    } catch {
      // 401 is handled by the api
    } finally {
      loading.value = false
    }
  },
  { immediate: true },
)
</script>
