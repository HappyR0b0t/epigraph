import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    host: true, // Expose to all IPs (needed for Docker)
    port: 3000,
    watch: {
      usePolling: true // Needed for Windows in Docker sometimes
    }
  }
})
