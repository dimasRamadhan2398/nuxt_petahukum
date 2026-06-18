<template>
  <div>
    <h1 class="text-3xl font-bold text-gray-800 mb-6">Subscription Plans</h1>

    <div v-if="pending" class="text-center py-4">Loading plans...</div>
    <div v-else-if="error" class="text-red-500 py-4">Error loading plans</div>

    <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      <div v-for="plan in plans" :key="plan.ID" class="bg-white rounded shadow p-6 flex flex-col items-center border border-gray-200">
        <h2 class="text-2xl font-bold mb-2">{{ plan.name }}</h2>
        <p class="text-gray-500 mb-4 text-center">{{ plan.description }}</p>
        <div class="text-3xl font-bold text-blue-600 mb-6">${{ plan.price }}<span class="text-sm text-gray-500 font-normal">/mo</span></div>
        <ul class="text-sm text-gray-700 mb-6 w-full">
          <li class="flex items-center mb-2">
            <svg class="w-4 h-4 mr-2 text-green-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path></svg>
            {{ plan.search_limit }} Daily Searches
          </li>
          <li class="flex items-center mb-2" v-if="plan.features">
            <svg class="w-4 h-4 mr-2 text-green-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path></svg>
            {{ plan.features }}
          </li>
        </ul>
        <button @click="subscribe(plan.ID)" class="mt-auto w-full bg-blue-800 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded" :disabled="!isAuthenticated">
          {{ isAuthenticated ? 'Subscribe Now' : 'Login to Subscribe' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
const config = useRuntimeConfig()
const { isAuthenticated, token } = useAuth()

const { data, pending, error } = await useFetch(`${config.public.apiBase}/plans`)

const plans = computed(() => data.value?.data || [])

const subscribe = async (planId) => {
  if (!isAuthenticated.value) {
    useRouter().push('/login')
    return
  }

  try {
    await $fetch(`${config.public.apiBase}/subscriptions`, {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${token.value}`
      },
      body: {
        plan_id: planId,
        start_date: new Date().toISOString()
      }
    })
    alert('Successfully subscribed!')
  } catch (err) {
    alert('Subscription failed: ' + (err.data?.error || err.message))
  }
}
</script>
