<template>
  <section class="hero">
    <div class="hero-inner">
      <div class="avatar">{{ (auth.user?.name || '?').slice(0, 1).toUpperCase() }}</div>
      <div class="who">
        <h1>{{ auth.user?.name }}</h1>
        <div class="since" v-if="overview?.first_at">
          прослушивания с {{ new Date(overview.first_at).toLocaleDateString('ru-RU', { day: 'numeric', month: 'long', year: 'numeric' }) }}
        </div>
      </div>
      <dl class="counters" v-if="overview">
        <div><dt>Прослушивания</dt><dd>{{ number(overview.scrobbles) }}</dd></div>
        <div><dt>Исполнители</dt><dd>{{ number(overview.artists) }}</dd></div>
        <div><dt>Альбомы</dt><dd>{{ number(overview.albums) }}</dd></div>
        <div><dt>Любимые</dt><dd>{{ number(overview.loved) }}</dd></div>
      </dl>
    </div>
  </section>

  <div class="page">
    <div v-if="overview && !overview.scrobbles" class="alert alert-info">
      Прослушиваний пока нет. Выпустите токен в <RouterLink to="/profile">профиле</RouterLink> и подключите скробблер
      или <RouterLink to="/import">импортируйте историю с last.fm</RouterLink>.
    </div>

    <div class="columns">
      <section class="card">
        <div class="section-title">
          <h2>Недавние прослушивания</h2>
          <RouterLink to="/history" class="more">Вся история →</RouterLink>
        </div>
        <div v-if="!recent" class="spinner" />
        <TrackList v-else :items="recent.items" :now-playing="recent.now_playing" @changed="loadRecent" />
      </section>

      <aside class="card">
        <div class="section-title">
          <h2>Исполнители</h2>
          <RouterLink :to="{ path: '/top/artists', query: { period: 'overall' } }" class="more">за всё время →</RouterLink>
        </div>
        <div v-if="!artists" class="spinner" />
        <RankList v-else :items="artists" kind="artists" compact />
      </aside>
    </div>

    <section class="card block">
      <div class="section-title">
        <h2>Альбомы за 7 дней</h2>
        <RouterLink :to="{ path: '/top/albums', query: { period: '7day' } }" class="more">Весь топ →</RouterLink>
      </div>
      <div v-if="!albums" class="spinner" />
      <AlbumGrid v-else :items="albums" />
    </section>

    <section class="card block">
      <div class="section-title">
        <h2>Лучшие композиции за 7 дней</h2>
        <RouterLink :to="{ path: '/top/tracks', query: { period: '7day' } }" class="more">Весь топ →</RouterLink>
      </div>
      <div v-if="!tracks" class="spinner" />
      <RankList v-else :items="tracks" kind="tracks" />
    </section>
  </div>
</template>

<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import TrackList from '../components/TrackList.vue'
import RankList from '../components/RankList.vue'
import AlbumGrid from '../components/AlbumGrid.vue'
import { api, auth } from '../api'
import { number } from '../format'

const overview = ref(null)
const recent = ref(null)
const artists = ref(null)
const albums = ref(null)
const tracks = ref(null)

async function loadRecent() {
  recent.value = await api.get('/stats/recent?limit=20')
}

const top = (kind, period, size) => api.get(`/stats/top/${kind}?period=${period}&per_page=${size}`).then((r) => r.items)

let timer
onMounted(() => {
  api.get('/stats/overview').then((r) => (overview.value = r))
  loadRecent()
  top('artists', 'overall', 10).then((r) => (artists.value = r))
  top('albums', '7day', 12).then((r) => (albums.value = r))
  top('tracks', '7day', 10).then((r) => (tracks.value = r))

  // "now playing" changes while the page is open
  timer = setInterval(() => document.visibilityState === 'visible' && loadRecent().catch(() => {}), 30000)
})
onUnmounted(() => clearInterval(timer))
</script>

<style scoped>
.hero {
  background: linear-gradient(120deg, #e5aa83 0%, #de6c20 70%, #c6550a 100%);
  color: #fff;
}

.hero-inner {
  max-width: 1180px;
  margin: 0 auto;
  padding: 30px 20px;
  display: flex;
  align-items: center;
  gap: 22px;
  flex-wrap: wrap;
}

.avatar {
  width: 84px;
  height: 84px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  background: rgba(255, 255, 255, 0.22);
  border: 3px solid rgba(255, 255, 255, 0.6);
  font-size: 36px;
  font-weight: 600;
}

.who {
  flex: 1;
  min-width: 180px;
}

.since {
  opacity: 0.85;
  font-size: 14px;
}

.counters {
  display: flex;
  gap: 30px;
  margin: 0;
}

.counters dt {
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.6px;
  opacity: 0.8;
}

.counters dd {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
}

.columns {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 360px;
  gap: 20px;
  align-items: start;
}

.block {
  margin-top: 20px;
}

@media (max-width: 1000px) {
  .columns {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 600px) {
  .counters {
    gap: 18px;
    flex-wrap: wrap;
  }

  .counters dd {
    font-size: 19px;
  }

  .avatar {
    width: 64px;
    height: 64px;
    font-size: 28px;
  }
}
</style>
