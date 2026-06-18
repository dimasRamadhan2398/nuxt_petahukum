<template>
  <div class="max-w-md mx-auto mt-10 p-6 bg-white rounded shadow">
    <h2 class="text-2xl font-bold mb-4">Register</h2>
    <form @submit.prevent="handleRegister">
      <div class="mb-4">
        <label class="block text-gray-700 text-sm font-bold mb-2" for="name">
          Name
        </label>
        <input class="shadow appearance-none border rounded w-full py-2 px-3 text-gray-700 leading-tight focus:outline-none focus:shadow-outline" id="name" type="text" v-model="name" required>
      </div>
      <div class="mb-4">
        <label class="block text-gray-700 text-sm font-bold mb-2" for="email">
          Email
        </label>
        <input class="shadow appearance-none border rounded w-full py-2 px-3 text-gray-700 leading-tight focus:outline-none focus:shadow-outline" id="email" type="email" v-model="email" required>
      </div>
      <div class="mb-6">
        <label class="block text-gray-700 text-sm font-bold mb-2" for="password">
          Password
        </label>
        <input class="shadow appearance-none border rounded w-full py-2 px-3 text-gray-700 mb-3 leading-tight focus:outline-none focus:shadow-outline" id="password" type="password" v-model="password" required minlength="6">
      </div>
      <div v-if="error" class="mb-4 text-red-500 text-sm">
        {{ error }}
      </div>
      <div class="flex items-center justify-between">
        <button class="bg-blue-800 hover:bg-blue-700 text-white font-bold py-2 px-4 rounded focus:outline-none focus:shadow-outline" type="submit">
          Register
        </button>
        <NuxtLink class="inline-block align-baseline font-bold text-sm text-blue-800 hover:text-blue-900" to="/login">
          Already have an account?
        </NuxtLink>
      </div>
    </form>
  </div>
</template>

<script setup>
const name = ref('')
const email = ref('')
const password = ref('')
const error = ref('')
const router = useRouter()

const handleRegister = async () => {
  try {
    error.value = ''
    const config = useRuntimeConfig()
    await $fetch(`${config.public.apiBase}/register`, {
      method: 'POST',
      body: { name: name.value, email: email.value, password: password.value }
    })

    // Redirect to login after successful registration
    router.push('/login')
  } catch (err) {
    error.value = err.data?.error || 'Failed to register'
  }
}
</script>
