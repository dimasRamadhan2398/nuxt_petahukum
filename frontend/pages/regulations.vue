<template>
  <div>
    <div class="flex justify-between items-center mb-6">
      <h1 class="text-3xl font-bold">Legal Regulations</h1>
      <button v-if="isAuthenticated" @click="triggerScrape" class="bg-blue-600 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded" :disabled="isScraping">
        {{ isScraping ? 'Scraping...' : 'Scrape BPK Regulations' }}
      </button>
    </div>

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
        <div v-for="reg in regulations" :key="reg.ID" class="p-4 border rounded shadow bg-white">
          <h3 class="text-xl font-bold">{{ reg.title }}</h3>
          <p class="text-sm text-gray-600 mb-1">
            <span class="font-bold">No/Year:</span> {{ reg.regulation_number }} / {{ reg.year }}
          </p>
          <p class="text-sm text-gray-600 mb-1" v-if="reg.bentuk">
            <span class="font-bold">Type:</span> {{ reg.bentuk }}
          </p>
          <p class="text-sm text-gray-600 mb-2" v-if="reg.status">
            <span class="font-bold">Status:</span>
            <span class="px-2 py-1 bg-green-100 text-green-800 rounded-full text-xs ml-1">{{ reg.status }}</span>
          </p>
          <p class="text-gray-700">{{ reg.description }}</p>
          <div class="mt-4 flex space-x-2" v-if="reg.file_pdf || reg.document_link">
            <a v-if="reg.document_link" :href="reg.document_link" target="_blank" class="text-blue-600 hover:underline text-sm">Link</a>
            <button v-if="reg.file_pdf" @click="downloadPdf(reg.file_pdf, reg.title)" class="text-blue-600 hover:underline text-sm">PDF</button>
          </div>
        </div>
        <div v-if="regulations.length === 0" class="text-gray-500">No regulations found.</div>
      </div>
    </div>
  </div>
</template>

<script setup>
const config = useRuntimeConfig()
const { isAuthenticated, token } = useAuth()
const isScraping = ref(false)

const { data: responseData, pending, error, refresh } = await useFetch(`${config.public.apiBase}/regulations`)

const regulations = computed(() => responseData.value?.data || [])

const form = ref({
  title: '',
  description: '',
  regulation_number: '',
  year: new Date().getFullYear()
})

const triggerScrape = async () => {
  if (!isAuthenticated.value) return
  isScraping.value = true
  try {
    await $fetch(`${config.public.apiBase}/scrape/regulations`, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${token.value}`
      }
    })
    alert('BPK Regulation scraping started.')
    setTimeout(refresh, 2000)
  } catch (err) {
    alert('Failed to trigger scraper')
  } finally {
    isScraping.value = false
  }
}

const downloadPdf = (base64String, filename) => {
  const linkSource = `data:application/pdf;base64,${base64String}`;
  const downloadLink = document.createElement("a");
  const fileName = `${filename.replace(/[^a-z0-9]/gi, '_').toLowerCase()}.pdf`;

  downloadLink.href = linkSource;
  downloadLink.download = fileName;
  downloadLink.click();
}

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
