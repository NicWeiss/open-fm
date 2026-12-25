<template>
  <div class="page">
    <div class="head">
      <h1>Топ {{ titles[kind] }}</h1>
      <div class="tabs">
        <RouterLink v-for="(title, key) in tabs" :key="key" :to="{ path: '/top/' + key, query: { period } }"
          :class="{ active: key === kind }">{{ title }}</RouterLink>
      </div>
    </div>

    <div class="tabs periods">
      <button v-for="p in periods" :key="p.value" :class="{ active: p.value === period }" @click="setPeriod(p.value)">
        {{ p.label }}
      </button>
    </div>

    <div class="card">
      <p v-if="data" class="muted small total">
        {{ number(data.total) }} {{ countWord }} · {{ periodLabel(period).toLowerCase() }}
      </p>
      <div v-if="loading && !data" class="spinner" />
      <div v-else-if="error" class="alert alert-error">{{ error }}</div>
      <template v-else-if="data">
        <AlbumGrid v-if="kind === 'albums' && view === 'grid'" :items="data.items" />
        <RankList v-else :items="data.items" :kind="kind" :max-count="maxCount" :class="{ dim: loading }" />
        <Pagination :page="data.page" :total-pages="data.total_pages" @change="goPage" />
      </template>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import RankList from '../components/RankList.vue'
import AlbumGrid from '../components/AlbumGrid.vue'
import Pagination from '../components/Pagination.vue'
import { api } from '../api'
import { number, periodLabel, periods } from '../format'

const route = useRoute()
const router = useRouter()

const tabs = { tracks: 'Композиции', artists: 'Исполнители', albums: 'Альбомы' }
const titles = { tracks: 'композиций', artists: 'исполнителей', albums: 'альбомов' }

const kind = computed(() => route.params.kind)
const period = computed(() => route.query.period || '7day')
const view = computed(() => (kind.value === 'albums' ? 'grid' : 'list'))

const countWord = computed(() => ({ tracks: 'композиций', artists: 'исполнителей', albums: 'альбомов' })[kind.value])

const data = ref(null)
const maxCount = ref(0)
const loading = ref(false)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  const page = Number(route.query.page) || 1
  try {
    const result = await api.get(`/stats/top/${kind.value}?period=${period.value}&page=${page}&per_page=50`)
    data.value = result
    if (page === 1) maxCount.value = result.items[0]?.count || 0
    else if (!maxCount.value) {
      const first = await api.get(`/stats/top/${kind.value}?period=${period.value}&per_page=1`)
      maxCount.value = first.items[0]?.count || 0
    }
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

watch(() => [route.params.kind, route.query.period, route.query.page], load, { immediate: true })

function setPeriod(value) {
  maxCount.value = 0
  router.push({ query: { period: value } })
}

function goPage(page) {
  router.push({ query: { ...route.query, page } })
  window.scrollTo({ top: 0 })
}
</script>

<style scoped>
.head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px;
  margin-bottom: 14px;
}

.periods {
  margin-bottom: 18px;
}

.total {
  margin: 0 0 12px;
}

.dim {
  opacity: 0.5;
}
</style>
