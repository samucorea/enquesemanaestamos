<script setup>
import { ref, onMounted } from "vue"
import axios from "axios"
import logo from "../assets/logo.png"
import loadingIcon from "../assets/loading.gif"

const weeks = ref(null)
const loading = ref(true)
const error = ref(null)

onMounted(async () => {
  try {
    const res = await axios.get("https://enquesemanaestamos.onrender.com/weeks")
    weeks.value = res.data.weeks
  } catch (err) {
    error.value = "Error fetching data"
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="container">
    <div class="container loading-container text" v-if="loading">
      <img :src="loadingIcon" alt="loading" class="logo" />
      <div style="text-align: center;">Cargando...</div>
    </div>
    <div class="text" v-else-if="error">{{ error }}</div>

    <div v-else class="content">
      <!-- 🖼️ Logo -->
      <img :src="logo" alt="Logo" class="logo" />

      <!-- 📅 Text -->
      <div class="text">
        SEMANA {{ weeks }}
      </div>
    </div>
  </div>
</template>

<style>
@import url('https://fonts.googleapis.com/css2?family=Fredoka:wght@400;600&display=swap');


body {
  overflow: hidden;
}
.container {
  height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
}

.loading-container {
  flex-direction: column;
}

.content {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 20px;
}

.logo {
  width: 600px;
  max-width: 80%;
}

.text {
  font-size: 3rem;
  font-weight: bold;
  font-family: 'Poppins', sans-serif;
}
</style>