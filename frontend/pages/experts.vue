<template>
  <div>
    <h1 class="text-3xl font-bold mb-6">Legal Experts Directory</h1>

    <div class="mb-8 p-4 bg-gray-50 rounded border">
      <h2 class="text-xl font-semibold mb-4">Add New Expert</h2>
      <form @submit.prevent="submitExpert" class="space-y-4">
        <div>
          <label class="block mb-1">Name</label>
          <input v-model="form.name" type="text" class="w-full border p-2 rounded" required />
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div>
            <label class="block mb-1">Specialization</label>
            <input v-model="form.specialization" type="text" class="w-full border p-2 rounded" required />
          </div>
          <div>
            <label class="block mb-1">Location</label>
            <input v-model="form.location" type="text" class="w-full border p-2 rounded" required />
          </div>
        </div>
        <div>
          <label class="block mb-1">Contact Info</label>
          <input v-model="form.contact_info" type="text" class="w-full border p-2 rounded" required />
        </div>
        <div>
          <label class="block mb-1">Bio</label>
          <textarea v-model="form.bio" class="w-full border p-2 rounded" required></textarea>
        </div>
        <button type="submit" class="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700">Submit</button>
      </form>
    </div>

    <div>
      <h2 class="text-2xl font-semibold mb-4">Experts List</h2>
      <div v-if="pending">Loading...</div>
      <div v-else-if="error" class="text-red-500">Error loading data.</div>
      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div v-for="expert in experts" :key="expert.ID" class="p-4 border rounded shadow-sm">
          <h3 class="text-xl font-bold text-blue-800">{{ expert.name }}</h3>
          <p class="font-semibold text-gray-700">{{ expert.specialization }}</p>
          <p class="text-sm text-gray-500 mb-2">📍 {{ expert.location }} | 📞 {{ expert.contact_info }}</p>
          <p>{{ expert.bio }}</p>
        </div>
        <div v-if="experts.length === 0" class="text-gray-500 col-span-2">No experts found.</div>
      </div>
    </div>
  </div>
</template>

<script setup>
const config = useRuntimeConfig()
const { data: responseData, pending, error, refresh } = await useFetch(`${config.public.apiBase}/experts`)

const experts = computed(() => responseData.value?.data || [])

const form = ref({
  name: '',
  specialization: '',
  location: '',
  contact_info: '',
  bio: ''
})

const submitExpert = async () => {
  try {
    await $fetch(`${config.public.apiBase}/experts`, {
      method: 'POST',
      body: form.value
    })
    form.value = {
      name: '',
      specialization: '',
      location: '',
      contact_info: '',
      bio: ''
    }
    refresh()
  } catch (e) {
    console.error('Failed to submit expert', e)
    alert('Failed to submit. Check console for details.')
  }
}
</script>
