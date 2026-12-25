<template>
  <div class="tracks">
    <template v-for="group in groups" :key="group.key">
      <div v-if="grouped" class="day">{{ group.title }}</div>
      <div v-for="play in group.items" :key="play.now_playing ? 'now' : play.id" class="row" :class="{ now: play.now_playing }">
        <Cover :src="play.image_url" :name="play.album || play.artist" :size="40" />

        <button class="love" :class="{ loved: play.loved }" :title="play.loved ? 'Убрать из любимых' : 'В любимые'"
          @click="toggleLove(play)">
          <Icon name="heart" :size="16" />
        </button>

        <div class="title">
          <div class="track ellipsis">{{ play.track }}</div>
          <div class="artist ellipsis">{{ play.artist }}</div>
        </div>

        <div class="album ellipsis">{{ play.album }}</div>

        <div class="when">
          <span v-if="play.now_playing" class="playing"><span class="eq"><i /><i /><i /></span>Сейчас играет</span>
          <span v-else :title="dateTime(play.played_at, timezone)">
            {{ grouped ? time(play.played_at, timezone) : timeAgo(play.played_at, timezone) }}
          </span>
        </div>

        <button v-if="removable && !play.now_playing" class="remove" title="Удалить прослушивание" @click="remove(play)">
          <Icon name="trash" :size="16" />
        </button>
      </div>
    </template>
    <div v-if="!items.length && !nowPlaying" class="empty">{{ emptyText }}</div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import Cover from './Cover.vue'
import Icon from './Icon.vue'
import { api, auth } from '../api'
import { dateTime, dayKey, dayTitle, time, timeAgo } from '../format'

const props = defineProps({
  items: { type: Array, required: true },
  nowPlaying: { type: Object, default: null },
  grouped: { type: Boolean, default: false },
  removable: { type: Boolean, default: false },
  emptyText: { type: String, default: 'Пока нет прослушиваний' },
})
const emit = defineEmits(['changed'])

const timezone = computed(() => auth.user?.timezone)

const groups = computed(() => {
  const all = props.nowPlaying ? [props.nowPlaying, ...props.items] : props.items
  if (!props.grouped) return [{ key: 'all', items: all }]

  const result = []
  for (const play of all) {
    const key = play.now_playing ? 'now' : dayKey(play.played_at, timezone.value)
    let group = result[result.length - 1]
    if (!group || group.key !== key) {
      group = { key, title: play.now_playing ? 'Сейчас' : dayTitle(play.played_at, timezone.value), items: [] }
      result.push(group)
    }
    group.items.push(play)
  }
  return result
})

async function toggleLove(play) {
  const loved = !play.loved
  await api.post('/tracks/love', { track_id: play.track_id, loved })
  // the same track can be on the list many times
  for (const item of [props.nowPlaying, ...props.items]) {
    if (item && item.track_id === play.track_id) item.loved = loved
  }
}

async function remove(play) {
  if (!confirm(`Удалить прослушивание «${play.artist} — ${play.track}»?`)) return
  await api.delete(`/scrobbles/${play.id}`)
  emit('changed')
}
</script>

<style scoped>
.day {
  margin: 18px 0 4px;
  padding-bottom: 6px;
  border-bottom: 1px solid var(--line);
  font-size: 13px;
  font-weight: 600;
  color: var(--text-soft);
}

.day:first-child {
  margin-top: 0;
}

.row {
  display: grid;
  grid-template-columns: 40px 26px minmax(0, 2.2fr) minmax(0, 1.4fr) 140px 28px;
  align-items: center;
  gap: 10px;
  padding: 7px 8px;
  border-radius: 8px;
}

.row:hover {
  background: #faf7f4;
}

.row.now {
  background: var(--primary-faint);
}

.track {
  font-weight: 500;
}

.artist,
.album,
.when {
  color: var(--muted);
  font-size: 13px;
}

.when {
  text-align: right;
}

.love,
.remove {
  border: 0;
  background: transparent;
  padding: 4px;
  border-radius: 6px;
  color: #c9c9c9;
  cursor: pointer;
  display: grid;
  place-items: center;
}

.love:hover {
  color: var(--primary);
}

.love.loved {
  color: var(--primary);
}

.love.loved :deep(path) {
  fill: currentColor;
}

.remove {
  visibility: hidden;
}

.row:hover .remove {
  visibility: visible;
}

.remove:hover {
  color: var(--danger);
}

.playing {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--primary);
  font-weight: 500;
}

.eq {
  display: inline-flex;
  align-items: flex-end;
  gap: 2px;
  height: 12px;
}

.eq i {
  width: 3px;
  background: var(--primary);
  animation: eq 0.9s ease-in-out infinite;
}

.eq i:nth-child(2) {
  animation-delay: 0.2s;
}

.eq i:nth-child(3) {
  animation-delay: 0.4s;
}

@keyframes eq {
  0%,
  100% {
    height: 3px;
  }
  50% {
    height: 12px;
  }
}

@media (max-width: 700px) {
  .row {
    grid-template-columns: 40px 26px minmax(0, 1fr) auto;
  }

  .album,
  .remove {
    display: none;
  }

  .when {
    font-size: 12px;
  }
}
</style>
