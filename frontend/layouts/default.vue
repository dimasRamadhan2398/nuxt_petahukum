<template>
  <div class="min-h-screen flex flex-col">
    <header class="bg-blue-800 text-white p-4">
      <div class="container mx-auto flex justify-between items-center">
        <h1 class="text-xl font-bold">
          <NuxtLink to="/">Petahukum</NuxtLink>
        </h1>
        <nav>
          <ul class="flex space-x-4 items-center">
            <li><NuxtLink to="/regulations" class="hover:underline">Regulations</NuxtLink></li>
            <li><NuxtLink to="/verdicts" class="hover:underline">Verdicts</NuxtLink></li>
            <li><NuxtLink to="/experts" class="hover:underline">Experts</NuxtLink></li>
            <li><NuxtLink to="/articles" class="hover:underline">Articles</NuxtLink></li>
            <li><NuxtLink to="/subscriptions" class="hover:underline">Plans</NuxtLink></li>

            <li v-if="!isAuthenticated">
              <NuxtLink to="/login" class="bg-blue-600 hover:bg-blue-700 px-3 py-1 rounded">Login</NuxtLink>
            </li>
            <li v-else class="flex items-center space-x-2">
              <span class="text-sm">Hi, {{ user?.name }}</span>
              <button @click="handleLogout" class="bg-red-600 hover:bg-red-700 px-3 py-1 rounded text-sm">Logout</button>
            </li>
          </ul>
        </nav>
      </div>
    </header>

    <main class="flex-grow container mx-auto p-4">
      <slot />
    </main>

    <footer class="bg-gray-800 text-white p-4 mt-8">
      <div class="container mx-auto text-center">
        <p>&copy; 2025 Petahukum. All rights reserved.</p>
      </div>
    </footer>
  </div>
</template>

<script setup>
import { onMounted } from 'vue'

const { isAuthenticated, user, logout, initAuth } = useAuth()
const router = useRouter()

onMounted(() => {
  initAuth()
})

const handleLogout = () => {
  logout()
  router.push('/')
}
</script>
