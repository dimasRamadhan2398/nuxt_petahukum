<template>
  <div>
    <div class="flex justify-between items-center mb-6">
      <h1 class="text-3xl font-bold text-gray-800">Legal Articles</h1>
      <button v-if="isAuthenticated" @click="triggerScrape" class="bg-blue-600 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded" :disabled="isScraping">
        {{ isScraping ? 'Scraping...' : 'Scrape Articles' }}
      </button>
    </div>

    <div v-if="pending" class="text-center py-4">Loading articles...</div>
    <div v-else-if="error" class="text-red-500 py-4">Error loading articles</div>

    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      <div v-for="article in articles" :key="article.ID" class="bg-white rounded shadow p-4 flex flex-col">
        <h2 class="text-xl font-semibold mb-2">{{ article.title }}</h2>
        <p class="text-sm text-gray-500 mb-2" v-if="article.category">Category: {{ article.category.name }}</p>
        <p class="text-gray-700 mb-4 flex-grow">{{ article.summary }}</p>
        <div class="mt-auto">
          <NuxtLink :to="`/articles/${article.ID}`" class="text-blue-600 hover:underline mb-2 block">Read full article</NuxtLink>
          <a v-if="article.is_scraped" :href="article.source_url" target="_blank" class="text-xs text-gray-400 hover:underline">Original Source: {{ article.source_site }}</a>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
const config = useRuntimeConfig()
const { isAuthenticated, token } = useAuth()
const isScraping = ref(false)

const { data, pending, error, refresh } = await useFetch(`${config.public.apiBase}/articles`)

const articles = computed(() => data.value?.data || [])

const triggerScrape = async () => {
  if (!isAuthenticated.value) return
  isScraping.value = true
  try {
    await $fetch(`${config.public.apiBase}/scrape/articles`, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${token.value}`
      }
    })
    alert('Scraping started. Please refresh after a moment.')
    setTimeout(refresh, 3000)
  } catch (err) {
    alert('Failed to trigger scraper')
  } finally {
    isScraping.value = false
  }
}
</script>
