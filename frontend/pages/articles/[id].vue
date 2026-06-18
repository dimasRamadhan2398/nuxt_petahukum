<template>
  <div v-if="article" class="max-w-3xl mx-auto bg-white rounded shadow p-6">
    <h1 class="text-3xl font-bold mb-4">{{ article.title }}</h1>
    <p class="text-sm text-gray-500 mb-6" v-if="article.category">Category: {{ article.category.name }}</p>

    <div class="prose max-w-none" v-html="article.content"></div>

    <div class="mt-8 pt-4 border-t">
      <NuxtLink to="/articles" class="text-blue-600 hover:underline">&larr; Back to Articles</NuxtLink>
    </div>
  </div>
  <div v-else class="text-center py-4">Article not found</div>
</template>

<script setup>
const config = useRuntimeConfig()
const route = useRoute()
const articleId = route.params.id

// In a real app we'd have a specific endpoint for single articles.
// For now, we fetch all and find the right one.
const { data } = await useFetch(`${config.public.apiBase}/articles`)

const article = computed(() => {
  const articles = data.value?.data || []
  return articles.find(a => a.ID == articleId)
})
</script>
