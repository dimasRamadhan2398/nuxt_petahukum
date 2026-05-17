<template>
  <div class="text-center py-12">
    <h1 class="text-4xl font-bold mb-4">Welcome to Petahukum</h1>
    <p class="text-xl mb-8">Your trusted source for legal information in Indonesia.</p>

    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div class="p-6 border rounded shadow-sm hover:shadow-md transition">
        <h2 class="text-2xl font-semibold mb-2">Legal Regulations</h2>
        <p class="mb-4">Browse through comprehensive legal regulations.</p>
        <NuxtLink to="/regulations" class="text-blue-600 hover:underline">View Regulations &rarr;</NuxtLink>
      </div>
      <div class="p-6 border rounded shadow-sm hover:shadow-md transition">
        <h2 class="text-2xl font-semibold mb-2">Legal Verdicts</h2>
        <p class="mb-4">Explore past court decisions and verdicts.</p>
        <NuxtLink to="/verdicts" class="text-blue-600 hover:underline">View Verdicts &rarr;</NuxtLink>
      </div>
      <div class="p-6 border rounded shadow-sm hover:shadow-md transition">
        <h2 class="text-2xl font-semibold mb-2">Legal Experts</h2>
        <p class="mb-4">Find experienced legal professionals and experts.</p>
        <NuxtLink to="/experts" class="text-blue-600 hover:underline">Find Experts &rarr;</NuxtLink>
      </div>
    </div>
  </div>
</template>
