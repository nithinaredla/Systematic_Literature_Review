// src/boot/axios.js
import axios from "axios";

const api = axios.create({
  baseURL: "http://localhost:8080",
  timeout: 30000,
});

// Attach JWT automatically
api.interceptors.request.use((cfg) => {
  try {
    const token = localStorage.getItem("sympro_token");
    if (token) cfg.headers.Authorization = `Bearer ${token}`;
  } catch (e) { 
    console.warn("axios request interceptor error:", e);
  }
  return cfg;
});

// Simple response interceptor
api.interceptors.response.use(
  (res) => res,
  (err) => {
    // If backend returns 401, clear token (optional)
    if (err.response && err.response.status === 401) {
      localStorage.removeItem("sympro_token");
    }
    return Promise.reject(err);
  }
);

// Make available on window (handy) and export named instance
window.$api = api;
export { api };

// Also export default so Quasar boot style works if used
export default ({ app }) => {
  app.config.globalProperties.$api = api;
};
