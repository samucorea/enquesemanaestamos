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
    loading.value = false // ✅ FIXED
  }
})
</script>

<template>
  <div class="container">
    <div class="main">
      <!-- Loading -->
      <div class="loading-container" v-if="loading">
        <img :src="loadingIcon" alt="loading" class="logo" />
        <div class="text">Cargando...</div>
      </div>

      <!-- Error -->
      <div class="text" v-else-if="error">
        {{ error }}
      </div>

      <!-- Content -->
      <div v-else class="content">
        <img :src="logo" alt="Logo" class="logo" />
        <div class="text">
          SEMANA {{ weeks }}
        </div>
      </div>
    </div>

    <footer>
      By
      <a target="_blank" href="https://www.linkedin.com/in/samueldubus/">
        Samuel García-Dubus
      </a>
    </footer>
  </div>
</template>

<style>
@import url('https://fonts.googleapis.com/css2?family=Fredoka:wght@400;600&family=Poppins:wght@400;600&display=swap');

html, body {
  margin: 0;
  padding: 0;
}

/* Main container */
.container {
  height: 100vh;   /* fallback */
  height: 100dvh;  /* ✅ mobile fix */
  display: flex;
  flex-direction: column;
}

/* Center area */
.main {
  flex: 1;
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 0; /* ✅ prevents overflow */
}

/* Shared layout */
.content,
.loading-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 20px;
}

/* Logo */
.logo {
  max-width: 80%;
  max-height: 55dvh; /* ✅ prevents mobile overflow */
  object-fit: contain;
}

/* Text */
.text {
  font-size: clamp(1.8rem, 5vw, 3rem);
  font-weight: bold;
  font-family: 'Poppins', sans-serif;
  text-align: center;
}

/* Footer */
footer {
  font-family: 'Poppins', sans-serif;
  font-size: 0.75rem;
  text-align: center;
  padding: 10px 0;
  flex-shrink: 0;
}
</style>