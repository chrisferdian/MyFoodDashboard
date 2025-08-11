// lib/api.ts
import axios from "axios"

const api = axios.create({
  baseURL: "http://localhost:8080",
  headers: { "Content-Type": "application/json" },
})

// lib/api.ts
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response) {
      const status = error.response.status
      const msg =
        error.response.data?.message ||
        error.response.statusText ||
        "Unknown error"
      alert(`❌ API Error (${status}): ${msg}`)
    } else if (error.request) {
      alert("⚠️ No response from server. Please try again later.")
    } else {
      alert(`⚠️ Request failed: ${error.message}`)
    }

    // Return a fake empty AxiosResponse so code using res.data won't break
    return { data: [] }
  }
)


export default api
