<template>
  <div class="min-h-screen flex flex-col">
    <header class="bg-blue-800 text-white p-4">
      <div class="container mx-auto flex justify-between items-center">
        <h1 class="text-xl font-bold">
          <NuxtLink to="/">Petahukum</NuxtLink>
        </h1>
        <nav>
          <ul class="flex space-x-4">
            <li><NuxtLink to="/regulations" class="hover:underline">Regulations</NuxtLink></li>
            <li><NuxtLink to="/verdicts" class="hover:underline">Verdicts</NuxtLink></li>
            <li><NuxtLink to="/experts" class="hover:underline">Experts</NuxtLink></li>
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
