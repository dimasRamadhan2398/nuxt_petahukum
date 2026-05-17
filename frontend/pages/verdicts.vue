<template>
  <div>
    <h1 class="text-3xl font-bold mb-6">Legal Verdicts</h1>

    <div class="mb-8 p-4 bg-gray-50 rounded border">
      <h2 class="text-xl font-semibold mb-4">Add New Verdict</h2>
      <form @submit.prevent="submitVerdict" class="space-y-4">
        <div>
          <label class="block mb-1">Title</label>
          <input v-model="form.title" type="text" class="w-full border p-2 rounded" required />
        </div>
        <div>
          <label class="block mb-1">Summary</label>
          <textarea v-model="form.summary" class="w-full border p-2 rounded" required></textarea>
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block mb-1">Case Number</label>
            <input v-model="form.case_number" type="text" class="w-full border p-2 rounded" required />
          </div>
          <div>
            <label class="block mb-1">Date</label>
            <input v-model="form.date" type="date" class="w-full border p-2 rounded" required />
          </div>
        </div>
        <div>
          <label class="block mb-1">Judge</label>
          <input v-model="form.judge" type="text" class="w-full border p-2 rounded" required />
        </div>
        <div>
          <label class="block mb-1">Verdict Details</label>
          <textarea v-model="form.verdict_details" class="w-full border p-2 rounded"></textarea>
        </div>
        <button type="submit" class="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700">Submit</button>
      </form>
    </div>

    <div>
      <h2 class="text-2xl font-semibold mb-4">Verdicts List</h2>
      <div v-if="pending">Loading...</div>
      <div v-else-if="error" class="text-red-500">Error loading data.</div>
      <div v-else class="space-y-4">
        <div v-for="verdict in verdicts" :key="verdict.ID" class="p-4 border rounded shadow-sm">
          <h3 class="text-xl font-bold">{{ verdict.title }}</h3>
          <p class="text-sm text-gray-600 mb-2">Case No: {{ verdict.case_number }} | Date: {{ verdict.date }} | Judge: {{ verdict.judge }}</p>
          <p class="mb-2">{{ verdict.summary }}</p>
          <p class="text-sm bg-gray-100 p-2 rounded" v-if="verdict.verdict_details">{{ verdict.verdict_details }}</p>
        </div>
        <div v-if="verdicts.length === 0" class="text-gray-500">No verdicts found.</div>
      </div>
    </div>
  </div>
</template>

<script setup>
const config = useRuntimeConfig()
const { data: responseData, pending, error, refresh } = await useFetch(`${config.public.apiBase}/verdicts`)

const verdicts = computed(() => responseData.value?.data || [])

const form = ref({
  title: '',
  summary: '',
  case_number: '',
  date: '',
  judge: '',
  verdict_details: ''
})

const submitVerdict = async () => {
  try {
    await $fetch(`${config.public.apiBase}/verdicts`, {
      method: 'POST',
      body: form.value
    })
    form.value = {
      title: '',
      summary: '',
      case_number: '',
      date: '',
      judge: '',
      verdict_details: ''
    }
    refresh()
  } catch (e) {
    console.error('Failed to submit verdict', e)
    alert('Failed to submit. Check console for details.')
  }
}
</script>
