<template>
  <div>
    <h1 class="text-3xl font-bold mb-6">Legal Regulations</h1>

    <div class="mb-8 p-4 bg-gray-50 rounded border">
      <h2 class="text-xl font-semibold mb-4">Add New Regulation</h2>
      <form @submit.prevent="submitRegulation" class="space-y-4">
        <div>
          <label class="block mb-1">Title</label>
          <input v-model="form.title" type="text" class="w-full border p-2 rounded" required />
        </div>
        <div>
          <label class="block mb-1">Description</label>
          <textarea v-model="form.description" class="w-full border p-2 rounded" required></textarea>
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block mb-1">Regulation Number</label>
            <input v-model="form.regulation_number" type="text" class="w-full border p-2 rounded" required />
          </div>
          <div>
            <label class="block mb-1">Year</label>
            <input v-model.number="form.year" type="number" class="w-full border p-2 rounded" required />
          </div>
        </div>
        <button type="submit" class="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700">Submit</button>
      </form>
    </div>

    <div>
      <h2 class="text-2xl font-semibold mb-4">Regulations List</h2>
      <div v-if="pending">Loading...</div>
      <div v-else-if="error" class="text-red-500">Error loading data.</div>
      <div v-else class="space-y-4">
        <div v-for="reg in regulations" :key="reg.ID" class="p-4 border rounded shadow-sm">
          <h3 class="text-xl font-bold">{{ reg.title }}</h3>
          <p class="text-sm text-gray-600 mb-2">No. {{ reg.regulation_number }} Year {{ reg.year }}</p>
          <p>{{ reg.description }}</p>
        </div>
        <div v-if="regulations.length === 0" class="text-gray-500">No regulations found.</div>
      </div>
    </div>
  </div>
</template>

<script setup>
const config = useRuntimeConfig()
const { data: responseData, pending, error, refresh } = await useFetch(`${config.public.apiBase}/regulations`)

const regulations = computed(() => responseData.value?.data || [])

const form = ref({
  title: '',
  description: '',
  regulation_number: '',
  year: new Date().getFullYear()
})

const submitRegulation = async () => {
  try {
    await $fetch(`${config.public.apiBase}/regulations`, {
      method: 'POST',
      body: form.value
    })
    form.value = {
      title: '',
      description: '',
      regulation_number: '',
      year: new Date().getFullYear()
    }
    refresh()
  } catch (e) {
    console.error('Failed to submit regulation', e)
    alert('Failed to submit. Check console for details.')
  }
}
</script>
